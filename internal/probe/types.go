package probe

import "time"

// Kind identifies the type of a node in the device tree.
type Kind string

const (
	KindSection    Kind = "section"
	KindController Kind = "controller" // PCI USB controller or PCIe root device
	KindRootHub    Kind = "root_hub"
	KindHub        Kind = "hub"
	KindUSBDevice  Kind = "usb_device"
	KindStorage    Kind = "storage"
	KindPartition  Kind = "partition"
	KindPCIeDevice Kind = "pcie_device"
)

// Device is a node of the collected topology.
type Device struct {
	ID       string
	ParentID string
	Kind     Kind

	Name       string
	Subtitle   string
	Vendor     string
	Product    string
	DeviceID   string // vid:pid for USB/PCI
	Serial     string
	Driver     string
	ClassName  string // USB or PCI class description
	Interfaces []string

	// Topology / physical location
	Bus           int
	Port          int    // port number on the parent hub
	PortPath      string // e.g. 2-2 or 8-5.1
	Location      string // human readable location
	SysPath       string
	PCIController string // PCI address of the USB controller, when known

	// USB link
	SpeedMbps        int
	SpeedLabel       string
	ActiveProtocol   string
	Capability       string
	MaxPortSpeedMbps int
	Lanes            int
	PowerMA          int
	USBVersion       string

	// PCI link
	PCILinkSpeed    string
	PCILinkWidth    int
	PCIMaxLinkSpeed string
	PCIMaxLinkWidth int
	PCIBandwidth    string

	// Storage
	Transport     string // USB, NVMe, SATA, ...
	CapacityBytes uint64
	CapacityLabel string
	Removable     bool
	Rotational    bool
	Mounts        []string

	Children []*Device
	Extra    []Field // additional properties (e.g. from udev)
}

// Snapshot is a complete reading of the system topology at a given instant.
type Snapshot struct {
	Timestamp time.Time
	Roots     []*Device
	ByID      map[string]*Device
	Counts    Counts
}

// Counts summarises the devices found in a snapshot.
type Counts struct {
	USBDevices  int
	Hubs        int
	Disks       int
	PCIeDevices int
	Mounts      int
}

// Field is a key/value pair shown in the detail panel.
type Field struct {
	Label string
	Value string
}
