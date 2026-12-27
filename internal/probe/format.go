package probe

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"devtree/internal/i18n"
)

// SpeedInfo describes the signalling rate negotiated on a USB link.
type SpeedInfo struct {
	Label    string
	Protocol string
	Short    string
}

// USBSpeed returns the protocol and negotiated speed for a sysfs speed value (Mbps).
func USBSpeed(mbps, lanes int, usbVersion string) SpeedInfo {
	switch {
	case mbps >= 80000:
		return SpeedInfo{"80 Gbps", i18n.T("usb.p80"), "USB4 80G"}
	case mbps >= 40000:
		if strings.HasPrefix(usbVersion, "4") {
			return SpeedInfo{"40 Gbps", i18n.T("usb.p40u4"), "USB4 40G"}
		}
		return SpeedInfo{"40 Gbps", i18n.T("usb.p40"), "SS+ 40G"}
	case mbps >= 20000:
		return SpeedInfo{"20 Gbps", i18n.T("usb.p20"), "SS+ 20G"}
	case mbps >= 10000:
		return SpeedInfo{"10 Gbps", i18n.T("usb.p10"), "SS+ 10G"}
	case mbps >= 5000:
		return SpeedInfo{"5 Gbps", i18n.T("usb.p5"), "SS 5G"}
	case mbps >= 480:
		return SpeedInfo{"480 Mbps", i18n.T("usb.p480"), "HS 480M"}
	case mbps >= 12:
		return SpeedInfo{"12 Mbps", i18n.T("usb.p12"), "FS 12M"}
	case mbps > 0:
		return SpeedInfo{"1.5 Mbps", i18n.T("usb.p1"), "LS 1.5M"}
	default:
		return SpeedInfo{"—", i18n.T("usb.unknown"), "—"}
	}
}

// USBCapability maps sysfs "version" (bcdUSB) to the spec the device implements.
func USBCapability(version string) string {
	v := strings.TrimSpace(version)
	switch {
	case strings.HasPrefix(v, "4"):
		return i18n.T("usb.cap40")
	case strings.HasPrefix(v, "3.2"):
		return i18n.T("usb.cap32")
	case strings.HasPrefix(v, "3.1"):
		return i18n.T("usb.cap31")
	case strings.HasPrefix(v, "3.0"):
		return i18n.T("usb.cap30")
	case strings.HasPrefix(v, "2."):
		return i18n.T("usb.cap20")
	case strings.HasPrefix(v, "1.1"):
		return i18n.T("usb.cap11")
	case strings.HasPrefix(v, "1.0"):
		return i18n.T("usb.cap10")
	case v == "":
		return "—"
	default:
		return i18n.T("usb.cap_other", v)
	}
}

// PCIGeneration converts a current_link_speed string into a PCIe generation label.
func PCIGeneration(speed string) string {
	s := strings.ToLower(speed)
	gen := ""
	switch {
	case strings.Contains(s, "64.0"):
		gen = "Gen6"
	case strings.Contains(s, "32.0"):
		gen = "Gen5"
	case strings.Contains(s, "16.0"):
		gen = "Gen4"
	case strings.Contains(s, "8.0"):
		gen = "Gen3"
	case strings.Contains(s, "5.0"):
		gen = "Gen2"
	case strings.Contains(s, "2.5"):
		gen = "Gen1"
	}
	if gen == "" {
		return strings.TrimSpace(speed)
	}
	return fmt.Sprintf("%s · %s", strings.TrimSpace(speed), gen)
}

// PCIBandwidthEstimate returns a rough usable throughput for a PCIe link.
func PCIBandwidthEstimate(speed string, width int) string {
	if width <= 0 {
		return "—"
	}
	var gt, efficiency float64
	switch {
	case strings.Contains(speed, "64.0"):
		gt, efficiency = 64.0, 0.945
	case strings.Contains(speed, "32.0"):
		gt, efficiency = 32.0, 0.985
	case strings.Contains(speed, "16.0"):
		gt, efficiency = 16.0, 0.985
	case strings.Contains(speed, "8.0"):
		gt, efficiency = 8.0, 0.985
	case strings.Contains(speed, "5.0"):
		gt, efficiency = 5.0, 0.8
	case strings.Contains(speed, "2.5"):
		gt, efficiency = 2.5, 0.8
	default:
		return "—"
	}
	gbps := gt * efficiency * float64(width) / 8.0
	return fmt.Sprintf("~%.1f GB/s", gbps)
}

// HumanBytes formats a byte count using decimal (SI) units.
func HumanBytes(b uint64) string {
	if b == 0 {
		return "0 B"
	}
	units := []string{"B", "kB", "MB", "GB", "TB", "PB"}
	f := float64(b)
	i := 0
	for f >= 1000 && i < len(units)-1 {
		f /= 1000
		i++
	}
	if i == 0 {
		return fmt.Sprintf("%d B", b)
	}
	return fmt.Sprintf("%.1f %s", f, units[i])
}

// ParseUint reads a numeric sysfs attribute, returning 0 on failure.
func ParseUint(s string) uint64 {
	v, err := strconv.ParseUint(strings.TrimSpace(s), 10, 64)
	if err != nil {
		return 0
	}
	return v
}

// ParseInt reads a numeric sysfs attribute, returning 0 on failure.
func ParseInt(s string) int {
	v, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return 0
	}
	return v
}

// FormatMbps renders a USB speed in Mbps using Gbps where appropriate.
func FormatMbps(mbps int) string {
	if mbps >= 1000 {
		return fmt.Sprintf("%.1f Gbps", float64(mbps)/1000)
	}
	if mbps > 0 {
		return fmt.Sprintf("%d Mbps", mbps)
	}
	return "—"
}

func itoa(n int) string { return strconv.Itoa(n) }

// RoundGB rounds a byte count to a friendly disk capacity label.
func RoundGB(b uint64) string {
	if b == 0 {
		return "—"
	}
	gb := float64(b) / 1e9
	if gb >= 100 {
		return fmt.Sprintf("%.0f GB", math.Round(gb))
	}
	return fmt.Sprintf("%.1f GB", gb)
}
