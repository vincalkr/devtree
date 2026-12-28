package ui

import (
	"testing"

	"devtree/internal/probe"
)

func dev(id, name string, children ...*probe.Device) *probe.Device {
	return &probe.Device{ID: id, Name: name, Children: children}
}

// fixture topology:
//
//	usb ─── hub-a ─── cam "Samsung Camera"     (matches "samsung")
//	    └── hub-b ─── disk "USB Disk"
//	storage ─ nvme "NVMe Samsung 970" ─ part1  (nvme matches "samsung")
//	pcie ─── gpu "NVIDIA GPU"
func fixture() *state {
	cam := dev("cam", "Samsung Camera")
	hubA := dev("hub-a", "Root Hub USB 480 Mbit", cam)
	hubB := dev("hub-b", "Root Hub USB 5 Gbps", dev("disk", "USB Disk"))
	usb := dev("usb", "USB topology", hubA, hubB)
	nvme := dev("nvme", "NVMe Samsung 970 EVO", dev("part1", "part1"))
	storage := dev("storage", "Internal storage", nvme)
	pcie := dev("pcie", "PCIe devices", dev("gpu", "NVIDIA GPU"))

	roots := []*probe.Device{usb, storage, pcie}
	byID := make(map[string]*probe.Device)
	var index func(d *probe.Device)
	index = func(d *probe.Device) {
		byID[d.ID] = d
		for _, c := range d.Children {
			index(c)
		}
	}
	for _, r := range roots {
		index(r)
	}
	return &state{snap: &probe.Snapshot{Roots: roots, ByID: byID}}
}

func TestFilteredIDSEmptyFilter(t *testing.T) {
	s := fixture()
	s.filter = ""
	if got := len(s.filteredIDs()); got != len(s.snap.ByID) {
		t.Errorf("empty filter: got %d visible nodes, want %d", got, len(s.snap.ByID))
	}
}

func TestFilteredIDsShowsOnlyMatchesAndAncestors(t *testing.T) {
	s := fixture()
	s.filter = "samsung"
	want := map[string]bool{
		"usb": true, "hub-a": true, "cam": true, // path to the camera
		"storage": true, "nvme": true, // path to the NVMe disk
	}
	got := s.filteredIDs()
	if len(got) != len(want) {
		t.Errorf("got %v, want %v", got, want)
	}
	for id := range want {
		if !got[id] {
			t.Errorf("missing %q", id)
		}
	}
}

func TestFilteredIDsHidesSiblingsOfMatches(t *testing.T) {
	s := fixture()
	// "nvme" matches only the disk: its partition and every other
	// branch (hubs, camera, GPU) must disappear.
	s.filter = "nvme"
	got := s.filteredIDs()
	want := map[string]bool{"storage": true, "nvme": true}
	if len(got) != len(want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
