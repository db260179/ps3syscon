package main

import (
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/db260179/ps3syscon/go-gui/syscon"
)

const (
	tabExternal = "External (CXR)"
	tabInternal = "Internal (CXRF / SW)"
)

// App holds the GUI state. All UI code runs on Fyne's single UI thread;
// serial I/O happens in goroutines and hops back with fyne.Do.
type App struct {
	win fyne.Window

	sc       *syscon.Syscon
	busy     bool
	scanning bool
	stopScan bool
	authed   bool
	scanMsg  string

	history []string
	histPos int

	// portLabels maps the combo label to the device path.
	portLabels map[string]string

	settings Settings

	portSelect *widget.Select
	modeSelect *widget.Select
	connectBtn *widget.Button
	authBtn    *widget.Button
	scanBtn    *widget.Button
	entry      *historyEntry
	sendBtn    *widget.Button
	log        *widget.RichText
	logScroll  *container.Scroll
	filter     *widget.Entry
	tabs       *container.AppTabs
	extScroll  *container.Scroll
	intScroll  *container.Scroll
	stateLabel *widget.Label
	hintLabel  *widget.Label
	topSplit   *container.Split
	mainSplit  *container.Split
	hSplit     *container.Split
	themeBtn    *widget.Button
	themePref   string // "dark" or "light" — tracks the active theme
}

func newApp(win fyne.Window) *App {
	a := &App{
		win:        win,
		portLabels: map[string]string{},
		settings:   loadSettings(),
	}
	if a.settings.Theme == "" {
		a.settings.Theme = "dark"
	}
	a.themePref = a.settings.Theme
	a.buildUI()
	return a
}

func (a *App) buildUI() {
	// --- top bar ---
	a.portSelect = widget.NewSelect(nil, nil)
	a.modeSelect = widget.NewSelect([]string{"CXR", "SW", "CXRF"}, nil)
	if m := a.settings.Mode; m == "CXR" || m == "SW" || m == "CXRF" {
		a.modeSelect.Selected = m
	}
	a.connectBtn = widget.NewButton("Connect", a.toggle)
	a.authBtn = widget.NewButton("Auth", a.doAuth)
	a.scanBtn = widget.NewButton("Scan", a.scan)
	a.themeBtn = widget.NewButton(a.themeButtonText(), a.toggleTheme)
	// Two rows so nothing clips when the window is narrow.
	top := container.NewVBox(
		container.NewHBox(
			widget.NewLabel("Port"),
			container.NewBorder(nil, nil, nil, nil, a.portSelect),
			widget.NewButton("Refresh", a.refresh),
			layout.NewSpacer(),
			a.themeBtn,
		),
		container.NewHBox(
			widget.NewLabel("Mode"),
			a.modeSelect,
			a.connectBtn,
			a.authBtn,
			a.scanBtn,
		),
	)

	// --- console ---
	a.log = widget.NewRichTextWithText("")
	a.log.Wrapping = fyne.TextWrapOff
	a.logScroll = container.NewScroll(a.log)
	a.logScroll.SetMinSize(fyne.NewSize(320, 200))

	a.entry = &historyEntry{Entry: widget.NewEntry(), app: a}
	a.entry.Entry.PlaceHolder = "Type a command…"
	a.entry.Entry.OnSubmitted = func(string) { a.doSend() }
	a.sendBtn = widget.NewButton("Send", a.doSend)
	// Entry is the expanding center; the buttons stay fixed on the right.
	inputRow := container.NewBorder(nil, nil, nil,
		container.NewHBox(a.sendBtn, widget.NewButton("Clear", a.clearLog), widget.NewButton("Save", a.saveLog)),
		a.entry,
	)
	console := container.NewBorder(nil, inputRow, nil, nil, a.logScroll)

	// --- command panel ---
	a.filter = widget.NewEntry()
	a.filter.PlaceHolder = "Filter commands…"
	a.filter.OnChanged = a.filterCommands
	if f := a.settings.Filter; f != "" {
		a.filter.Text = f
	}
	help := widget.NewLabel(
		"Commands from db260179/ps3syscon (PS3-Uart-Guide-V2). " +
			"Red buttons are risky — they ask before sending. " +
			"Buttons ending in … fill the input box so you can add arguments.",
	)
	help.Wrapping = fyne.TextWrapWord

	a.extScroll = a.buildTab(externalGroups)
	a.intScroll = a.buildTab(internalGroups)
	a.tabs = container.NewAppTabs(
		container.NewTabItem(tabExternal, a.extScroll),
		container.NewTabItem(tabInternal, a.intScroll),
	)

	panel := container.NewVBox(
		widget.NewLabelWithStyle("Commands", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		a.filter,
		help,
		a.tabs,
	)

	// Every border is a draggable divider (Fyne split containers) while the
	// window itself stays freely resizable: split ratios are proportional, so
	// all panes scale together when the window is resized.
	//   top bar  <->  main area   : vertical split
	//   console  <->  command panel: horizontal split
	//   main area <->  status bar  : vertical split
	split := container.NewHSplit(console, panel)
	split.SetOffset(0.55)
	a.hSplit = split

	a.stateLabel = widget.NewLabel("○ Disconnected")
	a.hintLabel = widget.NewLabel("")
	status := container.NewHBox(a.stateLabel, layout.NewSpacer(), a.hintLabel)

	mainSplit := container.NewVSplit(split, status)
	mainSplit.SetOffset(0.95)
	a.mainSplit = mainSplit
	full := container.NewVSplit(top, mainSplit)
	full.SetOffset(0.13)
	a.topSplit = full

	// Restore the divider positions saved on the last run. A stored value of
	// 0 means "never saved" (e.g. an old gui.json), so the defaults stand.
	if a.settings.HSplit > 0 {
		split.SetOffset(a.settings.HSplit)
	}
	if a.settings.MainSplit > 0 {
		mainSplit.SetOffset(a.settings.MainSplit)
	}
	if a.settings.TopSplit > 0 {
		full.SetOffset(a.settings.TopSplit)
	}

	a.win.Canvas().SetContent(full)
}

// newCommandPanel builds the scrollable command panel: a single commandGrid
// layout (the scroll's *direct* content) holding every group's label + wrapped
// buttons. As direct content it is always sized to the real panel width, so the
// buttons reflow to fill it with no black gaps.
func (a *App) newCommandPanel(groups []commandGroup) *container.Scroll {
	layout := &commandGrid{groups: groups}
	content := container.New(layout)
	for _, g := range groups {
		content.Add(widget.NewLabelWithStyle(g.Name, fyne.TextAlignLeading, fyne.TextStyle{Bold: true}))
		for _, cmd := range g.Commands {
			content.Add(a.commandButton(cmd))
		}
	}
	scroll := container.NewScroll(content)
	scroll.SetMinSize(fyne.NewSize(260, 150))
	layout.scroll = scroll
	return scroll
}

func (a *App) buildTab(groups []commandGroup) *container.Scroll {
	return a.newCommandPanel(groups)
}

func (a *App) commandButton(cmd Command) *widget.Button {
	btn := widget.NewButton(cmd.Label(), func() { a.click(cmd) })
	if isRisky(cmd.Text) {
		btn.Importance = widget.DangerImportance
	}
	return btn
}

// commandGrid lays out the whole command panel (group labels + wrapped
// buttons) as a single layout that is the scroll's *direct* content. That is
// the key: as direct content the scroll sizes it to the real panel width, so
// it always lays out at the true width — buttons reflow to fill it with no
// right-hand gaps and no black space. (A VBox of per-group grids instead
// allocates each group from its MinSize, which is one layout behind, so every
// group over-allocated and left a big black gap below its buttons.)
//
// It tracks the total laid-out height so MinSize reports a compact value that
// matches the rendered content; before the first Layout pass it estimates at
// the panel's minimum width so the first render never clips.
type commandGrid struct {
	groups []commandGroup
	height float32
	// scroll is the enclosing scroll (set by buildTab). After a reflow changes
	// the laid-out height we ask it to re-measure so the scrollable range
	// matches; guarded by the height change so it can't loop.
	scroll *container.Scroll
}

func (g *commandGrid) MinSize(objects []fyne.CanvasObject) fyne.Size {
	maxW := float32(0)
	for _, o := range objects {
		if !o.Visible() {
			continue
		}
		if s := o.MinSize(); s.Width > maxW {
			maxW = s.Width
		}
	}
	h := g.height
	if h == 0 {
		h = g.estimateHeight(objects, 260)
	}
	return fyne.NewSize(maxW, h)
}

// Layout lays out each group: a full-width label, then its buttons wrapped in
// as many columns as fit the width (stretched to fill, no right-hand gaps).
func (g *commandGrid) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	padding := theme.Padding()
	y := float32(0)
	idx := 0
	for _, group := range g.groups {
		// Group label (full width).
		if idx < len(objects) {
			if lbl := objects[idx]; lbl.Visible() {
				lh := lbl.MinSize().Height
				lbl.Move(fyne.NewPos(0, y))
				lbl.Resize(fyne.NewSize(size.Width, lh))
				y += lh + padding
			}
			idx++
		}
		// Group buttons (wrapped grid).
		var buttons []fyne.CanvasObject
		for i := 0; i < len(group.Commands) && idx < len(objects); i++ {
			if objects[idx].Visible() {
				buttons = append(buttons, objects[idx])
			}
			idx++
		}
		y = layoutButtonGrid(buttons, size.Width, y, padding)
	}
	changed := y != g.height
	g.height = y
	if changed && g.scroll != nil {
		s := g.scroll
		fyne.Do(func() { s.Refresh() })
	}
}

// layoutButtonGrid places buttons in columns that fill width, starting at y,
// and returns the y just below the grid.
func layoutButtonGrid(buttons []fyne.CanvasObject, width, y, padding float32) float32 {
	n := len(buttons)
	if n == 0 {
		return y
	}
	maxW, rowH := float32(0), float32(0)
	for _, o := range buttons {
		if s := o.MinSize(); s.Width > maxW {
			maxW = s.Width
		}
		if s := o.MinSize(); s.Height > rowH {
			rowH = s.Height
		}
	}
	cols := int(width / maxW)
	if cols < 1 {
		cols = 1
	}
	if cols > n {
		cols = n
	}
	colW := width / float32(cols)
	rows := (n + cols - 1) / cols
	for i, o := range buttons {
		col, row := i%cols, i/cols
		o.Move(fyne.NewPos(float32(col)*colW, y+float32(row)*(rowH+padding)))
		o.Resize(fyne.NewSize(colW, rowH))
	}
	return y + float32(rows)*(rowH+padding)
}

// estimateHeight estimates the total laid-out height if the panel were
// refWidth wide, using the same column logic as Layout.
func (g *commandGrid) estimateHeight(objects []fyne.CanvasObject, refWidth float32) float32 {
	padding := theme.Padding()
	y := float32(0)
	idx := 0
	for _, group := range g.groups {
		if idx < len(objects) {
			if lbl := objects[idx]; lbl.Visible() {
				y += lbl.MinSize().Height + padding
			}
			idx++
		}
		var buttons []fyne.CanvasObject
		for i := 0; i < len(group.Commands) && idx < len(objects); i++ {
			if objects[idx].Visible() {
				buttons = append(buttons, objects[idx])
			}
			idx++
		}
		y = estimateButtonGridHeight(buttons, refWidth, y, padding)
	}
	return y
}

func estimateButtonGridHeight(buttons []fyne.CanvasObject, refWidth, y, padding float32) float32 {
	n := len(buttons)
	if n == 0 {
		return y
	}
	maxW, rowH := float32(0), float32(0)
	for _, o := range buttons {
		if s := o.MinSize(); s.Width > maxW {
			maxW = s.Width
		}
		if s := o.MinSize(); s.Height > rowH {
			rowH = s.Height
		}
	}
	cols := int(refWidth / maxW)
	if cols < 1 {
		cols = 1
	}
	if cols > n {
		cols = n
	}
	rows := (n + cols - 1) / cols
	return y + float32(rows)*(rowH+padding)
}

// filterCommands rebuilds both tab panels, keeping only commands whose
// text or hint contains the filter (case-insensitive).
func (a *App) filterCommands(string) {
	needle := strings.ToLower(strings.TrimSpace(a.filter.Text))
	a.rebuildTab(a.extScroll, externalGroups, needle)
	a.rebuildTab(a.intScroll, internalGroups, needle)
}

func (a *App) rebuildTab(scroll *container.Scroll, groups []commandGroup, needle string) {
	// Keep only groups with at least one matching command.
	var filtered []commandGroup
	for _, g := range groups {
		var kept []Command
		for _, cmd := range g.Commands {
			hay := strings.ToLower(cmd.Text + " " + cmd.Hint)
			if needle == "" || strings.Contains(hay, needle) {
				kept = append(kept, cmd)
			}
		}
		if len(kept) == 0 {
			continue
		}
		filtered = append(filtered, commandGroup{Name: g.Name, Commands: kept})
	}
	layout := &commandGrid{groups: filtered}
	content := container.New(layout)
	for _, g := range filtered {
		content.Add(widget.NewLabelWithStyle(g.Name, fyne.TextAlignLeading, fyne.TextStyle{Bold: true}))
		for _, cmd := range g.Commands {
			content.Add(a.commandButton(cmd))
		}
	}
	scroll.Content = content
	layout.scroll = scroll
	scroll.Refresh()
}

// --- console log ---

func (a *App) write(text, tag string) {
	style := widget.RichTextStyle{}
	switch tag {
	case "cmd":
		style.ColorName = theme.ColorNamePrimary
	case "err":
		style.ColorName = theme.ColorNameError
	case "ok":
		style.ColorName = theme.ColorNameSuccess
	case "sys":
		style.ColorName = theme.ColorNamePlaceHolder
	}
	for i, line := range strings.Split(text, "\n") {
		st := style
		if i > 0 {
			st = widget.RichTextStyle{} // continuation lines stay plain
		}
		a.log.Segments = append(a.log.Segments, &widget.TextSegment{Style: st, Text: line})
	}
	if len(a.log.Segments) > 500 {
		a.log.Segments = a.log.Segments[len(a.log.Segments)-500:]
	}
	a.log.Refresh()
	a.logScroll.ScrollToBottom()
}

// tagFor colour-codes a reply line like the Python version does.
func tagFor(line string) string {
	low := strings.ToLower(line)
	if strings.HasPrefix(low, "error:") || strings.HasPrefix(low, "(no reply") ||
		strings.HasPrefix(low, "(bad frame") || strings.HasPrefix(low, "auth failed") ||
		strings.HasPrefix(low, "ng ") {
		return "err"
	}
	if strings.HasPrefix(low, "ok ") || strings.HasPrefix(low, "auth successful") ||
		strings.Contains(low, "sc_success") {
		return "ok"
	}
	return ""
}

func (a *App) logText() string {
	var sb strings.Builder
	for _, seg := range a.log.Segments {
		if t, ok := seg.(*widget.TextSegment); ok {
			sb.WriteString(t.Text)
		}
	}
	return sb.String()
}

func (a *App) clearLog() {
	a.log.Segments = nil
	a.log.Refresh()
}

func (a *App) saveLog() {
	text := a.logText()
	if strings.TrimSpace(text) == "" {
		a.write("Nothing to save.", "sys")
		return
	}
	dialog.ShowFileSave(func(uri fyne.URIWriteCloser, err error) {
		if err != nil {
			a.write("Could not save: "+err.Error(), "err")
			return
		}
		if uri == nil {
			return
		}
		if _, werr := io.WriteString(uri, text); werr != nil {
			a.write("Could not save: "+werr.Error(), "err")
			return
		}
		uri.Close()
		a.write("Log saved to "+uri.URI().Path(), "ok")
	}, a.win)
}

// --- state ---

func (a *App) updateState() {
	if a.scanning {
		a.stateLabel.SetText(a.scanMsg)
	} else if a.sc != nil {
		text := "● Connected — " + a.sc.Mode
		if a.authed {
			text += " — Auth OK"
		}
		a.stateLabel.SetText(text)
	} else {
		a.stateLabel.SetText("○ Disconnected")
	}
	ready := a.sc != nil && !a.busy && !a.scanning
	if ready {
		a.sendBtn.Enable()
		a.authBtn.Enable()
	} else {
		a.sendBtn.Disable()
		a.authBtn.Disable()
	}
	if a.scanning {
		a.scanBtn.SetText("Stop scan")
		a.scanBtn.Enable()
	} else {
		a.scanBtn.SetText("Scan")
		if ready {
			a.scanBtn.Enable()
		} else {
			a.scanBtn.Disable()
		}
	}
	if a.busy {
		a.connectBtn.Disable()
	} else {
		a.connectBtn.Enable()
	}
	if a.sc != nil {
		a.connectBtn.SetText("Disconnect")
		a.portSelect.Disable()
		a.modeSelect.Disable()
	} else {
		a.connectBtn.SetText("Connect")
		a.portSelect.Enable()
		a.modeSelect.Enable()
	}
}

// run executes fn in a goroutine and writes its result to the console
// on the UI thread. Panics become "Error: ..." lines, like the Python
// version's except handler.
func (a *App) run(fn func() string, done func(string)) {
	a.busy = true
	a.updateState()
	go func() {
		reply := ""
		func() {
			defer func() {
				if r := recover(); r != nil {
					reply = fmt.Sprintf("Error: %v", r)
				}
			}()
			reply = fn()
		}()
		fyne.Do(func() {
			a.write(reply, tagFor(reply))
			a.busy = false
			a.updateState()
			if done != nil {
				done(reply)
			}
		})
	}()
}

// --- actions ---

func (a *App) refresh() {
	a.portLabels = map[string]string{}
	infos, err := syscon.ListPorts()
	if err != nil {
		a.write("Could not list ports: "+err.Error(), "err")
	}
	for _, p := range infos {
		a.portLabels[p.Label()] = p.Name
	}
	// keep a manually configured port selectable even if it is not
	// currently visible to the kernel
	if saved := a.settings.Port; saved != "" {
		found := false
		for _, name := range a.portLabels {
			if name == saved {
				found = true
				break
			}
		}
		if !found {
			a.portLabels[saved] = saved
		}
	}
	labels := make([]string, 0, len(a.portLabels))
	for l := range a.portLabels {
		labels = append(labels, l)
	}
	sort.Strings(labels)
	a.portSelect.Options = labels
	a.portSelect.Refresh()

	current := a.portSelect.Selected
	if a.portLabels[current] == "" {
		if saved := a.settings.Port; saved != "" {
			a.portSelect.Selected = saved
		} else if len(labels) > 0 {
			a.portSelect.Selected = labels[len(labels)-1]
		}
	}
}

func (a *App) toggle() {
	if a.busy || a.scanning {
		return
	}
	if a.sc != nil {
		a.sc.Close()
		a.sc = nil
		a.authed = false
		a.write("Disconnected.", "sys")
		a.updateState()
		return
	}
	port := strings.TrimSpace(a.portLabels[a.portSelect.Selected])
	if port == "" {
		port = strings.TrimSpace(a.portSelect.Selected)
	}
	if port == "" {
		dialog.ShowError(errors.New("Pick a serial port first."), a.win)
		return
	}
	sc, err := syscon.New(port, a.modeSelect.Selected)
	if err != nil {
		dialog.ShowError(fmt.Errorf("connection failed: %w", err), a.win)
		return
	}
	a.sc = sc
	a.write(fmt.Sprintf("Connected to %s (%s, %d baud).", port, sc.Mode, syscon.Baud[sc.Mode]), "sys")
	a.updateState()
}

func (a *App) click(cmd Command) {
	a.hintLabel.SetText(cmd.Hint)
	a.entry.Entry.SetText(cmd.Text)
	a.entry.Focus()
	if !cmd.NeedsArgs() {
		a.doSend()
	}
}

func (a *App) doSend() {
	cmd := strings.TrimSpace(a.entry.Entry.Text)
	if cmd == "" || a.busy || a.scanning {
		return
	}
	if a.sc == nil {
		a.write(fmt.Sprintf("Not connected — '%s' was not sent.", cmd), "sys")
		return
	}
	if isRisky(cmd) {
		dialog.ShowConfirm("Confirm command",
			"This command can change or erase syscon data, or affect power or cooling.\n\nSend:\n"+cmd,
			func(ok bool) {
				if ok {
					a.sendNow(cmd)
				}
			}, a.win)
		return
	}
	a.sendNow(cmd)
}

func (a *App) sendNow(cmd string) {
	a.history = append(a.history, cmd)
	a.histPos = len(a.history)
	a.entry.Entry.SetText("")
	a.write("> "+cmd, "cmd")
	a.run(func() string {
		reply, err := a.sc.Send(cmd, syscon.DefaultTimeout)
		if err != nil {
			return "Error: " + err.Error()
		}
		return reply
	}, nil)
}

func (a *App) doAuth() {
	if a.sc == nil || a.busy || a.scanning {
		return
	}
	a.write("> auth", "cmd")
	a.run(func() string { return a.sc.Auth() }, func(reply string) {
		a.authed = reply == "Auth successful"
		a.updateState()
	})
}

// scan sends the scan list for the current mode, one command at a time,
// collecting the report. A first command that gets no reply or an error
// aborts the scan.
func (a *App) scan() {
	if a.scanning {
		a.stopScan = true
		return
	}
	if a.busy || a.sc == nil {
		return
	}
	commands := scanExternal
	if a.sc.Mode == "SW" {
		commands = scanInternal
	}
	dialog.ShowConfirm("Start scan",
		fmt.Sprintf("Send %d commands in sequence and save the report?", len(commands)),
		func(ok bool) {
			if ok {
				a.startScan(commands)
			}
		}, a.win)
}

func (a *App) startScan(commands []string) {
	a.scanning = true
	a.stopScan = false
	a.updateState()

	report := []string{
		"PS3 syscon scan",
		"Port: " + a.portLabels[a.portSelect.Selected],
		"Mode: " + a.sc.Mode,
		"",
	}
	queue := append([]string{}, commands...)
	total := len(commands)
	sent := 0

	var step func()
	step = func() {
		if a.stopScan || len(queue) == 0 {
			a.finishScan(report, len(queue))
			return
		}
		cmd := queue[0]
		queue = queue[1:]
		sent++
		a.scanMsg = fmt.Sprintf("Scanning %d/%d — %s", sent, total, cmd)
		a.updateState()
		a.write("> "+cmd, "cmd")
		a.run(func() string {
			reply, err := a.sc.Send(cmd, syscon.DefaultTimeout)
			if err != nil {
				return "Error: " + err.Error()
			}
			return reply
		}, func(reply string) {
			report = append(report, "> "+cmd+"\n"+reply)
			if sent == 1 && (strings.HasPrefix(reply, "(no reply") || strings.HasPrefix(reply, "Error:")) {
				a.stopScan = true
			}
			step()
		})
	}
	step()
}

func (a *App) finishScan(report []string, remaining int) {
	a.scanning = false
	a.scanMsg = ""
	a.updateState()
	if remaining > 0 {
		report = append(report, fmt.Sprintf("(scan stopped early, %d commands not sent)", remaining))
	}
	text := strings.Join(report, "\n") + "\n"
	dialog.ShowFileSave(func(uri fyne.URIWriteCloser, err error) {
		if err != nil {
			a.write("Could not save: "+err.Error(), "err")
			return
		}
		if uri == nil {
			a.write("Scan not saved — the results are in the console; use Save.", "sys")
			return
		}
		if _, werr := io.WriteString(uri, text); werr != nil {
			a.write("Could not save: "+werr.Error(), "err")
			return
		}
		uri.Close()
		a.write("Scan saved to "+uri.URI().Path(), "ok")
	}, a.win)
}

// --- history (Up/Down arrows in the input box) ---

// historyEntry is a text entry with command history: Up/Down walk the
// history instead of moving a cursor.
type historyEntry struct {
	*widget.Entry
	app *App
}

func (h *historyEntry) Focus() {
	if c := fyne.CurrentApp().Driver().CanvasForObject(h); c != nil {
		c.Focus(h)
	}
}

func (h *historyEntry) FocusGained() { h.Entry.FocusGained() }
func (h *historyEntry) FocusLost()  { h.Entry.FocusLost() }

func (h *historyEntry) TypedKey(e *fyne.KeyEvent) {
	switch e.Name {
	case fyne.KeyUp:
		h.app.recall(-1)
	case fyne.KeyDown:
		h.app.recall(1)
	default:
		h.Entry.TypedKey(e)
	}
}

func (a *App) recall(step int) {
	if len(a.history) == 0 {
		return
	}
	a.histPos += step
	if a.histPos < 0 {
		a.histPos = 0
	}
	if a.histPos > len(a.history) {
		a.histPos = len(a.history)
	}
	if a.histPos < len(a.history) {
		a.entry.Entry.SetText(a.history[a.histPos])
	}
}

// --- theme ---

// themeButtonText returns the label for the theme toggle button, showing
// the theme that will be applied on the next click.
func (a *App) themeButtonText() string {
	if a.themePref == "light" {
		return "🌙 Light"
	}
	return "☀ Dark"
}

// toggleTheme switches between dark and light themes. SetTheme triggers
// Fyne's settings-change listener, which re-renders the entire UI live.
func (a *App) toggleTheme() {
	if a.themePref == "light" {
		fyne.CurrentApp().Settings().SetTheme(theme.DarkTheme())
		a.themePref = "dark"
	} else {
		fyne.CurrentApp().Settings().SetTheme(theme.LightTheme())
		a.themePref = "light"
	}
	a.settings.Theme = a.themePref
	a.themeBtn.SetText(a.themeButtonText())
	a.settings.save()
}

// --- settings ---

func (a *App) saveSettings() {
	a.settings.Port = a.portLabels[a.portSelect.Selected]
	if a.settings.Port == "" {
		a.settings.Port = a.portSelect.Selected
	}
	a.settings.Mode = a.modeSelect.Selected
	a.settings.Filter = a.filter.Text
	// Remember where the user dragged the dividers so they stick between runs.
	if a.topSplit != nil {
		a.settings.TopSplit = a.topSplit.Offset
	}
	if a.mainSplit != nil {
		a.settings.MainSplit = a.mainSplit.Offset
	}
	if a.hSplit != nil {
		a.settings.HSplit = a.hSplit.Offset
	}
	if a.win != nil {
		s := a.win.Canvas().Size()
		a.settings.Geometry = fmt.Sprintf("%dx%d", int(s.Width), int(s.Height))
	}
	a.settings.save()
}
