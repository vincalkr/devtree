package probe

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"devtree/internal/i18n"
)

const blockRoot = "/sys/block"

var (
	reUSBInPath = regexp.MustCompile(`/usb\d+/((?:\d+)-(?:\d+(?:\.\d+)*))(?:/|$)`)
	reATAInPath = regexp.MustCompile(`/ata(\d+)/`)
	reSkipBlock = regexp.MustCompile(`^(loop|ram|dm-|md|zram|fuse|nbd|sr)`)
)

// probeBlock reads physical block devices and their partitions.
func probeBlock() []*Device {
	mounts := readMounts()
	entries, err := os.ReadDir(blockRoot)
	if err != nil {
		return nil
	}
	var disks []*Device
	for _, e := range entries {
		name := e.Name()
		if reSkipBlock.MatchString(name) {
			continue
		}
		dir := filepath.Join(blockRoot, name)
		if _, err := os.Stat(filepath.Join(dir, "device")); err != nil {
			continue // virtual device without a physical backend
		}
		devKey := strings.TrimSpace(readAttr(dir, "dev"))
		sectors := ParseUint(readAttr(dir, "size"))
		model := readAttr(dir, "device/model")
		if model == "" {
			model = readAttr(dir, "model")
		}
		vendor := readAttr(dir, "device/vendor")
		serial := readAttr(dir, "device/serial")
		udev := readUdevProps(devKey)
		if m := udev["ID_MODEL_ENC"]; m != "" {
			model = m
		}
		if s := udev["ID_SERIAL_SHORT"]; s != "" {
			serial = s
		}
		removable := readAttr(dir, "removable") == "1"
		rotational := readAttr(dir, "queue/rotational") == "1"
		deviceDir := filepath.Join(dir, "device")
		resolved, err := filepath.EvalSymlinks(deviceDir)
		if err != nil {
			resolved = deviceDir
		}
		driver := readLinkBase(filepath.Join(deviceDir, "driver"))
		if driver == "" {
			driver = readLinkBase(filepath.Join(filepath.Dir(deviceDir), "driver"))
		}

		transport, controller := detectTransport(name, resolved)
		capacity := sectors * 512
		capLabel := RoundGB(capacity)
		dispName := strings.TrimSpace(model)
		if dispName == "" {
			dispName = i18n.T("disk.generic", name)
		}
		subtitle := capLabel + " · " + transport
		if m := mounts[devKey]; len(m) > 0 {
			subtitle += " · " + m[0]
		}

		d := &Device{
			ID:            "block:" + name,
			Kind:          KindStorage,
			Name:          dispName,
			Subtitle:      subtitle,
			Vendor:        vendor,
			Product:       model,
			Serial:        serial,
			Driver:        driver,
			Location:      transport + " · " + controller,
			SysPath:       resolved,
			Transport:     transport,
			PCIController: pciAddressFromPath(resolved),
			CapacityBytes: capacity,
			CapacityLabel: capLabel,
			Removable:     removable,
			Rotational:    rotational,
			Mounts:        mounts[devKey],
		}
		if pc := d.PCIController; pc != "" {
			d.Location = transport + " · " + pc
		}
		if name := usbPathName(resolved); name != "" {
			d.Location = "USB " + name
		}
		d.Extra = udevFields(udev)
		d.Children = probePartitions(dir, name, mounts)
		disks = append(disks, d)
	}
	return disks
}

// readUdevProps reads the udev database entry for a major:minor block device.
func readUdevProps(devKey string) map[string]string {
	out := make(map[string]string)
	if devKey == "" {
		return out
	}
	b, err := os.ReadFile("/run/udev/data/b" + devKey)
	if err != nil {
		return out
	}
	for _, line := range strings.Split(string(b), "\n") {
		if !strings.HasPrefix(line, "E:") {
			continue
		}
		kv := strings.SplitN(line[2:], "=", 2)
		if len(kv) == 2 {
			out[kv[0]] = decodeEscapes(kv[1])
		}
	}
	return out
}

func decodeEscapes(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+3 < len(s) && s[i+1] == 'x' {
			if v, err := strconv.ParseUint(s[i+2:i+4], 16, 8); err == nil {
				b.WriteByte(byte(v))
				i += 3
				continue
			}
		}
		b.WriteByte(s[i])
	}
	return strings.TrimSpace(b.String())
}

func udevFields(props map[string]string) []Field {
	var out []Field
	switch {
	case props["ID_ATA_SATA_SIGNAL_RATE_GEN3"] == "1":
		out = append(out, Field{i18n.T("f.sata_signal"), i18n.T("sata.g3")})
	case props["ID_ATA_SATA_SIGNAL_RATE_GEN2"] == "1":
		out = append(out, Field{i18n.T("f.sata_signal"), i18n.T("sata.g2")})
	case props["ID_ATA_SATA_SIGNAL_RATE_GEN1"] == "1":
		out = append(out, Field{i18n.T("f.sata_signal"), i18n.T("sata.g1")})
	}
	if rpm := props["ID_ATA_ROTATION_RATE_RPM"]; rpm != "" {
		out = append(out, Field{i18n.T("f.rpm"), rpm + " RPM"})
	}
	if wwn := props["ID_WWN"]; wwn != "" {
		out = append(out, Field{i18n.T("f.wwn"), wwn})
	}
	return out
}

func probePartitions(diskDir, diskName string, mounts map[string][]string) []*Device {
	entries, err := os.ReadDir(diskDir)
	if err != nil {
		return nil
	}
	var parts []*Device
	for _, e := range entries {
		name := e.Name()
		if !strings.HasPrefix(name, diskName) || !e.IsDir() {
			continue
		}
		suffix := strings.TrimPrefix(name, diskName)
		if suffix == "" {
			continue
		}
		num, err := strconv.Atoi(strings.TrimPrefix(suffix, "p"))
		if err != nil || num <= 0 {
			continue
		}
		dir := filepath.Join(diskDir, name)
		if _, err := os.Stat(filepath.Join(dir, "partition")); err != nil {
			continue
		}
		devKey := strings.TrimSpace(readAttr(dir, "dev"))
		capacity := ParseUint(readAttr(dir, "size")) * 512
		mnt := mounts[devKey]
		subtitle := RoundGB(capacity)
		if len(mnt) > 0 {
			subtitle += " · " + strings.Join(mnt, ", ")
		} else {
			subtitle += " · " + i18n.T("disk.not_mounted")
		}
		parts = append(parts, &Device{
			ID:            "block:" + name,
			ParentID:      "block:" + diskName,
			Kind:          KindPartition,
			Name:          "/dev/" + name,
			Subtitle:      subtitle,
			Location:      "/dev/" + name,
			SysPath:       filepath.Join("/sys/block", diskName, name),
			CapacityBytes: capacity,
			CapacityLabel: RoundGB(capacity),
			Mounts:        mnt,
		})
	}
	return parts
}

// usbPathName returns the deepest USB device name (e.g. 8-5.1) in a sysfs path.
func usbPathName(path string) string {
	matches := reUSBInPath.FindAllStringSubmatch(path, -1)
	if len(matches) == 0 {
		return ""
	}
	return matches[len(matches)-1][1]
}

func detectTransport(name, resolvedPath string) (string, string) {
	if usbPathName(resolvedPath) != "" {
		return i18n.T("tr.usb"), ""
	}
	if strings.HasPrefix(name, "nvme") || strings.Contains(resolvedPath, "/nvme/") {
		return i18n.T("tr.nvme"), ""
	}
	if m := reATAInPath.FindStringSubmatch(resolvedPath); len(m) > 1 {
		return i18n.T("tr.sata"), "ata" + m[1]
	}
	if strings.HasPrefix(name, "mmcblk") {
		return i18n.T("tr.mmc"), ""
	}
	if pc := pciAddressFromPath(resolvedPath); pc != "" {
		return i18n.T("tr.pciescsi"), pc
	}
	return i18n.T("tr.block"), ""
}

// readMounts maps major:minor -> mountpoints from /proc/self/mountinfo.
func readMounts() map[string][]string {
	out := make(map[string][]string)
	f, err := os.Open("/proc/self/mountinfo")
	if err != nil {
		return out
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) < 5 {
			continue
		}
		key := fields[2]
		if !strings.Contains(key, ":") {
			continue
		}
		point := unescapeMount(fields[4])
		seen := false
		for _, p := range out[key] {
			if p == point {
				seen = true
				break
			}
		}
		if !seen {
			out[key] = append(out[key], point)
		}
	}
	return out
}

func unescapeMount(s string) string {
	r := strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`)
	return r.Replace(s)
}
