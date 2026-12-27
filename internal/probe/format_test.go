package probe

import "testing"

func TestUSBSpeed(t *testing.T) {
	cases := []struct {
		mbps, lanes int
		version     string
		want        string
	}{
		{1, 0, "1.10", "USB 1.1 (Low-Speed, 1.5 Mbps)"},
		{12, 0, "1.10", "USB 1.1 (Full-Speed, 12 Mbps)"},
		{480, 0, "2.00", "USB 2.0 (High-Speed, 480 Mbps)"},
		{5000, 1, "3.00", "USB 3.2 Gen 1 / USB 3.0 (SuperSpeed, 5 Gbps)"},
		{10000, 1, "3.10", "USB 3.2 Gen 2 (SuperSpeed+, 10 Gbps)"},
		{20000, 2, "3.20", "USB 3.2 Gen 2x2 (SuperSpeed+, 2 lane, 20 Gbps)"},
		{40000, 2, "4.00", "USB4 (40 Gbps)"},
	}
	for _, c := range cases {
		got := USBSpeed(c.mbps, c.lanes, c.version).Protocol
		if got != c.want {
			t.Errorf("USBSpeed(%d,%d,%q) = %q, want %q", c.mbps, c.lanes, c.version, got, c.want)
		}
	}
}

func TestUSBCapability(t *testing.T) {
	if got := USBCapability("3.00"); got != "USB 3.0 / 3.2 Gen 1 (fino a 5 Gbps)" {
		t.Errorf("unexpected capability: %q", got)
	}
	if got := USBCapability(" 2.00"); got != "USB 2.0 (fino a 480 Mbps)" {
		t.Errorf("unexpected capability: %q", got)
	}
}

func TestPCIGenerationAndBandwidth(t *testing.T) {
	if got := PCIGeneration("16.0 GT/s PCIe"); got != "16.0 GT/s PCIe · Gen4" {
		t.Errorf("unexpected generation: %q", got)
	}
	if got := PCIBandwidthEstimate("8.0 GT/s PCIe", 4); got != "~3.9 GB/s" {
		t.Errorf("unexpected bandwidth: %q", got)
	}
}

func TestHumanBytes(t *testing.T) {
	if got := HumanBytes(1000000000000); got != "1.0 TB" {
		t.Errorf("unexpected size: %q", got)
	}
	if got := HumanBytes(0); got != "0 B" {
		t.Errorf("unexpected size: %q", got)
	}
}
