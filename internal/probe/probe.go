package probe

import (
	"sort"
	"strings"
	"time"

	"devtree/internal/i18n"
)

// Collect reads sysfs and returns a complete topology snapshot.
func Collect() *Snapshot {
	usb := probeUSB()
	pci := probePCI()
	disks := probeBlock()

	usbDisks := make(map[string][]*Device)
	for _, disk := range disks {
		if name := usbPathName(disk.SysPath); name != "" {
			if u, ok := usb[name]; ok {
				disk.ParentID = "usb:" + name
				disk.PCIController = u.PCIController
				disk.Location = i18n.T("tr.usb") + " " + u.PortPath + " · " + u.Location
				usbDisks[name] = append(usbDisks[name], disk)
				continue
			}
		}
		if disk.PCIController != "" {
			if p, ok := pci[disk.PCIController]; ok {
				disk.PCILinkSpeed = p.PCILinkSpeed
				disk.PCILinkWidth = p.PCILinkWidth
				disk.PCIMaxLinkSpeed = p.PCIMaxLinkSpeed
				disk.PCIMaxLinkWidth = p.PCIMaxLinkWidth
				disk.PCIBandwidth = p.PCIBandwidth
				disk.Location = "PCIe " + p.PCILinkSpeed + " " + fmtWidth(p.PCILinkWidth) + " · " + p.Location
			}
		}
	}

	snap := &Snapshot{
		Timestamp: time.Now(),
		ByID:      make(map[string]*Device),
	}

	// Section 1: USB physical topology.
	usbSection := &Device{
		ID:       "section:usb",
		Kind:     KindSection,
		Name:     i18n.T("sec.usb.name"),
		Subtitle: i18n.T("sec.usb.sub"),
		Location: "/sys/bus/usb/devices",
	}

	rootByController := make(map[string][]*Device)
	var orphanRoots []*Device
	for _, name := range sortedKeys(usb) {
		d := usb[name]
		if d.Kind != KindRootHub {
			continue
		}
		if d.PCIController != "" {
			rootByController[d.PCIController] = append(rootByController[d.PCIController], d)
		} else {
			orphanRoots = append(orphanRoots, d)
		}
	}
	usedControllers := make(map[string]bool)
	for _, pc := range sortedKeys(rootByController) {
		usedControllers[pc] = true
		var ctrl *Device
		if p, ok := pci[pc]; ok {
			c := *p
			c.Kind = KindController
			c.ParentID = usbSection.ID
			if c.Vendor != "" {
				c.Name = i18n.T("ctrl.usb", c.Vendor)
			} else {
				c.Name = i18n.T("ctrl.usb", c.Location)
			}
			c.Subtitle = c.Location + " · " + c.PCILinkSpeed + " " + fmtWidth(c.PCILinkWidth)
			ctrl = &c
		} else {
			ctrl = &Device{
				ID:       "pci:" + pc,
				Kind:     KindController,
				Name:     i18n.T("ctrl.usb", pc),
				Subtitle: pc,
				Location: pc,
				ParentID: usbSection.ID,
				SysPath:  "/sys/bus/pci/devices/" + pc,
			}
		}
		for _, root := range rootByController[pc] {
			attachUSBTree(root, usb, usbDisks, ctrl)
		}
		usbSection.Children = append(usbSection.Children, ctrl)
	}
	for _, root := range orphanRoots {
		attachUSBTree(root, usb, usbDisks, usbSection)
	}

	// Section 2: internal storage (disks not attached via USB).
	storageSection := &Device{
		ID:       "section:storage",
		Kind:     KindSection,
		Name:     i18n.T("sec.storage.name"),
		Subtitle: i18n.T("sec.storage.sub"),
		Location: "/sys/block",
	}
	for _, disk := range disks {
		if strings.HasPrefix(disk.ParentID, "usb:") {
			continue
		}
		disk.ParentID = storageSection.ID
		storageSection.Children = append(storageSection.Children, disk)
	}
	if len(storageSection.Children) == 0 {
		storageSection.Subtitle = i18n.T("sec.storage.empty")
	}

	// Section 3: other PCIe devices grouped by class.
	pcieSection := &Device{
		ID:       "section:pcie",
		Kind:     KindSection,
		Name:     i18n.T("sec.pcie.name"),
		Subtitle: i18n.T("sec.pcie.sub"),
		Location: "/sys/bus/pci/devices",
	}
	groups := make(map[string][]*Device)
	for _, addr := range sortedKeys(pci) {
		d := pci[addr]
		if usedControllers[addr] || isStorageController(d) || isBridge(d) || isUSBController(d) {
			continue
		}
		groups[d.ClassName] = append(groups[d.ClassName], d)
	}
	for _, className := range sortedKeys(groups) {
		group := &Device{
			ID:       "group:pcie:" + className,
			Kind:     KindSection,
			Name:     className,
			Subtitle: plural(len(groups[className])),
			ParentID: pcieSection.ID,
		}
		for _, d := range groups[className] {
			c := *d
			c.ParentID = group.ID
			if c.PCILinkSpeed != "" {
				c.Subtitle = c.PCILinkSpeed + " " + fmtWidth(c.PCILinkWidth) + " · " + c.Driver
			}
			group.Children = append(group.Children, &c)
		}
		pcieSection.Children = append(pcieSection.Children, group)
	}

	snap.Roots = []*Device{usbSection, storageSection, pcieSection}
	index(snap)
	return snap
}

func attachUSBTree(parent *Device, usb map[string]*Device, usbDisks map[string][]*Device, treeParent *Device) {
	parent.ParentID = treeParent.ID
	treeParent.Children = append(treeParent.Children, parent)
	for _, disk := range usbDisks[parent.PortPath] {
		disk.ParentID = parent.ID
		parent.Children = append(parent.Children, disk)
	}
	children := make([]*Device, 0)
	for _, name := range sortedKeys(usb) {
		d := usb[name]
		if d.Kind == KindRootHub {
			continue
		}
		// Match direct USB children by parent sysfs name (root hub or hub).
		parentName := parentUSBName(name)
		expected := strings.TrimPrefix(parent.ID, "usb:")
		if parentName == expected {
			children = append(children, d)
		}
	}
	for _, child := range children {
		attachUSBTree(child, usb, usbDisks, parent)
	}
}

func isStorageController(d *Device) bool {
	return d.Driver == "nvme" || d.ClassName == i18n.T("pci.nvme") || d.ClassName == i18n.T("pci.sata")
}

func isBridge(d *Device) bool {
	return d.ClassName == i18n.T("pci.bridge_pcie") || d.Driver == "pcieport"
}

func isUSBController(d *Device) bool {
	drv := strings.ToLower(d.Driver)
	return strings.Contains(drv, "xhci") || strings.Contains(drv, "ehci") ||
		strings.Contains(drv, "ohci") || strings.Contains(drv, "uhci")
}

func index(snap *Snapshot) {
	var walk func(d *Device)
	walk = func(d *Device) {
		snap.ByID[d.ID] = d
		switch d.Kind {
		case KindUSBDevice:
			snap.Counts.USBDevices++
		case KindHub, KindRootHub:
			snap.Counts.Hubs++
		case KindStorage:
			snap.Counts.Disks++
		case KindPCIeDevice:
			snap.Counts.PCIeDevices++
		}
		for _, child := range d.Children {
			walk(child)
		}
	}
	for _, root := range snap.Roots {
		walk(root)
	}
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func plural(n int) string {
	if n == 1 {
		return "1 " + i18n.T("plural.device")
	}
	return itoa(n) + " " + i18n.T("plural.devices")
}

// Details returns ordered key/value fields for the detail pane.
func Details(d *Device) []Field {
	if d == nil {
		return nil
	}
	var f []Field
	add := func(label, value string) {
		if value != "" && value != "—" {
			f = append(f, Field{label, value})
		}
	}
	add(i18n.T("f.name"), d.Name)
	add(i18n.T("f.type"), kindLabel(d.Kind))
	add(i18n.T("f.vendor"), d.Vendor)
	add(i18n.T("f.product"), d.Product)
	add(i18n.T("f.id"), d.DeviceID)
	add(i18n.T("f.class"), d.ClassName)
	add(i18n.T("f.serial"), d.Serial)
	add(i18n.T("f.driver"), d.Driver)

	switch d.Kind {
	case KindRootHub, KindHub, KindUSBDevice:
		add(i18n.T("f.location"), d.Location)
		add(i18n.T("f.path"), d.PortPath)
		add(i18n.T("f.bus"), busDevLabel(d))
		add(i18n.T("f.protocol"), d.ActiveProtocol)
		add(i18n.T("f.speed"), d.SpeedLabel)
		if d.MaxPortSpeedMbps > d.SpeedMbps && d.MaxPortSpeedMbps > 0 {
			add(i18n.T("f.upstream"), FormatMbps(d.MaxPortSpeedMbps))
		}
		add(i18n.T("f.lanes"), laneLabel(d.Lanes))
		add(i18n.T("f.spec"), d.Capability)
		add(i18n.T("f.version"), d.USBVersion)
		add(i18n.T("f.power"), powerLabel(d.PowerMA))
		if len(d.Interfaces) > 0 {
			add(i18n.T("f.interfaces"), strings.Join(d.Interfaces, "\n"))
		}
		if d.PCIController != "" {
			add(i18n.T("f.pci_ctrl"), d.PCIController)
		}
	case KindStorage, KindPartition:
		add(i18n.T("f.connection"), d.Location)
		add(i18n.T("f.transport"), d.Transport)
		add(i18n.T("f.capacity"), HumanBytes(d.CapacityBytes))
		if d.Kind == KindStorage {
			add(i18n.T("f.removable"), yesNo(d.Removable))
			add(i18n.T("f.rotational"), yesNo(d.Rotational))
		}
		if len(d.Mounts) > 0 {
			add(i18n.T("f.mounts"), strings.Join(d.Mounts, "\n"))
		}
		if d.PCIController != "" {
			add(i18n.T("f.pci_ctrl"), d.PCIController)
		}
		if d.PCILinkSpeed != "" {
			add(i18n.T("f.pci_link"), d.PCILinkSpeed+" "+fmtWidth(d.PCILinkWidth))
			add(i18n.T("f.pci_max"), d.PCIMaxLinkSpeed+" "+fmtWidth(d.PCIMaxLinkWidth))
			add(i18n.T("f.bandwidth"), d.PCIBandwidth)
		}
	case KindController:
		add(i18n.T("f.pci_addr"), d.Location)
		add(i18n.T("f.pci_link"), d.PCILinkSpeed+" "+fmtWidth(d.PCILinkWidth))
		add(i18n.T("f.pci_max"), d.PCIMaxLinkSpeed+" "+fmtWidth(d.PCIMaxLinkWidth))
		add(i18n.T("f.bandwidth"), d.PCIBandwidth)
	case KindPCIeDevice:
		add(i18n.T("f.pci_addr"), d.Location)
		add(i18n.T("f.pci_link_active"), d.PCILinkSpeed+" "+fmtWidth(d.PCILinkWidth))
		add(i18n.T("f.pci_max"), d.PCIMaxLinkSpeed+" "+fmtWidth(d.PCIMaxLinkWidth))
		add(i18n.T("f.bandwidth"), d.PCIBandwidth)
	}
	for _, e := range d.Extra {
		add(e.Label, e.Value)
	}
	if d.SysPath != "" {
		add(i18n.T("f.sysfs"), d.SysPath)
	}
	return f
}

func kindLabel(k Kind) string {
	switch k {
	case KindSection:
		return i18n.T("kind.section")
	case KindController:
		return i18n.T("kind.controller")
	case KindRootHub:
		return i18n.T("kind.roothub")
	case KindHub:
		return i18n.T("kind.hub")
	case KindUSBDevice:
		return i18n.T("kind.usb")
	case KindStorage:
		return i18n.T("kind.storage")
	case KindPartition:
		return i18n.T("kind.partition")
	case KindPCIeDevice:
		return i18n.T("kind.pcie")
	default:
		return string(k)
	}
}

func busDevLabel(d *Device) string {
	if d.Bus == 0 {
		return "—"
	}
	return "Bus " + itoa(d.Bus)
}

func laneLabel(n int) string {
	if n <= 0 {
		return ""
	}
	return itoa(n) + " " + i18n.T("unit.lane")
}

func powerLabel(ma int) string {
	if ma <= 0 {
		return ""
	}
	return itoa(ma) + " mA"
}

func yesNo(b bool) string {
	if b {
		return i18n.T("yes")
	}
	return i18n.T("no")
}
