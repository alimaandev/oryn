package panel

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"focusflow/internal/launcher"
	"focusflow/internal/platform"
	"focusflow/internal/ui"
)

const (
	popupPad    = float32(8)
	popupRadius = float32(14)
)

type popupAnchorKind int

const (
	anchorCenter popupAnchorKind = iota
	anchorWidget
	anchorCursor
)

type anchorSpec struct {
	kind  popupAnchorKind
	obj   fyne.CanvasObject
	align string // "left", "center" or "right" for widget anchors
	x, y  int    // cursor position in physical pixels
}

type popupSpec struct {
	key     string
	anchor  anchorSpec
	build   func(ps *popupState) fyne.CanvasObject
	onClose func()
}

// popupState tracks the single open popup surface.
type popupState struct {
	p      *Panel
	spec   popupSpec
	seq    int
	pal    ui.Palette
	bg     *canvas.Rectangle
	host   *fyne.Container
	inner  fyne.CanvasObject
	width  float32
	height float32
	focus  fyne.Focusable

	closed     bool
	prevFG     uintptr
	stopPoll   chan struct{}
	placeTimer *time.Timer
	timers     []*time.Timer
	onCloseFns []func()
}

// size records the desired content size (window DIPs, excluding the frame pad).
func (ps *popupState) size(w, h float32) {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	ps.width, ps.height = w, h
}

// after runs fn on the UI thread after d unless the popup was closed first.
func (ps *popupState) after(d time.Duration, fn func()) {
	var t *time.Timer
	t = time.AfterFunc(d, func() {
		fyne.Do(func() {
			if ps.closed || ps.p.popup != ps {
				return
			}
			fn()
		})
	})
	ps.timers = append(ps.timers, t)
}

// onClose registers a cleanup callback invoked when the popup closes.
func (ps *popupState) onClose(fn func()) { ps.onCloseFns = append(ps.onCloseFns, fn) }

// dismiss closes this popup and restores focus to the previous window.
func (ps *popupState) dismiss() {
	if ps.p.popup == ps {
		ps.p.closePopup(true)
	}
}

// fitHeight re-measures the content and grows/shrinks the popup if needed.
func (ps *popupState) fitHeight() {
	if ps.closed || ps.inner == nil {
		return
	}
	h := ps.inner.MinSize().Height
	if math.Abs(float64(h-ps.height)) < 0.5 {
		return
	}
	ps.height = h
	ps.place(false)
}

// replace swaps the popup content in place (used for confirmation views).
func (ps *popupState) replace(build func(ps *popupState) fyne.CanvasObject) {
	if ps.closed {
		return
	}
	ps.width, ps.height = 0, 0
	ps.focus = nil
	obj := build(ps)
	if obj == nil {
		return
	}
	ps.inner = obj
	ps.host = container.New(popupFrameLayout{pad: popupPad}, obj)
	if ps.width <= 0 {
		ps.width = obj.MinSize().Width
	}
	if ps.height <= 0 {
		ps.height = obj.MinSize().Height
	}
	ps.p.popupWin.SetContent(container.NewStack(ps.bg, ps.host))
	ps.place(true)
}

// place resizes, positions and shows the popup window.
func (ps *popupState) place(activate bool) {
	p := ps.p
	if ps.closed || p.popup != ps || p.popupHWND == 0 || p.popupWin == nil {
		return
	}
	wDip := ps.width + 2*popupPad
	hDip := ps.height + 2*popupPad
	if wDip < 1 {
		wDip = 1
	}
	if hDip < 1 {
		hDip = 1
	}
	p.popupWin.Resize(fyne.NewSize(wDip, hDip))
	scale := p.scale
	if scale <= 0 {
		scale = 1
	}
	wPx := int(math.Round(float64(wDip * scale)))
	hPx := int(math.Round(float64(hDip * scale)))
	rect := p.popupRect(ps.spec.anchor, wPx, hPx)
	radiusPx := int(math.Round(float64(popupRadius * scale)))
	platform.PlaceWindow(p.popupHWND, platform.WindowOptions{
		Rect: rect, Topmost: true, RadiusPx: radiusPx, Show: true,
		Activate: activate, RoundCorners: true, Shadow: true,
	})
	if activate {
		platform.FocusWindow(p.popupHWND)
		if ps.focus != nil && p.popupWin.Canvas() != nil {
			p.popupWin.Canvas().Focus(ps.focus)
		}
	}
	if ps.placeTimer != nil {
		ps.placeTimer.Stop()
	}
	ps.placeTimer = time.AfterFunc(70*time.Millisecond, func() {
		fyne.Do(func() {
			if ps.closed || p.popup != ps || p.popupHWND == 0 {
				return
			}
			platform.PlaceWindow(p.popupHWND, platform.WindowOptions{
				Rect: rect, Topmost: true, RadiusPx: radiusPx, Show: true,
				Activate: false, RoundCorners: true, Shadow: true,
			})
		})
	})
}

// startPoll watches the foreground window and closes the popup when focus moves
// to another application.
func (ps *popupState) startPoll() {
	p := ps.p
	popupHWND := p.popupHWND
	panelHWND := p.hwnd
	prevFG := ps.prevFG
	stop := make(chan struct{})
	ps.stopPoll = stop
	go func() {
		t := time.NewTicker(40 * time.Millisecond)
		defer t.Stop()
		start := time.Now()
		becameFG := false
		misses := 0
		for {
			select {
			case <-stop:
				return
			case <-t.C:
			}
			fg := platform.ForegroundWindow()
			if fg == 0 {
				continue
			}
			if fg == popupHWND {
				becameFG = true
				misses = 0
				continue
			}
			if fg == panelHWND {
				misses = 0
				continue
			}
			if !becameFG {
				if time.Since(start) < 500*time.Millisecond {
					continue
				}
				if fg == prevFG {
					continue
				}
			}
			misses++
			if misses >= 2 {
				fyne.Do(func() {
					if p.popup == ps && !ps.closed {
						p.closePopup(false)
					}
				})
				return
			}
		}
	}()
}

type popupFrameLayout struct{ pad float32 }

func (l popupFrameLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	if len(objs) == 0 {
		return
	}
	w := size.Width - 2*l.pad
	h := size.Height - 2*l.pad
	if w < 0 {
		w = 0
	}
	if h < 0 {
		h = 0
	}
	objs[0].Move(fyne.NewPos(l.pad, l.pad))
	objs[0].Resize(fyne.NewSize(w, h))
}

func (l popupFrameLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	if len(objs) == 0 {
		return fyne.Size{}
	}
	m := objs[0].MinSize()
	return fyne.NewSize(m.Width+2*l.pad, m.Height+2*l.pad)
}

// popupRect computes the physical screen rectangle for an anchored popup.
func (p *Panel) popupRect(a anchorSpec, wPx, hPx int) platform.Rect {
	mon := p.geom.monitor
	scale := p.scale
	if scale <= 0 {
		scale = 1
	}
	margin := int(math.Round(float64(8 * scale)))
	minX := mon.X + margin
	maxX := mon.X + mon.Width - margin - wPx
	if maxX < minX {
		maxX = minX
	}
	clampX := func(x int) int {
		if x < minX {
			return minX
		}
		if x > maxX {
			return maxX
		}
		return x
	}
	loY := mon.Y + margin
	hiY := mon.Y + mon.Height - margin - hPx
	if hiY < loY {
		hiY = loY
	}
	clampY := func(y int) int {
		if y < loY {
			return loY
		}
		if y > hiY {
			return hiY
		}
		return y
	}
	switch a.kind {
	case anchorWidget:
		x, y := 0, 0
		if a.obj != nil {
			drv := fyne.CurrentApp().Driver()
			abs := drv.AbsolutePositionForObject(a.obj)
			sz := a.obj.Size()
			wx := p.geom.rect.X + int(math.Round(float64(abs.X*scale)))
			ww := int(math.Round(float64(sz.Width * scale)))
			below := p.geom.rect.Y+p.geom.rect.H/2 < mon.Y+mon.Height/2
			gap := int(math.Round(float64(8 * scale)))
			if below {
				y = p.geom.rect.Y + p.geom.rect.H + gap
			} else {
				y = p.geom.rect.Y - gap - hPx
			}
			switch a.align {
			case "left":
				x = wx
			case "right":
				x = wx + ww - wPx
			default:
				x = wx + ww/2 - wPx/2
			}
		}
		return platform.Rect{X: clampX(x), Y: clampY(y), W: wPx, H: hPx}
	case anchorCursor:
		x, y := a.x, a.y
		if x+wPx > mon.X+mon.Width-margin {
			x = x - wPx
		}
		if y+hPx > mon.Y+mon.Height-margin {
			y = y - hPx
		}
		return platform.Rect{X: clampX(x), Y: clampY(y), W: wPx, H: hPx}
	default:
		x := mon.X + (mon.Width-wPx)/2
		y := mon.Y + (mon.Height-hPx)/2 - int(math.Round(float64(36*scale)))
		return platform.Rect{X: clampX(x), Y: clampY(y), W: wPx, H: hPx}
	}
}

// ensurePopupWindow lazily creates the reusable borderless popup window.
func (p *Panel) ensurePopupWindow() bool {
	if p.popupWin != nil && p.popupHWND != 0 {
		return true
	}
	w := p.app.NewWindow("FocusFlow")
	w.SetPadded(false)
	w.SetFixedSize(true)
	w.SetContent(container.NewWithoutLayout())
	w.Resize(fyne.NewSize(1, 1))
	w.SetCloseIntercept(func() { p.closePopup(true) })
	w.Show()
	hwnd, err := platform.ConfigurePopupWindow(w)
	if err != nil || hwnd == 0 {
		w.Close()
		return false
	}
	w.Canvas().SetOnTypedKey(func(ev *fyne.KeyEvent) {
		if ev != nil && ev.Name == fyne.KeyEscape {
			p.closePopup(true)
		}
	})
	platform.HideWindow(hwnd)
	p.popupWin = w
	p.popupHWND = hwnd
	return true
}

// togglePopup opens the popup described by spec, or closes it when the same
// popup is already open.
func (p *Panel) togglePopup(key string, spec popupSpec) {
	if p.popup != nil && p.popup.spec.key == key {
		p.closePopup(true)
		return
	}
	p.openPopup(spec)
}

// openPopup opens a popup (closing any existing one first).
func (p *Panel) openPopup(spec popupSpec) {
	if p.closed || !p.shown {
		return
	}
	p.closePopup(false)
	if !p.ensurePopupWindow() {
		return
	}
	p.popupSeq++
	ps := &popupState{
		p: p, spec: spec, seq: p.popupSeq, pal: p.pal,
		prevFG: platform.ForegroundWindow(),
	}
	ps.bg = canvas.NewRectangle(p.pal.Popup)
	ps.bg.CornerRadius = popupRadius
	ps.bg.StrokeColor = p.pal.Border
	ps.bg.StrokeWidth = 1
	p.popup = ps
	obj := spec.build(ps)
	if ps.closed || obj == nil {
		if p.popup == ps {
			p.popup = nil
		}
		return
	}
	ps.inner = obj
	ps.host = container.New(popupFrameLayout{pad: popupPad}, obj)
	if ps.width <= 0 {
		ps.width = obj.MinSize().Width
	}
	if ps.height <= 0 {
		ps.height = obj.MinSize().Height
	}
	p.popupWin.SetContent(container.NewStack(ps.bg, ps.host))
	ps.place(true)
	ps.startPoll()
}

// closePopup closes the active popup. When restoreFocus is true focus returns
// to the window that was active before the popup opened, provided the popup is
// still the foreground window.
func (p *Panel) closePopup(restoreFocus bool) {
	ps := p.popup
	if ps == nil {
		return
	}
	p.popup = nil
	ps.closed = true
	if ps.stopPoll != nil {
		close(ps.stopPoll)
		ps.stopPoll = nil
	}
	if ps.placeTimer != nil {
		ps.placeTimer.Stop()
		ps.placeTimer = nil
	}
	for _, t := range ps.timers {
		t.Stop()
	}
	ps.timers = nil
	cbs := ps.onCloseFns
	ps.onCloseFns = nil
	for _, fn := range cbs {
		fn()
	}
	stillFG := p.popupHWND != 0 && platform.IsForeground(p.popupHWND)
	if p.popupWin != nil {
		if c := p.popupWin.Canvas(); c != nil {
			c.Unfocus()
		}
	}
	if p.popupHWND != 0 {
		platform.HideWindow(p.popupHWND)
	}
	if restoreFocus && stillFG && ps.prevFG != 0 && ps.prevFG != p.popupHWND && ps.prevFG != p.hwnd {
		platform.FocusWindow(ps.prevFG)
	}
	if ps.spec.onClose != nil {
		ps.spec.onClose()
	}
}

// ---------------------------------------------------------------------------
// Context menus

type menuItem struct {
	label    string
	icon     string
	shortcut string
	danger   bool
	divider  bool
	disabled bool
	onTap    func()
}

func (p *Panel) showMenuAt(x, y int, items []menuItem) {
	p.openPopup(popupSpec{
		key:    "menu",
		anchor: anchorSpec{kind: anchorCursor, x: x, y: y},
		build: func(ps *popupState) fyne.CanvasObject {
			pal := ps.pal
			const w = float32(238)
			objs := make([]fyne.CanvasObject, 0, len(items))
			for _, it := range items {
				it := it
				if it.divider {
					line := ui.Divider(pal, false, 1)
					objs = append(objs, ui.Fill(ui.Inset(line, 5, 8, 5, 8), w, 17))
					continue
				}
				row := ui.MenuRow(pal, it.icon, it.label, it.shortcut, it.danger, nil)
				h := row.MinSize().Height
				if it.disabled {
					row.SetDisabled(true)
				} else if it.onTap != nil {
					row.SetOnTap(func() {
						p.closePopup(true)
						it.onTap()
					})
				} else {
					row.SetOnTap(func() { p.closePopup(true) })
				}
				objs = append(objs, ui.Fill(row, w, h))
			}
			col := ui.Col(1, objs...)
			ps.size(w, col.MinSize().Height+6)
			return ui.Inset(col, 3, 0, 3, 0)
		},
	})
}

func (p *Panel) showPanelMenu(x, y int) {
	p.showMenuAt(x, y, []menuItem{
		{label: "FocusFlow Settings…", icon: "sliders", onTap: func() { p.ctrl.OpenSettings("") }},
		{label: "Refresh Panel", icon: "refresh", onTap: func() { p.refreshBackdrop() }},
		{divider: true},
		{label: "Restart Panel", icon: "restart", onTap: func() { p.ctrl.Restart() }},
		{label: "Quit FocusFlow", icon: "power", danger: true, onTap: func() { p.ctrl.Quit() }},
	})
}

func (p *Panel) showAppMenu(app launcher.App, x, y int) {
	pinned := p.isPinned(app.ID)
	var items []menuItem
	items = append(items, menuItem{label: "Open " + fitText(fyne.CurrentApp().Driver(), p.pal, app.Name, 13, ui.WeightMedium, 150), icon: "external", onTap: func() { p.launchApp(app) }})
	if pinned {
		items = append(items, menuItem{label: "Unpin from Panel", icon: "pin-filled", onTap: func() { p.togglePin(app) }})
	} else {
		items = append(items, menuItem{label: "Pin to Panel", icon: "pin", onTap: func() { p.togglePin(app) }})
	}
	if app.Source == "custom" {
		items = append(items, menuItem{label: "Edit Shortcut…", icon: "edit", onTap: func() { p.ctrl.OpenSettings("shortcuts") }})
	}
	if dir := appLocation(app); dir != "" {
		items = append(items, menuItem{divider: true})
		items = append(items, menuItem{label: "Open File Location", icon: "folder", onTap: func() { _ = platform.OpenFolder(dir) }})
	}
	items = append(items, menuItem{divider: true})
	items = append(items, menuItem{label: "Quit FocusFlow", icon: "power", danger: true, onTap: func() { p.ctrl.Quit() }})
	p.showMenuAt(x, y, items)
}

// appLocation returns the folder containing the app's shortcut or executable.
func appLocation(app launcher.App) string {
	cand := app.Target
	if strings.HasPrefix(strings.ToLower(cand), "lnk:") {
		cand = cand[4:]
	}
	if app.IconPath != "" {
		if st, err := os.Stat(app.IconPath); err == nil && !st.IsDir() {
			if strings.HasSuffix(strings.ToLower(app.IconPath), ".lnk") || strings.HasSuffix(strings.ToLower(app.IconPath), ".exe") {
				return filepath.Dir(app.IconPath)
			}
		}
	}
	if cand == "" {
		return ""
	}
	if st, err := os.Stat(cand); err == nil && !st.IsDir() {
		return filepath.Dir(cand)
	}
	return ""
}

// ---------------------------------------------------------------------------
// Workspaces popup

func (p *Panel) buildWorkspacesPopup(ps *popupState) fyne.CanvasObject {
	pal := ps.pal
	const w = float32(320)

	title := ui.Text(pal, "Virtual Desktops", 15.5, ui.WeightSemiBold, pal.Fg)
	sub := ui.Text(pal, "Switch desktops or manage them in Task View", 12, ui.WeightRegular, pal.Secondary)
	header := ui.Col(2, title, sub)

	fail := func(msg string) {
		fyne.Do(func() {
			if p.popup == nil && !p.closed {
				cx, cy := platform.CursorPos()
				p.showMenuAt(cx, cy, []menuItem{
					{label: msg, icon: "info", disabled: true},
					{divider: true},
					{label: "Dismiss"},
				})
			}
		})
	}

	prevBtn := ui.Button(pal, "Previous", "chevron-left", ui.ButtonSecondary, ui.ButtonMedium, func() {
		p.closePopup(false)
		if err := platform.SwitchVirtualDesktop(-1); err != nil {
			fail("Couldn't switch desktop")
		}
	})
	nextBtn := ui.Button(pal, "Next", "chevron-right", ui.ButtonSecondary, ui.ButtonMedium, func() {
		p.closePopup(false)
		if err := platform.SwitchVirtualDesktop(1); err != nil {
			fail("Couldn't switch desktop")
		}
	})
	half := (w - 10) / 2
	navRow := ui.Row(10,
		ui.Fill(prevBtn, half, prevBtn.MinSize().Height),
		ui.Fill(nextBtn, half, nextBtn.MinSize().Height),
	)

	taskBtn := ui.Button(pal, "Open Task View", "taskview", ui.ButtonPrimary, ui.ButtonMedium, func() {
		p.closePopup(false)
		if err := platform.OpenTaskView(); err != nil {
			fail("Couldn't open Task View")
		}
	})
	taskRow := ui.Fill(taskBtn, w, taskBtn.MinSize().Height)

	note := ui.WrappedText(pal, "Windows doesn't let apps list desktops or jump straight to one. Task View shows every desktop and lets you create, rename or close them.", 12, ui.WeightRegular, pal.Secondary, w-46)
	noteCard := ui.Surface(pal, pal.Card, pal.BorderSoft, 1, 12, 12, 11, ui.Row(10, ui.IconImage("info", pal.Secondary, 16), note))

	hintRow := func(keys, label string) fyne.CanvasObject {
		keyBox := ui.Surface(pal, pal.Card, pal.BorderSoft, 1, 6, 7, 3, ui.Text(pal, keys, 11.3, ui.WeightMedium, pal.Fg))
		return ui.Between(keyBox, ui.Text(pal, label, 12, ui.WeightRegular, pal.Secondary))
	}

	content := ui.Col(12, header, navRow, taskRow, noteCard,
		ui.Col(8, hintRow("Win + Tab", "Task View"), hintRow("Win + Ctrl + ← / →", "Switch desktop")))
	ps.size(w, content.MinSize().Height)
	return content
}
