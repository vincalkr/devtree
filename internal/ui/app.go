package ui

import (
	"encoding/json"
	"fmt"
	"image/color"
	"net/url"
	"sort"
	"strings"
	"time"

	"devtree/internal/i18n"
	"devtree/internal/probe"
	"devtree/internal/version"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type state struct {
	window      fyne.Window
	tree        *widget.Tree
	details     *fyne.Container
	status      *widget.Label
	search      *widget.Entry
	auto        *widget.Check
	themeCheck  *widget.Check
	refreshBtn  *widget.Button
	expandBtn   *widget.Button
	collapseBtn *widget.Button
	exportBtn   *widget.Button
	infoBtn     *widget.Button
	langSelect  *widget.Select
	prefs       fyne.Preferences
	dark        bool
	snap        *probe.Snapshot
	byID        map[string]*probe.Device
	children    map[string][]string
	roots       []string
	selected    string
	filter      string
	interval    int
	autoOn      bool
}

// Run opens the desktop window and refreshes the topology every interval seconds.
func Run(interval int) {
	if interval < 1 {
		interval = 2
	}
	a := app.NewWithID("devtree.device.map")
	i18n.Set(a.Preferences().StringWithFallback("language", "it"))
	dark := a.Preferences().BoolWithFallback("darkTheme", true)
	if dark {
		a.Settings().SetTheme(theme.DarkTheme())
	} else {
		a.Settings().SetTheme(theme.LightTheme())
	}

	s := &state{interval: interval, autoOn: true, prefs: a.Preferences(), dark: dark}
	w := a.NewWindow(i18n.T("app.title"))
	w.Resize(fyne.NewSize(1320, 820))
	w.CenterOnScreen()
	s.window = w

	s.tree = widget.NewTree(
		func(uid widget.TreeNodeID) []widget.TreeNodeID {
			if uid == "" {
				return s.roots
			}
			return s.children[uid]
		},
		func(uid widget.TreeNodeID) bool {
			if uid == "" {
				return true // virtual root holding the three sections
			}
			return len(s.children[uid]) > 0
		},
		s.createNode,
		s.updateNode,
	)
	s.tree.OnSelected = func(uid widget.TreeNodeID) {
		s.selected = string(uid)
		s.renderDetails()
	}
	s.tree.OnUnselected = func(uid widget.TreeNodeID) {
		if s.selected == string(uid) {
			s.selected = ""
		}
	}

	toolbar := s.buildToolbar()
	s.status = widget.NewLabel("")
	statusBar := container.NewHBox(s.status)
	treeScroll := container.NewScroll(s.tree)
	detailScroll := container.NewScroll(container.NewVBox())
	s.details = detailScroll.Content.(*fyne.Container)
	split := container.NewHSplit(treeScroll, detailScroll)
	split.SetOffset(0.58)
	w.SetContent(container.NewBorder(toolbar, statusBar, nil, nil, split))

	s.refresh(false) // the tree starts collapsed and nothing is selected
	go func() {
		ticker := time.NewTicker(time.Duration(interval) * time.Second)
		for range ticker.C {
			if s.autoOn {
				fyne.Do(func() { s.refresh(false) })
			}
		}
	}()

	w.SetOnClosed(func() { s.autoOn = false })
	w.ShowAndRun()
}

func (s *state) buildToolbar() fyne.CanvasObject {
	s.refreshBtn = widget.NewButtonWithIcon(i18n.T("ui.refresh"), theme.ViewRefreshIcon(), func() {
		s.refresh(false)
	})
	s.auto = widget.NewCheck(fmt.Sprintf("Auto %ds", s.interval), func(checked bool) {
		s.autoOn = checked
	})
	s.auto.SetChecked(true)

	s.search = widget.NewEntry()
	s.search.SetPlaceHolder(i18n.T("ui.search"))
	s.search.OnChanged = func(text string) {
		s.filter = strings.ToLower(strings.TrimSpace(text))
		s.rebuildTree(true)
	}

	s.expandBtn = widget.NewButtonWithIcon(i18n.T("ui.expand"), theme.MenuDropDownIcon(), func() {
		s.tree.OpenAllBranches()
	})
	s.collapseBtn = widget.NewButtonWithIcon(i18n.T("ui.collapse"), theme.MenuDropUpIcon(), func() {
		s.tree.CloseAllBranches()
	})

	s.exportBtn = widget.NewButtonWithIcon(i18n.T("ui.export"), theme.DocumentSaveIcon(), func() {
		s.exportJSON()
	})
	s.infoBtn = widget.NewButtonWithIcon(i18n.T("ui.info"), theme.InfoIcon(), s.showInfo)

	s.themeCheck = widget.NewCheck(i18n.T("ui.dark"), func(checked bool) {
		s.setDark(checked)
	})
	s.themeCheck.SetChecked(s.dark)

	names := make([]string, 0, len(i18n.Supported))
	currentName := ""
	for _, l := range i18n.Supported {
		names = append(names, l.Name)
		if l.Code == i18n.Current() {
			currentName = l.Name
		}
	}
	s.langSelect = widget.NewSelect(names, func(selected string) {
		for _, l := range i18n.Supported {
			if l.Name == selected {
				i18n.Set(l.Code)
				s.prefs.SetString("language", l.Code)
				break
			}
		}
		s.refreshLabels()
		if s.snap != nil {
			s.snap = probe.Collect()
		}
		s.rebuildTree(false)
		s.updateStatus()
	})
	s.langSelect.SetSelected(currentName)

	left := container.NewHBox(s.refreshBtn, s.auto, widget.NewSeparator())
	right := container.NewHBox(s.themeCheck, widget.NewSeparator(), s.langSelect, s.expandBtn, s.collapseBtn, s.exportBtn, s.infoBtn)
	return container.NewVBox(
		container.NewBorder(nil, nil, left, right, container.NewPadded(s.search)),
		widget.NewSeparator(),
	)
}

func (s *state) refreshLabels() {
	s.window.SetTitle(i18n.T("app.title"))
	s.refreshBtn.SetText(i18n.T("ui.refresh"))
	s.search.SetPlaceHolder(i18n.T("ui.search"))
	s.expandBtn.SetText(i18n.T("ui.expand"))
	s.collapseBtn.SetText(i18n.T("ui.collapse"))
	s.exportBtn.SetText(i18n.T("ui.export"))
	s.infoBtn.SetText(i18n.T("ui.info"))
	s.themeCheck.SetText(i18n.T("ui.dark"))
	s.updateStatus()
}

func (s *state) setDark(dark bool) {
	s.dark = dark
	if dark {
		fyne.CurrentApp().Settings().SetTheme(theme.DarkTheme())
	} else {
		fyne.CurrentApp().Settings().SetTheme(theme.LightTheme())
	}
	s.prefs.SetBool("darkTheme", dark)
	if s.tree == nil || s.details == nil {
		return
	}
	s.tree.Refresh()
	s.renderDetails()
}

const repoURL = "https://github.com/vincalkr/devtree"

func (s *state) showInfo() {
	u, _ := url.Parse(repoURL)
	form := widget.NewForm(
		widget.NewFormItem(i18n.T("info.author"), widget.NewLabel("Vincenzo Calendini")),
		widget.NewFormItem(i18n.T("info.version"), widget.NewLabel(version.String())),
		widget.NewFormItem(i18n.T("info.repo"), widget.NewHyperlink(repoURL, u)),
		widget.NewFormItem(i18n.T("info.license"), widget.NewLabel("MIT")),
	)
	title := "DevTree · " + i18n.T("info.title")
	gap := canvas.NewRectangle(color.Transparent)
	gap.SetMinSize(fyne.NewSize(1, 12))
	footer := &fyne.Container{
		Layout:  layout.NewCustomPaddedVBoxLayout(0),
		Objects: []fyne.CanvasObject{widget.NewSeparator(), gap},
	}
	content := container.NewBorder(form, footer, nil, nil)
	dialog.NewCustom(title, i18n.T("ui.close"), content, s.window).Show()
}

func (s *state) refresh(expand bool) {
	s.snap = probe.Collect()
	if s.selected == "" && expand {
		s.selected = s.defaultSelection()
	}
	s.rebuildTree(expand)
	s.updateStatus()
}

// defaultSelection picks a USB device with an attached disk, or the first USB device.
func (s *state) defaultSelection() string {
	ids := make([]string, 0, len(s.snap.ByID))
	for id := range s.snap.ByID {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	firstUSB := ""
	for _, id := range ids {
		d := s.snap.ByID[id]
		if d.Kind != probe.KindUSBDevice && d.Kind != probe.KindHub {
			continue
		}
		if firstUSB == "" {
			firstUSB = id
		}
		for _, child := range d.Children {
			if child.Kind == probe.KindStorage {
				return id
			}
		}
	}
	return firstUSB
}

func (s *state) rebuildTree(expand bool) {
	if s.snap == nil {
		return
	}
	s.byID = make(map[string]*probe.Device, len(s.snap.ByID))
	s.children = make(map[string][]string)
	s.roots = nil

	visible := s.filteredIDs()
	for _, root := range s.snap.Roots {
		if visible[root.ID] {
			s.roots = append(s.roots, root.ID)
		}
	}
	for id, d := range s.snap.ByID {
		if !visible[id] {
			continue
		}
		s.byID[id] = d
		for _, child := range d.Children {
			if visible[child.ID] {
				s.children[id] = append(s.children[id], child.ID)
			}
		}
	}
	s.tree.Refresh()
	if expand {
		s.tree.OpenAllBranches()
	}
	if s.selected != "" && visible[s.selected] {
		s.tree.Select(s.selected)
		if expand {
			s.tree.ScrollTo(s.selected)
		}
		s.renderDetails()
	} else {
		s.selected = ""
		s.details.RemoveAll()
		s.details.Add(widget.NewLabel(i18n.T("ui.select")))
	}
}

// filteredIDs returns the nodes matching the search string, plus the
// ancestors needed to reach them in the hierarchy. Non-matching branches
// are hidden entirely.
func (s *state) filteredIDs() map[string]bool {
	selected := make(map[string]bool)
	if s.filter == "" {
		for id := range s.snap.ByID {
			selected[id] = true
		}
		return selected
	}
	// subtree[id] is true when the node itself or any of its descendants matches.
	subtree := make(map[string]bool, len(s.snap.ByID))
	var markSubtree func(d *probe.Device) bool
	markSubtree = func(d *probe.Device) bool {
		if d == nil {
			return false
		}
		result := s.selfMatch(d)
		for _, child := range d.Children {
			if markSubtree(child) {
				result = true
			}
		}
		subtree[d.ID] = result
		return result
	}
	for _, root := range s.snap.Roots {
		markSubtree(root)
	}
	var keep func(d *probe.Device)
	keep = func(d *probe.Device) {
		if d == nil || !subtree[d.ID] {
			return
		}
		selected[d.ID] = true
		for _, child := range d.Children {
			keep(child)
		}
	}
	for _, root := range s.snap.Roots {
		keep(root)
	}
	return selected
}

// selfMatch reports whether the search string occurs in any field of the node.
func (s *state) selfMatch(d *probe.Device) bool {
	if d == nil {
		return false
	}
	text := strings.ToLower(strings.Join([]string{
		d.Name, d.Subtitle, d.Vendor, d.Product, d.DeviceID, d.Serial,
		d.Driver, d.ClassName, d.Location, d.PortPath, d.ActiveProtocol,
		d.SpeedLabel, d.Transport, d.PCIController, d.PCILinkSpeed,
		strings.Join(d.Mounts, " "), strings.Join(d.Interfaces, " "),
	}, " "))
	return strings.Contains(text, s.filter)
}

// createNode builds the row widget used by the tree for both branches and leaves.
func (s *state) createNode(branch bool) fyne.CanvasObject {
	icon := widget.NewIcon(theme.FolderIcon())
	name := widget.NewLabel("")
	name.Truncation = fyne.TextTruncateEllipsis
	badge := canvas.NewText("", theme.ForegroundColor())
	badge.TextStyle.Bold = true
	badge.TextSize = 12
	badge.Alignment = fyne.TextAlignTrailing
	return container.NewBorder(nil, nil, icon, badge, name)
}

func (s *state) updateNode(uid widget.TreeNodeID, branch bool, obj fyne.CanvasObject) {
	c := obj.(*fyne.Container)
	d := s.byID[string(uid)]
	if d == nil {
		return
	}
	var icon *widget.Icon
	var name *widget.Label
	var badge *canvas.Text
	for _, o := range c.Objects {
		switch v := o.(type) {
		case *widget.Icon:
			icon = v
		case *widget.Label:
			name = v
		case *canvas.Text:
			badge = v
		}
	}
	if icon != nil {
		icon.SetResource(nodeIcon(d))
	}
	if name != nil {
		name.SetText(d.Name)
	}
	if badge != nil {
		badge.Text = nodeBadge(d) + "  "
		badge.Color = s.badgeColor(d)
		badge.Refresh()
	}
}

func nodeIcon(d *probe.Device) fyne.Resource {
	switch d.Kind {
	case probe.KindSection:
		return theme.FolderOpenIcon()
	case probe.KindController, probe.KindRootHub:
		return theme.ComputerIcon()
	case probe.KindHub:
		return theme.FolderIcon()
	case probe.KindStorage:
		return theme.StorageIcon()
	case probe.KindPartition:
		return theme.FileIcon()
	case probe.KindPCIeDevice:
		return theme.SettingsIcon()
	default:
		return theme.ListIcon()
	}
}

func nodeBadge(d *probe.Device) string {
	switch d.Kind {
	case probe.KindSection:
		return ""
	case probe.KindRootHub, probe.KindHub, probe.KindUSBDevice:
		info := probe.USBSpeed(d.SpeedMbps, d.Lanes, d.USBVersion)
		if d.Kind == probe.KindRootHub {
			return i18n.T("ui.hub_badge", info.Short)
		}
		return info.Short
	case probe.KindStorage, probe.KindPartition:
		return d.CapacityLabel
	case probe.KindController, probe.KindPCIeDevice:
		if d.PCILinkWidth > 0 {
			return fmt.Sprintf("PCIe %s x%d", linkGenShort(d.PCILinkSpeed), d.PCILinkWidth)
		}
		return linkGenShort(d.PCILinkSpeed)
	default:
		return ""
	}
}

func linkGenShort(s string) string {
	for _, g := range []string{"Gen6", "Gen5", "Gen4", "Gen3", "Gen2", "Gen1"} {
		if strings.Contains(s, g) {
			return g
		}
	}
	return s
}

func (s *state) badgeColor(d *probe.Device) color.Color {
	// Palette adattata al tema per mantenere il contrasto dei badge.
	if s.dark {
		switch d.Kind {
		case probe.KindSection:
			return rgb(0x9aa4b2)
		case probe.KindController, probe.KindPCIeDevice:
			return rgb(0xc297ff)
		case probe.KindStorage, probe.KindPartition:
			return rgb(0x56d4b2)
		case probe.KindRootHub, probe.KindHub, probe.KindUSBDevice:
			switch {
			case d.SpeedMbps >= 10000:
				return rgb(0x6cb6ff)
			case d.SpeedMbps >= 5000:
				return rgb(0x56d364)
			case d.SpeedMbps >= 480:
				return rgb(0xffa657)
			default:
				return rgb(0x9aa4b2)
			}
		default:
			return theme.ForegroundColor()
		}
	}
	switch d.Kind {
	case probe.KindSection:
		return rgb(0x8c8c8c)
	case probe.KindController, probe.KindPCIeDevice:
		return rgb(0x6b3fa0)
	case probe.KindStorage, probe.KindPartition:
		return rgb(0x0d7a66)
	case probe.KindRootHub, probe.KindHub, probe.KindUSBDevice:
		switch {
		case d.SpeedMbps >= 10000:
			return rgb(0x0b5cab)
		case d.SpeedMbps >= 5000:
			return rgb(0x1a7f37)
		case d.SpeedMbps >= 480:
			return rgb(0xb25e00)
		default:
			return rgb(0x8c8c8c)
		}
	default:
		return theme.ForegroundColor()
	}
}

func rgb(hex uint32) color.Color {
	return color.NRGBA{R: uint8(hex >> 16), G: uint8((hex >> 8) & 0xff), B: uint8(hex & 0xff), A: 0xff}
}

func (s *state) renderDetails() {
	s.details.RemoveAll()
	d := s.byID[s.selected]
	if d == nil {
		s.details.Add(widget.NewLabel(i18n.T("ui.select")))
		return
	}
	title := widget.NewLabel(d.Name)
	title.TextStyle = fyne.TextStyle{Bold: true}
	title.Wrapping = fyne.TextWrapWord

	sub := widget.NewLabel(d.Subtitle)
	sub.TextStyle = fyne.TextStyle{Italic: true}
	sub.Wrapping = fyne.TextWrapWord

	header := container.NewVBox(title, sub)
	if d.Kind == probe.KindRootHub || d.Kind == probe.KindHub || d.Kind == probe.KindUSBDevice {
		header.Add(styledRichText(d.ActiveProtocol+" · "+d.Location, fyne.TextStyle{Bold: true}, speedThemeColor(d)))
		if d.MaxPortSpeedMbps > d.SpeedMbps && d.MaxPortSpeedMbps > 0 {
			header.Add(styledRichText(i18n.T("ui.upstream_note", probe.FormatMbps(d.MaxPortSpeedMbps), d.SpeedLabel),
				fyne.TextStyle{}, theme.ColorNameWarning))
		}
	}

	fields := probe.Details(d)
	grid := container.NewVBox()
	for _, f := range fields {
		label := widget.NewLabel(f.Label)
		label.TextStyle = fyne.TextStyle{Bold: true}
		value := widget.NewLabel(f.Value)
		value.Wrapping = fyne.TextWrapWord
		grid.Add(container.NewGridWithColumns(2, label, value))
		grid.Add(widget.NewSeparator())
	}

	copyBtn := widget.NewButtonWithIcon(i18n.T("ui.copy"), theme.ContentCopyIcon(), func() {
		var b strings.Builder
		b.WriteString(d.Name + "\n")
		for _, f := range fields {
			fmt.Fprintf(&b, "%s: %s\n", f.Label, f.Value)
		}
		s.window.Clipboard().SetContent(b.String())
	})

	s.details.Add(container.NewPadded(container.NewVBox(
		header,
		widget.NewSeparator(),
		grid,
		container.NewHBox(copyBtn),
	)))
}

func styledRichText(text string, style fyne.TextStyle, col fyne.ThemeColorName) *widget.RichText {
	return widget.NewRichText(&widget.TextSegment{
		Text:  text,
		Style: widget.RichTextStyle{TextStyle: style, ColorName: col},
	})
}

func speedThemeColor(d *probe.Device) fyne.ThemeColorName {
	switch {
	case d.SpeedMbps >= 10000:
		return theme.ColorNamePrimary
	case d.SpeedMbps >= 5000:
		return theme.ColorNameSuccess
	case d.SpeedMbps >= 480:
		return theme.ColorNameWarning
	default:
		return theme.ColorNameForeground
	}
}

func (s *state) updateStatus() {
	if s.snap == nil {
		return
	}
	c := s.snap.Counts
	s.status.SetText(fmt.Sprintf(
		"USB: %d · %s: %d · %s: %d · PCIe: %d · %s %s",
		c.USBDevices, i18n.T("ui.hubs"), c.Hubs,
		i18n.T("ui.disks"), c.Disks, c.PCIeDevices,
		i18n.T("ui.updated"), s.snap.Timestamp.Format("15:04:05")))
}

func (s *state) exportJSON() {
	if s.snap == nil {
		return
	}
	d := dialog.NewFileSave(func(writer fyne.URIWriteCloser, err error) {
		if err != nil || writer == nil {
			return
		}
		defer writer.Close()
		enc := json.NewEncoder(writer)
		enc.SetIndent("", "  ")
		if err := enc.Encode(s.snap); err != nil {
			dialog.ShowError(err, s.window)
		}
	}, s.window)
	d.SetFileName("devtree-snapshot.json")
	d.SetFilter(storage.NewExtensionFileFilter([]string{".json"}))
	d.Show()
}
