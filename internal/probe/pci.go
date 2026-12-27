package probe

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const pciRoot = "/sys/bus/pci/devices"

// probePCI reads all PCI devices and their current PCIe link parameters.
func probePCI() map[string]*Device {
	entries, err := os.ReadDir(pciRoot)
	if err != nil {
		return nil
	}
	out := make(map[string]*Device)

	for _, e := range entries {
		addr := e.Name()
		if !rePCIAddr.MatchString(addr) {
			continue
		}
		dir := filepath.Join(pciRoot, addr)
		vid := readAttr(dir, "vendor")
		did := readAttr(dir, "device")
		class := readAttr(dir, "class")
		driver := readLinkBase(filepath.Join(dir, "driver"))
		linkSpeed := readAttr(dir, "current_link_speed")
		width := ParseInt(readAttr(dir, "current_link_width"))
		maxSpeed := readAttr(dir, "max_link_speed")
		maxWidth := ParseInt(readAttr(dir, "max_link_width"))
		vendorName, deviceName := ids.pciNames(vid, did)
		className := PCIClassName(class)

		name := deviceName
		if name == "" {
			name = className
			if vendorName != "" {
				name = vendorName + " · " + className
			}
		}
		gen := PCIGeneration(linkSpeed)
		widthStr := ""
		if width > 0 {
			widthStr = fmtWidth(width)
		}
		subtitle := className
		if widthStr != "" {
			subtitle = widthStr + " · " + subtitle
		}
		resolved, err := filepath.EvalSymlinks(dir)
		if err != nil {
			resolved = dir
		}
		parent := pciParent(resolved, addr)

		d := &Device{
			ID:              "pci:" + addr,
			Kind:            KindPCIeDevice,
			Name:            name,
			Subtitle:        subtitle,
			Vendor:          vendorName,
			Product:         deviceName,
			DeviceID:        trimHex(vid) + ":" + trimHex(did),
			Driver:          driver,
			ClassName:       className,
			Location:        addr,
			SysPath:         resolved,
			PCILinkSpeed:    gen,
			PCILinkWidth:    width,
			PCIMaxLinkSpeed: PCIGeneration(maxSpeed),
			PCIMaxLinkWidth: maxWidth,
			PCIBandwidth:    PCIBandwidthEstimate(linkSpeed, width),
		}
		if parent != "" {
			d.ParentID = "pci:" + parent
		}
		out[addr] = d
	}
	return out
}

func pciParent(resolvedPath, selfAddr string) string {
	parts := strings.Split(resolvedPath, "/")
	var last string
	for _, p := range parts {
		if rePCIAddr.MatchString(p) {
			if p == selfAddr {
				return last
			}
			last = p
		}
	}
	return ""
}

func fmtWidth(w int) string {
	return fmt.Sprintf("x%d", w)
}

func trimHex(s string) string {
	s = strings.TrimPrefix(strings.TrimSpace(s), "0x")
	if len(s) < 4 {
		s = strings.Repeat("0", 4-len(s)) + s
	}
	return s
}
