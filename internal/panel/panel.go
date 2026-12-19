// Package panel implements the FocusFlow desktop panel window, its widgets and
// the popups it opens (launcher, calendar, quick settings, workspaces, menus).
package panel

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"reflect"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"focusflow/internal/launcher"
	"focusflow/internal/model"
	"focusflow/internal/platform"
	"focusflow/internal/sysinfo"
	"focusflow/internal/ui"
)

// Controller is the application surface the panel talks to.
type Controller interface {
	Config() model.Config
	ApplyConfig(fn func(cfg *model.Config)) model.Config
	Launcher() *launcher.Manager
	SysInfo() *sysinfo.Service
	Pinned() []string
	SetPinned(ids []string)
	OpenSettings(tab string)
	Restart()
	Quit()
}

// panelGeometry is the native geometry for the current configuration, in
// physical pixels (except radii/sizes noted otherwise).
type panelGeometry struct {
	monitor  platform.Monitor
	rect     platform.Rect
	radiusPx int
	floating bool
	edge     string
}

// computeGeometry derives the panel window rectangle for a configuration.
func computeGeometry(cfg model.Config, monitors []platform.Monitor) panelGeometry {
	mon := platform.SelectMonitor(monitors, cfg.Panel.Monitor)
	h := int(math.Round(float64(cfg.Panel.Height) * mon.Scale))
	if h < 1 {
		h = 1
	}
	g := panelGeometry{monitor: mon, floating: cfg.Panel.Floating, edge: cfg.Panel.Edge}
	if g.edge != "bottom" {
		g.edge = "top"
	}
	if cfg.Panel.Floating {
		margin := int(math.Round(float64(cfg.Panel.FloatMargin) * mon.Scale))
		w := int(math.Round(float64(mon.Width) * float64(cfg.Panel.WidthPercent) / 100.0))
		maxW := mon.Width - 2*margin
		if maxW < 120 {
			maxW = mon.Width
		}
		if w > maxW {
			w = maxW
		}
		if w < 120 {
			w = 120
		}
		x := mon.X + (mon.Width-w)/2
		y := mon.Y + margin
		if g.edge == "bottom" {
			y = mon.Y + mon.Height - margin - h
		}
		g.rect = platform.Rect{X: x, Y: y, W: w, H: h}
		if cfg.Appearance.Radius > 0 {
			r := int(math.Round(float64(cfg.Appearance.Radius) * mon.Scale))
			if r > h/2 {
				r = h / 2
			}
			g.radiusPx = r
		}
	} else {
		y := mon.Y
		if g.edge == "bottom" {
			y = mon.Y + mon.Height - h
		}
		g.rect = platform.Rect{X: mon.X, Y: y, W: mon.Width, H: h}
	}
	return g
}

// Panel owns the always-on desktop panel window.
type Panel struct {
	app  fyne.App
	ctrl Controller
	win  fyne.Window
	hwnd uintptr

	appbar   *platform.AppBar
	appBarKey string

	// Configuration & palette (owned by the UI thread).
	cfg    model.Config
	hasCfg bool
	pal    ui.Palette

	// UI tree.
	bgImage   *canvas.Image
	root      *fyne.Container
	content   *fyne.Container
	border    fyne.CanvasObject
	leftRow   *fyne.Container
	centerRow *fyne.Container
	rightRow  *fyne.Container

	bindings []snapBinding
	clocks   []clockBinding
	needFast bool

	// Geometry & visibility.
	monitors   []platform.Monitor
	geom       panelGeometry
	scale      float32
	shown      bool
	autoHidden bool
	closed     bool

	// Frosted / translucent backdrop.
	backdropRaw     *image.RGBA
	backdropBlur    *image.RGBA
	backdropValid   bool
	backdropFrosted bool
	recapGen        int
	recapTimer      *time.Timer
	hiddenForCapture int

	// Auto-hide.
	ahStop         chan struct{}
	ahOutsideSince time.Time
	ahRevealAt     time.Time

	// Clock ticker.
	clockStop chan struct{}
	closeOnce sync.Once

	// Application icon cache.
	iconCache   map[string]image.Image
	iconFailed  map[string]bool
	iconWaiters map[string][]func(image.Image)
	iconLoading map[string]bool

	// Popup window (one reusable borderless window).
	popupWin      fyne.Window
	popupHWND     uintptr
	popupWinShown bool
	popup         *popupState
	popupSeq      int
}

// New creates the panel and its native window (hidden). Call Show to display.
func New(app fyne.App, ctrl Controller) *Panel {
	p := &Panel{
		app:         app,
		ctrl:        ctrl,
		iconCache:   map[string]image.Image{},
		iconFailed:  map[string]bool{},
		iconWaiters: map[string][]func(image.Image){},
		iconLoading: map[string]bool{},
		clockStop:   make(chan struct{}),
	}
	p.win = app.NewWindow("FocusFlow")
	p.win.SetPadded(false)
	p.win.SetFixedSize(true)
	p.win.SetCloseIntercept(func() {})
	p.cfg = ctrl.Config()
	p.pal = ui.NewPalette(model.ResolveTheme(p.cfg.Appearance))
	p.hasCfg = true
	p.bgImage = canvas.NewImageFromImage(solidImage(p.pal.Bg))
	p.bgImage.FillMode = canvas.ImageFillStretch
	p.bgImage.ScaleMode = canvas.ImageScaleSmooth
	p.monitors = platform.EnumerateMonitors()
	p.geom = computeGeometry(p.cfg, p.monitors)
	p.buildUI()
	go p.clockLoop()
	return p
}

func solidImage(c color.NRGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i+0] = c.R
		img.Pix[i+1] = c.G
		img.Pix[i+2] = c.B
		img.Pix[i+3] = 255
	}
	return img
}

// Show creates the native window, captures the backdrop and reveals the panel.
func (p *Panel) Show() {
	if p.shown || p.closed {
		return
	}
	p.shown = true
	p.autoHidden = false
	// Fyne creates the GLFW window on first Show; restyle it natively right
	// away and hide it again while the first backdrop is captured.
	p.win.Show()
	if hwnd, err := platform.ConfigurePanelWindow(p.win); err == nil && hwnd != 0 {
		p.hwnd = hwnd
		platform.HideWindow(p.hwnd)
	}
	p.appbar = platform.NewAppBar(p.hwnd)
	p.monitors = platform.EnumerateMonitors()
	p.scale = p.win.Canvas().Scale()
	if p.scale <= 0 {
		p.scale = 1
	}
	p.geom = computeGeometry(p.cfg, p.monitors)
	p.rebuildBorder()
	p.applyWindowFrame(false)
	if p.needsBackdrop() {
		if !p.backdropValid || p.backdropFrosted != p.cfg.Appearance.Frosted {
			p.captureNow()
		}
	}
	p.recomposite()
	p.placePanel(true)
	time.AfterFunc(110*time.Millisecond, func() {
		fyne.Do(func() {
			if p.shown && !p.autoHidden && !p.closed {
				p.placePanel(true)
			}
		})
	})
	p.applyAppBar()
	p.syncAutoHideWatcher()
}

// RefreshPinned rebuilds the panel widgets to reflect updated pinned apps.
func (p *Panel) RefreshPinned() {
	fyne.Do(func() {
		if p.closed {
			return
		}
		p.buildUI()
		p.recomposite()
	})
}

// Close releases timers, popups and the appbar reservation.
func (p *Panel) Close() {
	p.closeOnce.Do(func() {
		p.closed = true
		close(p.clockStop)
		if p.ahStop != nil {
			close(p.ahStop)
			p.ahStop = nil
		}
		p.recapGen++
		if p.recapTimer != nil {
			p.recapTimer.Stop()
			p.recapTimer = nil
		}
		p.ctrl.SysInfo().SetFastSource("panel", false)
		p.closePopup(false)
		if p.appbar != nil {
			p.appbar.Remove()
			p.appbar = nil
		}
		p.appBarKey = ""
		if p.popupWin != nil {
			p.popupWin.SetCloseIntercept(nil)
			p.popupWin.Close()
			p.popupWin = nil
			p.popupWinShown = false
			p.popupHWND = 0
		}
		p.shown = false
	})
}

// SetConfig applies a new configuration live: theme, widgets, geometry.
func (p *Panel) SetConfig(cfg model.Config) {
	if p.hasCfg && reflect.DeepEqual(p.cfg, cfg) {
		return
	}
	prev := p.cfg
	oldGeom := p.geom
	oldResolved := model.ResolveTheme(prev.Appearance)
	newResolved := model.ResolveTheme(cfg.Appearance)

	p.cfg = cfg
	p.pal = ui.NewPalette(newResolved)
	p.hasCfg = true
	ui.Animations.Store(cfg.General.Animations)

	if p.popup != nil {
		p.closePopup(true)
	}

	p.monitors = platform.EnumerateMonitors()
	p.geom = computeGeometry(cfg, p.monitors)

	geomChanged := p.geom != oldGeom
	frostChanged := oldResolved.Frosted != newResolved.Frosted
	transChanged := (oldResolved.Opacity < 0.999) != (newResolved.Opacity < 0.999)
	bgChanged := oldResolved.Background != newResolved.Background || math.Abs(oldResolved.Opacity-newResolved.Opacity) > 0.0005

	p.buildUI()

	if !p.needsBackdrop() {
		p.backdropValid = false
		p.recapCancel()
		p.recomposite()
	} else if geomChanged || frostChanged || transChanged || !p.backdropValid {
		p.backdropValid = false
		if p.shown && !p.autoHidden {
			p.recapture(130 * time.Millisecond)
		}
		p.recomposite()
	} else if bgChanged {
		p.recomposite()
	}

	p.applyWindowFrame(p.shown && !p.autoHidden)
	p.applyAppBar()

	if cfg.Panel.AutoHide && p.shown && !p.autoHidden {
		p.ahOutsideSince = time.Time{}
	}
	p.syncAutoHideWatcher()
}

// applyWindowFrame syncs the Fyne window size with the physical geometry.
func (p *Panel) applyWindowFrame(place bool) {
	sc := p.win.Canvas().Scale()
	if sc <= 0 {
		sc = 1
	}
	p.scale = sc
	w := float32(p.geom.rect.W) / sc
	h := float32(p.geom.rect.H) / sc
	if p.root != nil {
		if minH := p.root.MinSize().Height; minH > h {
			h = minH
			p.geom.rect.H = int(math.Round(float64(h * sc)))
		}
	}
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	p.win.Resize(fyne.NewSize(w, h))
	if place && p.hwnd != 0 && p.shown && !p.autoHidden {
		p.placePanel(true)
	}
}

// placePanel positions the native panel window without activating it.
func (p *Panel) placePanel(show bool) {
	if p.hwnd == 0 {
		return
	}
	platform.PlaceWindow(p.hwnd, platform.WindowOptions{
		Rect:         p.geom.rect,
		Topmost:      p.cfg.Panel.AlwaysOnTop,
		RadiusPx:     p.geom.radiusPx,
		Show:         show,
		Activate:     false,
		RoundCorners: p.geom.radiusPx > 0,
		Shadow:       p.geom.radiusPx > 0,
	})
}

// applyAppBar reserves the work area strip when appropriate.
func (p *Panel) applyAppBar() {
	if p.appbar == nil {
		return
	}
	cfg := p.cfg.Panel
	reserve := p.shown && !cfg.AutoHide && cfg.ReserveSpace
	reserveH := p.geom.rect.H
	if cfg.Floating {
		reserveH += int(math.Round(float64(cfg.FloatMargin) * p.geom.monitor.Scale))
	}
	key := ""
	if reserve {
		key = fmt.Sprintf("%s|%s|%d", cfg.Edge, p.geom.monitor.Device, reserveH)
	}
	if key == p.appBarKey {
		return
	}
	p.appBarKey = key
	if !reserve {
		p.appbar.Remove()
		return
	}
	_ = p.appbar.Set(cfg.Edge, p.geom.monitor, reserveH)
}

// ---------------------------------------------------------------------------
// UI construction

func (p *Panel) buildUI() {
	p.leftRow, p.centerRow, p.rightRow = p.buildClusters()
	padX := float32(14)
	if p.cfg.Panel.Floating {
		padX = 10
	}
	p.content = container.New(panelLayout{padX: padX}, p.leftRow, p.centerRow, p.rightRow)
	catcher := ui.NewTapBox(p.pal, ui.Gap(0, 0), color.NRGBA{}, color.NRGBA{}, color.NRGBA{}, 0, nil)
	catcher.SetOnTap(func() {
		if p.popup != nil {
			p.closePopup(true)
		}
	})
	catcher.SetSecondaryTap(func(ev *fyne.PointEvent) {
		cx, cy := platform.CursorPos()
		p.showPanelMenu(cx, cy)
	})
	p.root = container.NewStack(p.bgImage, catcher, p.content, p.buildBorder())
	p.win.SetContent(p.root)

	p.ctrl.SysInfo().SetFastSource("panel", p.needFast)
	snap := p.ctrl.SysInfo().Snapshot()
	for _, b := range p.bindings {
		b.update(snap)
	}
	p.updateClocks(time.Now())
	p.recomposite()
}

func (p *Panel) rebuildBorder() {
	if p.root != nil && len(p.root.Objects) >= 4 {
		nb := p.buildBorder()
		p.border = nb
		p.root.Objects[3] = nb
		p.root.Refresh()
	}
}

func (p *Panel) buildBorder() fyne.CanvasObject {
	if p.geom.floating {
		r := canvas.NewRectangle(color.NRGBA{})
		if p.geom.radiusPx == 0 {
			r.StrokeColor = ui.WithAlpha(p.pal.Accent, 180)
			r.StrokeWidth = 2
			r.CornerRadius = 0
			return r
		}
		alpha := uint8(38)
		if !p.pal.Dark {
			alpha = 30
		}
		r.StrokeColor = ui.WithAlpha(p.pal.Fg, alpha)
		r.StrokeWidth = 1
		rd := float32(p.cfg.Appearance.Radius)
		if maxR := float32(p.cfg.Panel.Height) / 2; rd > maxR {
			rd = maxR
		}
		r.CornerRadius = rd
		return r
	}
	line := canvas.NewRectangle(ui.WithAlpha(p.pal.Fg, 26))
	return container.New(edgeLineLayout{atBottom: p.cfg.Panel.Edge != "bottom"}, line)
}

func (p *Panel) updateClocks(now time.Time) {
	for _, c := range p.clocks {
		c.update(now)
	}
}

func (p *Panel) clockLoop() {
	t := time.NewTicker(time.Second)
	defer t.Stop()
	for {
		select {
		case <-p.clockStop:
			return
		case now := <-t.C:
			fyne.Do(func() {
				if !p.closed {
					p.updateClocks(now)
				}
			})
		}
	}
}

// ---------------------------------------------------------------------------
// Backdrop capture (frosted / translucent glass)

func (p *Panel) needsBackdrop() bool {
	return model.ResolveTheme(p.cfg.Appearance).Opacity < 0.999
}

func (p *Panel) blurRadiusPx() int {
	r := int(math.Round(20 * p.geom.monitor.Scale))
	if r < 8 {
		r = 8
	}
	if r > 48 {
		r = 48
	}
	return r
}

// recomposite rebuilds the panel background image from the cached capture.
func (p *Panel) recomposite() {
	if p.bgImage == nil {
		return
	}
	rt := model.ResolveTheme(p.cfg.Appearance)
	var img image.Image
	switch {
	case rt.Opacity >= 0.999:
		img = solidImage(p.pal.Bg)
	case !p.backdropValid:
		img = solidImage(p.pal.Bg)
	case rt.Frosted && p.backdropBlur != nil:
		img = platform.BlendBackdrop(p.backdropBlur, rt.Background, rt.Opacity)
	case !rt.Frosted && p.backdropRaw != nil:
		img = platform.BlendBackdrop(p.backdropRaw, rt.Background, rt.Opacity)
	case p.backdropBlur != nil:
		img = platform.BlendBackdrop(p.backdropBlur, rt.Background, rt.Opacity)
	case p.backdropRaw != nil:
		img = platform.BlendBackdrop(p.backdropRaw, rt.Background, rt.Opacity)
	default:
		img = solidImage(p.pal.Bg)
	}
	p.bgImage.Image = img
	p.bgImage.Refresh()
}

// captureNow grabs the desktop behind the panel synchronously. The caller must
// ensure the panel window is not covering the region (hidden or not yet shown).
func (p *Panel) captureNow() bool {
	rect := p.geom.rect
	raw, err := platform.CaptureScreen(rect.X, rect.Y, rect.W, rect.H)
	if err != nil {
		p.backdropValid = false
		return false
	}
	frosted := p.cfg.Appearance.Frosted
	p.backdropRaw = raw
	p.backdropFrosted = frosted
	if frosted {
		p.backdropBlur = platform.BoxBlur(raw, p.blurRadiusPx())
	} else {
		p.backdropBlur = nil
	}
	p.backdropValid = true
	return true
}

// recapture schedules an asynchronous refresh of the backdrop. The panel is
// hidden for ~65 ms while the screen is sampled so it does not capture itself.
func (p *Panel) recapture(delay time.Duration) {
	if !p.shown || p.autoHidden || p.closed || p.hwnd == 0 || !p.needsBackdrop() {
		return
	}
	p.recapGen++
	gen := p.recapGen
	if p.recapTimer != nil {
		p.recapTimer.Stop()
	}
	p.recapTimer = time.AfterFunc(delay, func() {
		fyne.Do(func() {
			if gen != p.recapGen || !p.shown || p.autoHidden || p.closed || !p.needsBackdrop() {
				return
			}
			p.startRecapture(gen)
		})
	})
}

func (p *Panel) recapCancel() {
	p.recapGen++
	if p.recapTimer != nil {
		p.recapTimer.Stop()
		p.recapTimer = nil
	}
}

func (p *Panel) startRecapture(gen int) {
	rect := p.geom.rect
	frosted := p.cfg.Appearance.Frosted
	radius := p.blurRadiusPx()
	hideFirst := p.hiddenForCapture == 0 && !p.autoHidden
	if hideFirst {
		platform.HideWindow(p.hwnd)
	}
	p.hiddenForCapture++
	go func() {
		if hideFirst {
			time.Sleep(65 * time.Millisecond)
		}
		raw, err := platform.CaptureScreen(rect.X, rect.Y, rect.W, rect.H)
		var blur *image.RGBA
		if err == nil && frosted {
			blur = platform.BoxBlur(raw, radius)
		}
		fyne.Do(func() {
			p.hiddenForCapture--
			if err == nil && gen == p.recapGen && p.geom.rect == rect && p.needsBackdrop() {
				p.backdropRaw = raw
				p.backdropBlur = blur
				p.backdropFrosted = frosted
				p.backdropValid = true
				p.recomposite()
			}
			if p.hiddenForCapture == 0 && p.shown && !p.autoHidden && !p.closed {
				p.placePanel(true)
			}
		})
	}()
}

// refreshBackdrop forces a fresh capture (used by the panel context menu).
func (p *Panel) refreshBackdrop() {
	p.monitors = platform.EnumerateMonitors()
	newGeom := computeGeometry(p.cfg, p.monitors)
	if newGeom != p.geom {
		p.geom = newGeom
		p.rebuildBorder()
		p.applyWindowFrame(true)
		p.applyAppBar()
	}
	if !p.needsBackdrop() {
		return
	}
	p.backdropValid = false
	p.recapture(0)
}

// ---------------------------------------------------------------------------
// Auto-hide

func (p *Panel) syncAutoHideWatcher() {
	want := p.shown && !p.closed && p.cfg.Panel.AutoHide
	if want && p.ahStop == nil {
		stop := make(chan struct{})
		p.ahStop = stop
		go p.autoHideLoop(stop)
	} else if !want && p.ahStop != nil {
		close(p.ahStop)
		p.ahStop = nil
		if p.autoHidden {
			p.autoHidden = false
			if p.needsBackdrop() && !p.backdropValid {
				p.captureNow()
			}
			p.recomposite()
			p.placePanel(true)
		}
	}
}

func (p *Panel) autoHideLoop(stop chan struct{}) {
	t := time.NewTicker(80 * time.Millisecond)
	defer t.Stop()
	for {
		select {
		case <-stop:
			return
		case <-t.C:
			fyne.Do(func() {
				select {
				case <-stop:
					return
				default:
				}
				p.autoHideTick()
			})
		}
	}
}

func (p *Panel) autoHideTick() {
	if !p.shown || p.closed || !p.cfg.Panel.AutoHide {
		return
	}
	cx, cy := platform.CursorPos()
	g := p.geom
	mon := g.monitor
	top := g.edge == "top"
	pad := int(math.Round(6 * mon.Scale))
	edgeDepth := int(math.Round(3 * mon.Scale))
	if edgeDepth < 2 {
		edgeDepth = 2
	}
	if p.autoHidden {
		x0 := g.rect.X - pad*2
		x1 := g.rect.X + g.rect.W + pad*2
		onEdge := false
		if top {
			onEdge = cy >= mon.Y && cy <= mon.Y+edgeDepth
		} else {
			onEdge = cy <= mon.Y+mon.Height-1 && cy >= mon.Y+mon.Height-1-edgeDepth
		}
		if onEdge && cx >= x0 && cx <= x1 {
			p.revealFromAuto()
		}
		return
	}
	if p.popup != nil {
		p.ahOutsideSince = time.Time{}
		return
	}
	zone := g.rect
	zone.X -= pad
	zone.W += pad * 2
	if top {
		zone.H = g.rect.Y + g.rect.H - mon.Y + 2
		zone.Y = mon.Y
	} else {
		zone.H = mon.Y + mon.Height - g.rect.Y + 2
	}
	inZone := cx >= zone.X && cx <= zone.X+zone.W && cy >= zone.Y && cy <= zone.Y+zone.H
	if inZone || time.Since(p.ahRevealAt) < 250*time.Millisecond {
		p.ahOutsideSince = time.Time{}
		return
	}
	if p.ahOutsideSince.IsZero() {
		p.ahOutsideSince = time.Now()
		return
	}
	delay := time.Duration(p.cfg.Panel.AutoHideDelay) * time.Millisecond
	if time.Since(p.ahOutsideSince) >= delay {
		p.hideForAuto()
	}
}

func (p *Panel) hideForAuto() {
	if p.autoHidden || p.popup != nil || p.closed {
		return
	}
	if p.hiddenForCapture > 0 {
		return
	}
	p.autoHidden = true
	p.ahOutsideSince = time.Time{}
	p.recapCancel()
	p.backdropValid = false
	if p.hwnd != 0 {
		platform.HideWindow(p.hwnd)
	}
}

func (p *Panel) revealFromAuto() {
	if !p.autoHidden || p.closed {
		return
	}
	p.autoHidden = false
	p.ahRevealAt = time.Now()
	p.ahOutsideSince = time.Time{}
	if p.needsBackdrop() && !p.backdropValid {
		p.captureNow()
	}
	p.recomposite()
	p.placePanel(true)
	time.AfterFunc(100*time.Millisecond, func() {
		fyne.Do(func() {
			if p.shown && !p.autoHidden && !p.closed {
				p.placePanel(true)
			}
		})
	})
}

// ---------------------------------------------------------------------------
// Application icons

func iconKey(app launcher.App) string {
	return app.ID + "|" + app.IconPath + "|" + app.Target
}

// loadAppIcon fetches an application icon asynchronously and calls cb on the UI
// thread. cb may be invoked synchronously when the icon is already cached.
func (p *Panel) loadAppIcon(app launcher.App, cb func(image.Image)) {
	key := iconKey(app)
	if img, ok := p.iconCache[key]; ok {
		cb(img)
		return
	}
	if p.iconFailed[key] {
		return
	}
	p.iconWaiters[key] = append(p.iconWaiters[key], cb)
	if p.iconLoading[key] {
		return
	}
	p.iconLoading[key] = true
	go func() {
		img, err := p.ctrl.Launcher().Icon(app)
		fyne.Do(func() {
			delete(p.iconLoading, key)
			ws := p.iconWaiters[key]
			delete(p.iconWaiters, key)
			if p.closed {
				return
			}
			if err != nil || img == nil {
				p.iconFailed[key] = true
				return
			}
			p.iconCache[key] = img
			for _, w := range ws {
				w(img)
			}
		})
	}()
}

// ---------------------------------------------------------------------------
// Actions shared by widgets and popups

func (p *Panel) isPinned(id string) bool {
	for _, x := range p.ctrl.Pinned() {
		if x == id {
			return true
		}
	}
	return false
}

// togglePin pins or unpins an app and reports whether it is now pinned.
func (p *Panel) togglePin(app launcher.App) bool {
	ids := append([]string(nil), p.ctrl.Pinned()...)
	idx := -1
	for i, id := range ids {
		if id == app.ID {
			idx = i
			break
		}
	}
	if idx >= 0 {
		ids = append(ids[:idx], ids[idx+1:]...)
	} else {
		ids = append(ids, app.ID)
	}
	p.ctrl.SetPinned(ids)
	return idx < 0
}

// launchApp closes any popup and opens the app. Failures are reported in a
// small popup so the panel stays silent otherwise.
func (p *Panel) launchApp(app launcher.App) {
	if p.popup != nil {
		p.closePopup(false)
	}
	if err := p.ctrl.Launcher().Launch(app); err != nil {
		cx, cy := platform.CursorPos()
		name := app.Name
		if len(name) > 28 {
			name = name[:27] + "…"
		}
		_ = cx
		_ = cy
		p.showErrorToast("Couldn't open " + name)
	}
}
