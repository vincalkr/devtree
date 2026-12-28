package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"devtree/internal/i18n"
	"devtree/internal/probe"
	"devtree/internal/ui"
	"devtree/internal/version"
)

func main() {
	dump := flag.Bool("dump", false, "print the device tree in the terminal")
	jsonOut := flag.Bool("json", false, "print the snapshot as JSON")
	interval := flag.Int("interval", 2, "seconds between automatic refreshes")
	lang := flag.String("lang", "it", "language code: it, en, es, fr, de")
	showVersion := flag.Bool("version", false, "print version information and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println(version.String())
		return
	}

	i18n.Set(*lang)
	if *dump || *jsonOut {
		snap := probe.Collect()
		if *jsonOut {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			if err := enc.Encode(snap); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			return
		}
		printTree(snap)
		return
	}
	ui.Run(*interval)
}

func printTree(snap *probe.Snapshot) {
	for _, root := range snap.Roots {
		printNode(root, 0)
	}
	fmt.Printf("\nUSB: %d · Hub: %d · %s: %d · PCIe: %d · %s %s\n",
		snap.Counts.USBDevices, snap.Counts.Hubs,
		i18n.T("ui.disks"), snap.Counts.Disks, snap.Counts.PCIeDevices,
		i18n.T("ui.updated"), snap.Timestamp.Format(time.RFC3339))
}

func printNode(d *probe.Device, depth int) {
	indent := strings.Repeat("  ", depth)
	line := d.Name
	if d.Subtitle != "" {
		line += "  [" + d.Subtitle + "]"
	}
	fmt.Printf("%s%s %s\n", indent, glyph(d), line)
	if d.Kind == probe.KindUSBDevice || d.Kind == probe.KindHub || d.Kind == probe.KindRootHub {
		fmt.Printf("%s  └ %s · %s · %s\n", indent, d.Location, d.ActiveProtocol, d.Capability)
	}
	for _, c := range d.Children {
		printNode(c, depth+1)
	}
}

func glyph(d *probe.Device) string {
	switch d.Kind {
	case probe.KindSection:
		return "■"
	case probe.KindController, probe.KindRootHub:
		return "▣"
	case probe.KindHub:
		return "┬"
	case probe.KindUSBDevice:
		return "▸"
	case probe.KindStorage:
		return "▤"
	case probe.KindPartition:
		return "·"
	default:
		return "▪"
	}
}
