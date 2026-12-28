# DevTree

A desktop application that shows how every device is physically connected to your Linux machine: which USB port an external drive is plugged into, which USB protocol and speed are actually negotiated, and how internal storage and PCIe devices are linked.

It compiles to a **single standalone executable** (Go + Fyne). No Python runtime, no external CLI tools (`lsusb`, `lspci`, `lsblk`): everything is read directly from `/sys`, `/proc/self/mountinfo`, `/run/udev/data` and `/usr/share/misc/{pci,usb}.ids`.

![DevTree dark theme](docs/screenshot.png)

## Features

- **USB physical topology tree**: PCI controller → root hub → hubs → ports → devices
  - Bus and port number (`Bus 002 · port 002`, nested hub paths such as `5.1`)
  - Active protocol and negotiated speed (`USB 3.2 Gen 1 / SuperSpeed 5 Gbps`, `USB 2.0 High-Speed 480 Mbps`, `USB 3.2 Gen 2x2 20 Gbps`, `USB4`, …)
  - Upstream port capability (e.g. a 5 Gbps device on a 10 Gbps port), lane count, declared USB spec (`bcdUSB`), power draw, driver and interfaces
  - External disks appear as children of the USB device they are attached to
- **Internal storage**: NVMe/SATA disks, capacity, partitions, mount points, PCIe link for NVMe and real model/serial from udev
- **PCIe devices**: grouped by class with active link generation and width (e.g. `Gen4 x16`) and estimated bandwidth
- **Dark theme** enabled by default with a toolbar switch (preference saved across restarts)
- **Multi-language UI**: Italian, English, Spanish, French and German, switchable at runtime (preference saved)
- Auto-refresh every 2 s (toggleable) plus manual refresh
- Search by name, port, driver, serial, mount point or protocol
- Expand / collapse all, export the current snapshot as JSON, copy selected device details
- **Info** dialog with the author (Vincenzo Calendini) and a clickable link to the GitHub repository
- **Versioning**: every build stamps version (git tag or `VERSION` file), commit and build date; visible in the Info dialog and with `-version`

## Build

Requires Go 1.24 or newer.

```bash
./build.sh          # produces bin/devtree
# or
make build
```

`build.sh` builds with `-trimpath -ldflags="-s -w"` and strips the binary. It also injects the version info (`-X devtree/internal/version.…`): the version is the exact git tag on HEAD if present, otherwise the content of the `VERSION` file (otherwise the commit hash); a `+dirty` suffix marks uncommitted changes. Bump the release by editing `VERSION` and tagging: `git tag v$(cat VERSION)`. The result is one ~25 MB ELF executable linked only against standard system libraries (`libc`, `libm`, `libGL`, `libX11`); at runtime a Linux desktop with OpenGL/X11 is required.

```bash
make test           # run unit tests
```

## Usage

```bash
./bin/devtree                    # launch the GUI (auto-refresh every 2 s)
./bin/devtree -interval 5        # custom refresh interval
./bin/devtree -dump              # print the device tree in the terminal
./bin/devtree -json              # print the snapshot as JSON
./bin/devtree -lang en -dump     # choose language for CLI output (it, en, es, fr, de)
./bin/devtree -version           # print version, commit and build date
```

## Install and uninstall

`install.sh` compiles the standalone binary and installs it together with `devtree.desktop` and the application icon (PNG at 48/64/128/256 px plus scalable SVG):

```bash
./install.sh            # system-wide: /usr/local/bin, /usr/share/applications, /usr/share/icons
./install.sh --user     # current user only: ~/.local

./uninstall.sh          # remove the system-wide installation
./uninstall.sh --user   # remove the user installation
```

Both scripts elevate with `sudo` when needed and refresh the desktop/icon caches. User preferences (`~/.config/fyne/devtree.device.map`) are preserved on uninstall. After installation DevTree appears in the application menu as **DevTree**.

## Data sources

| Source | Information |
| --- | --- |
| `/sys/bus/usb/devices` | USB topology, bus/port path, `speed`, `version`, `rx_lanes`/`tx_lanes`, `bMaxPower`, interfaces, drivers |
| `/sys/bus/pci/devices` | PCI vendor/device/class, `current_link_speed`, `current_link_width` |
| `/sys/block` | Disks, partitions, capacity, rotational/removable flags |
| `/proc/self/mountinfo` | Mount points matched by major:minor |
| `/run/udev/data/b<maj>:<min>` | Actual disk model, serial, WWN, SATA signalling |
| `/usr/share/misc/pci.ids`, `usb.ids` | Human-readable vendor and device names |

## Limitations

- Linux only (relies on sysfs).
- The kernel does not expose the silkscreen label printed next to a physical USB socket on the motherboard; DevTree shows the bus/port number, hub path and PCI controller address instead.
- SATA link speed reported by udev is the maximum supported by the device, not always the negotiated rate; unavailable values are omitted.

## Project layout

```
main.go                 CLI flags and entry point
internal/probe/         sysfs/udev/pci.ids readers, correlation, tree model
internal/i18n/          translation catalog and runtime language switch
internal/ui/            Fyne desktop interface
internal/version/       build info (version, commit, date) injected by build.sh
build.sh, Makefile      standalone build
install.sh, uninstall.sh  system / user installation
devtree.desktop         desktop launcher
VERSION                 fallback version when HEAD has no git tag
assets/                 SVG/PNG application icon (hicolor)
docs/screenshot.png     dark-theme screenshot
LICENSE                 MIT license
```

## Adding a language

Add a `Language` entry to `i18n.Supported` in `internal/i18n/i18n.go` and a complete translation map in `internal/i18n/catalog.go`. `go test ./internal/i18n` checks that every language has the same set of keys.

## License

MIT — see [LICENSE](LICENSE).
