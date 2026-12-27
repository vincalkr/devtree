package probe

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"devtree/internal/i18n"
)

const usbRoot = "/sys/bus/usb/devices"

var (
	reRootHub   = regexp.MustCompile(`^usb(\d+)$`)
	reUSBDevice = regexp.MustCompile(`^(\d+)-(\d+(?:\.\d+)*)$`)
	rePCIAddr   = regexp.MustCompile(`^\d{4}:\d{2}:\d{2}\.\d$`)
)

func readAttr(dir, name string) string {
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func readLinkBase(path string) string {
	target, err := os.Readlink(path)
	if err != nil {
		return ""
	}
	return filepath.Base(target)
}

// pciAddressFromPath finds the PCI device address in a resolved sysfs path.
func pciAddressFromPath(path string) string {
	for _, part := range strings.Split(path, "/") {
		if rePCIAddr.MatchString(part) {
			return part
		}
	}
	return ""
}

// probeUSB reads all USB devices from sysfs and returns them keyed by sysfs name.
func probeUSB() map[string]*Device {
	entries, err := os.ReadDir(usbRoot)
	if err != nil {
		return nil
	}
	out := make(map[string]*Device)

	for _, e := range entries {
		name := e.Name()
		rootMatch := reRootHub.FindStringSubmatch(name)
		devMatch := reUSBDevice.FindStringSubmatch(name)
		if rootMatch == nil && devMatch == nil {
			continue
		}
		dir := filepath.Join(usbRoot, name)
		bus := 0
		port := 0
		portPath := name
		isRoot := rootMatch != nil
		if isRoot {
			bus, _ = strconv.Atoi(rootMatch[1])
			portPath = fmt.Sprintf("usb%d", bus)
		} else {
			bus, _ = strconv.Atoi(devMatch[1])
			last := devMatch[2]
			if idx := strings.LastIndex(last, "."); idx >= 0 {
				port, _ = strconv.Atoi(last[idx+1:])
			} else {
				port, _ = strconv.Atoi(last)
			}
		}
		if v := ParseInt(readAttr(dir, "busnum")); v > 0 {
			bus = v
		}
		if v := ParseInt(readAttr(dir, "port")); v > 0 {
			port = v
		}

		resolved, err := filepath.EvalSymlinks(dir)
		if err != nil {
			resolved = dir
		}
		pc := pciAddressFromPath(resolved)

		vid := strings.TrimSpace(readAttr(dir, "idVendor"))
		pid := strings.TrimSpace(readAttr(dir, "idProduct"))
		vendor := readAttr(dir, "manufacturer")
		product := readAttr(dir, "product")
		serial := readAttr(dir, "serial")
		version := readAttr(dir, "version")
		speed := ParseInt(readAttr(dir, "speed"))
		lanes := ParseInt(readAttr(dir, "rx_lanes"))
		if tx := ParseInt(readAttr(dir, "tx_lanes")); tx > lanes {
			lanes = tx
		}
		class := readAttr(dir, "bDeviceClass")
		maxchild := ParseInt(readAttr(dir, "maxchild"))
		devnum := ParseInt(readAttr(dir, "devnum"))
		power := parsePowerMA(readAttr(dir, "bMaxPower"))

		info := USBSpeed(speed, lanes, version)
		isHub := isRoot || maxchild > 0 || class == "09"
		kind := KindUSBDevice
		if isRoot {
			kind = KindRootHub
		} else if isHub {
			kind = KindHub
		}

		displayName := product
		fromDB := ids.usbDeviceName(vid, pid)
		if isRoot {
			displayName = i18n.T("usb.root", info.Label)
		} else if fromDB != "" && (displayName == "" || strings.EqualFold(displayName, vendor) ||
			(len(displayName) <= 10 && len(fromDB) > len(displayName)+2)) {
			displayName = fromDB
		} else if displayName == "" || strings.EqualFold(displayName, "USB Device") {
			displayName = i18n.T("usb.generic", vid, pid)
		}
		if vendor == "" {
			vendor = ids.usbVendorName(vid)
		}

		location := i18n.T("usb.bus_port", bus, port)
		subtitle := info.Short
		if isRoot {
			location = i18n.T("usb.bus_root", bus)
		} else if strings.Contains(portPath, ".") {
			location = i18n.T("usb.bus_chain", bus, strings.SplitN(portPath, "-", 2)[1])
		}
		if serial != "" && !isRoot {
			subtitle += " · " + shorten(serial, 14)
		}

		parentID := ""
		if !isRoot {
			parentID = "usb:" + parentUSBName(name)
		} else if pc != "" {
			parentID = "pci:" + pc
		}

		deviceID := ""
		if vid != "" || pid != "" {
			deviceID = vid + ":" + pid
		}

		d := &Device{
			ID:               "usb:" + name,
			ParentID:         parentID,
			Kind:             kind,
			Name:             displayName,
			Subtitle:         subtitle,
			Vendor:           vendor,
			Product:          product,
			DeviceID:         deviceID,
			Serial:           serial,
			ClassName:        USBClassName(class),
			Bus:              bus,
			Port:             port,
			PortPath:         portPath,
			Location:         location,
			SysPath:          resolved,
			PCIController:    pc,
			SpeedMbps:        speed,
			SpeedLabel:       info.Label,
			ActiveProtocol:   info.Protocol,
			Capability:       USBCapability(version),
			MaxPortSpeedMbps: speed, // overwritten with parent's signalling rate when linked
			Lanes:            lanes,
			PowerMA:          power,
			USBVersion:       version,
			Interfaces:       probeUSBInterfaces(dir, name),
		}
		drivers := uniqueDriverNames(d.Interfaces)
		if isRoot && drivers == "" {
			drivers = readLinkBase(filepath.Join(dir, name+":1.0", "driver"))
		}
		d.Driver = drivers
		if devnum > 0 && !isRoot {
			d.Subtitle = i18n.T("usb.dev_sub", devnum, info.Short)
		}
		out[name] = d
	}

	// Set each device's upstream port capability from its parent hub / root hub.
	for name, d := range out {
		if reRootHub.MatchString(name) {
			continue
		}
		parentName := parentUSBName(name)
		if parent, ok := out[parentName]; ok {
			d.MaxPortSpeedMbps = parent.SpeedMbps
		}
	}
	return out
}

func parentUSBName(name string) string {
	m := reUSBDevice.FindStringSubmatch(name)
	if m == nil {
		return ""
	}
	tail := m[2]
	if idx := strings.LastIndex(tail, "."); idx >= 0 {
		return m[1] + "-" + tail[:idx]
	}
	return "usb" + m[1]
}

func probeUSBInterfaces(dir, devName string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	prefix := devName + ":"
	var out []string
	seen := make(map[string]bool)
	for _, e := range entries {
		if !e.IsDir() || !strings.HasPrefix(e.Name(), prefix) {
			continue
		}
		ifaceDir := filepath.Join(dir, e.Name())
		class := readAttr(ifaceDir, "bInterfaceClass")
		driver := readLinkBase(filepath.Join(ifaceDir, "driver"))
		label := USBClassName(class)
		if driver != "" {
			label += " · " + driver
		}
		if !seen[label] {
			seen[label] = true
			out = append(out, label)
		}
	}
	return out
}

func uniqueDriverNames(interfaces []string) string {
	seen := make(map[string]bool)
	var drivers []string
	for _, iface := range interfaces {
		parts := strings.Split(iface, " · ")
		if len(parts) < 2 {
			continue
		}
		drv := parts[len(parts)-1]
		if !seen[drv] {
			seen[drv] = true
			drivers = append(drivers, drv)
		}
	}
	return strings.Join(drivers, ", ")
}

func parsePowerMA(s string) int {
	s = strings.TrimSuffix(strings.TrimSpace(s), "mA")
	return ParseInt(s)
}

func shorten(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max-1]) + "…"
}
