package probe

import (
	"bufio"
	"os"
	"strings"
	"sync"

	"devtree/internal/i18n"
)

type idDB struct {
	once       sync.Once
	vendors    map[string]string
	devices    map[string]string
	usbVendors map[string]string
	usbNames   map[string]string
}

var ids = &idDB{
	vendors:    make(map[string]string),
	devices:    make(map[string]string),
	usbVendors: make(map[string]string),
	usbNames:   make(map[string]string),
}

func (db *idDB) load() {
	db.once.Do(func() {
		parseIDs("/usr/share/misc/pci.ids", 0, 1, db.vendors, db.devices)
		parseIDs("/usr/share/misc/usb.ids", 0, 1, db.usbVendors, db.usbNames)
	})
}

// parseIDs reads the pci.ids/usb.ids format: vendor lines at vendorIndent,
// device lines at deviceIndent (counting leading tabs), deeper indentation ignored.
func parseIDs(path string, vendorIndent, deviceIndent int, vendors, devices map[string]string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	var vendor string
	for sc.Scan() {
		line := sc.Text()
		if line == "" || line[0] == '#' {
			continue
		}
		indent := 0
		for indent < len(line) && (line[indent] == '\t' || line[indent] == ' ') {
			indent++
		}
		body := line[indent:]
		if len(body) < 5 || !isHex(body[:4]) || (body[4] != ' ' && body[4] != '\t') {
			continue
		}
		id := strings.ToLower(body[:4])
		name := strings.TrimSpace(body[4:])
		switch indent {
		case vendorIndent:
			vendor = id
			vendors[id] = name
		case deviceIndent:
			if vendor != "" {
				devices[vendor+":"+id] = name
			}
		}
	}
}

func isHex(s string) bool {
	for _, c := range s {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}
	return true
}

func (db *idDB) pciNames(vendor, device string) (string, string) {
	db.load()
	v := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(vendor), "0x"))
	d := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(device), "0x"))
	return db.vendors[v], db.devices[v+":"+d]
}

func (db *idDB) usbDeviceName(vendor, product string) string {
	db.load()
	v := strings.ToLower(strings.TrimSpace(vendor))
	p := strings.ToLower(strings.TrimSpace(product))
	return db.usbNames[v+":"+p]
}

func (db *idDB) usbVendorName(vendor string) string {
	db.load()
	return db.usbVendors[strings.ToLower(strings.TrimSpace(vendor))]
}

// PCIClassName translates a PCI class code (e.g. 0x0c0330) into a category name.
func PCIClassName(class string) string {
	c := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(class), "0x"))
	if len(c) < 4 {
		if c == "" {
			return i18n.T("usb.unknown")
		}
		c = "0" + c
	}
	switch c[:2] {
	case "01":
		switch c[2:4] {
		case "08":
			return i18n.T("pci.nvme")
		case "06":
			return i18n.T("pci.sata")
		case "04":
			return i18n.T("pci.raid")
		case "03":
			return i18n.T("pci.ata")
		default:
			return i18n.T("pci.storage")
		}
	case "02":
		if c[2:4] == "80" {
			return i18n.T("pci.wireless")
		}
		return i18n.T("pci.network")
	case "03":
		return i18n.T("pci.video")
	case "04":
		return i18n.T("pci.audio")
	case "05":
		return i18n.T("pci.memory")
	case "06":
		if c[2:4] == "04" {
			return i18n.T("pci.bridge_pcie")
		}
		return i18n.T("pci.bridge")
	case "07":
		return i18n.T("pci.comm")
	case "08":
		return i18n.T("pci.system")
	case "09":
		return i18n.T("pci.input")
	case "0a":
		return i18n.T("pci.dock")
	case "0b":
		return i18n.T("pci.cpu")
	case "0c":
		switch c[2:4] {
		case "03":
			switch c[4:] {
			case "00":
				return i18n.T("ctrl.usb", "UHCI")
			case "10":
				return i18n.T("ctrl.usb", "OHCI")
			case "20":
				return i18n.T("ctrl.usb", "EHCI")
			case "30":
				return i18n.T("ctrl.usb", "xHCI")
			case "a0":
				return i18n.T("ctrl.usb", "USB 3 xHCI")
			default:
				return i18n.T("kind.controller")
			}
		case "05":
			return i18n.T("pci.smbus")
		case "80":
			return i18n.T("pci.sd")
		default:
			return i18n.T("pci.serial")
		}
	case "0d":
		return i18n.T("pci.sysperiph")
	case "0e":
		return i18n.T("pci.bluetooth")
	case "0f":
		return i18n.T("pci.sensor")
	case "10":
		return i18n.T("pci.coprocessor")
	case "11":
		return i18n.T("pci.storage")
	case "12":
		return i18n.T("pci.accelerator")
	case "13":
		return i18n.T("pci.asic")
	default:
		return i18n.T("pci.unknown", c)
	}
}

// USBClassName translates a USB bDeviceClass code.
func USBClassName(code string) string {
	switch strings.TrimSpace(code) {
	case "00":
		return i18n.T("uc.iface")
	case "01":
		return i18n.T("uc.audio")
	case "02":
		return i18n.T("uc.cdc")
	case "03":
		return i18n.T("uc.hid")
	case "05":
		return i18n.T("uc.physical")
	case "06":
		return i18n.T("uc.image")
	case "07":
		return i18n.T("uc.printer")
	case "08":
		return i18n.T("uc.mass")
	case "09":
		return i18n.T("uc.hub")
	case "0a":
		return i18n.T("uc.cdcdata")
	case "0b":
		return i18n.T("uc.smartcard")
	case "0d":
		return i18n.T("uc.content")
	case "0e":
		return i18n.T("uc.video")
	case "0f":
		return i18n.T("uc.health")
	case "10":
		return i18n.T("uc.cdcpcm")
	case "dc":
		return i18n.T("uc.diagnostic")
	case "e0":
		return i18n.T("uc.wireless")
	case "ef":
		return i18n.T("uc.misc")
	case "fe":
		return i18n.T("uc.app")
	case "ff":
		return i18n.T("uc.vendor")
	default:
		return i18n.T("uc.unknown", strings.TrimSpace(code))
	}
}
