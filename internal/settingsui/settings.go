// Package settingsui implements FocusFlow's borderless, sidebar-based settings
// window. The window is created lazily, lives hidden between visits and is
// rebuilt in place when the palette changes.
package settingsui

import (
	"image/color"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"focusflow/internal/launcher"
	"focusflow/internal/model"
	"focusflow/internal/platform"
	"focusflow/internal/sysinfo"
	"focusflow/internal/ui"
)

// Host is the application surface the settings window talks to.
type Host interface {
	Config() model.Config
	ApplyConfig(fn func(cfg *model.Config)) model.Config
	Launcher() *launcher.Manager
	SysInfo() *sysinfo.Service
	Pinned() []string
	SetPinned(ids []string)
	Shortcuts() []model.CustomShortcut
	SetShortcuts(items []model.CustomShortcut)
	SaveNow()
	DataPath() string
	ResetAll() model.Config
	Restart()
	Quit()
}

const (
	winW      = float32(840)
	winH      = float32(560)
	sideW     = float32(236)
	mainPadX  = float32(30)
	mainTop   = float32(22)
	mainBot   = float32(24)
	headerGap = float32(14)
	mainW     = winW - sideW - 1
	bodyW     = mainW - 2*mainPadX
	winRadius = 12
)

// Settings is the settings window controller.
type Settings struct {
	app  fyne.App
	host Host
	win  fyne.Window
	hwnd uintptr

	pal   ui.Palette
	cfg   model.Config
	tab   string
	built  bool
	shown  bool
	placed bool
	scale  float32

	cleanups       []func()
	draft          shortcutDraft
	startupErr     string
	addWidgetState map[string]string
}

type page struct {
	title    string
	subtitle string
	body     fyne.CanvasObject
}

type tabDef struct {
	id    string
	label string
	icon  string
	build func(s *Settings, pal ui.Palette) page
}

func getTabs() []tabDef {
	return []tabDef{
		{"general", "General", "sliders", pageGeneral},
		{"panel", "Panel", "monitor", pagePanel},
		{"widgets", "Widgets", "widgets", pageWidgets},
		{"appearance", "Appearance", "palette", pageAppearance},
		{"display", "Display", "sun", pageDisplay},
		{"startup", "Startup", "rocket", pageStartup},
		{"about", "About", "info", pageAbout},
	}
}

// New creates a settings controller. No window exists until Show is called.
func New(app fyne.App, host Host) *Settings {
	s := &Settings{app: app, host: host, tab: "general"}
	s.cfg = host.Config()
	s.pal = ui.NewPalette(model.ResolveTheme(s.cfg.Appearance))
	return s
}

func (s *Settings) runCleanups() {
	for _, fn := range s.cleanups {
		fn()
	}
	s.cleanups = nil
}

// addCleanup registers a callback invoked before the next rebuild, on hide
// and on close.
func (s *Settings) addCleanup(fn func()) { s.cleanups = append(s.cleanups, fn) }

func normalizeTab(tab string) string {
	switch tab {
	case "shortcuts", "pinned":
		return "general"
	}
	for _, t := range getTabs() {
		if t.id == tab {
			return tab
		}
	}
	return ""
}

// Show opens (or reveals) the settings window on the given tab. An empty tab
// keeps the current selection. Must be called on the UI thread.
func (s *Settings) Show(tab string) {
	if t := normalizeTab(tab); t != "" {
		s.tab = t
	}
	if s.tab == "" {
		s.tab = "general"
	}
	if s.win == nil {
		s.createWindow()
		return
	}
	s.rebuild()
	s.present()
}

func (s *Settings) createWindow() {
	s.cfg = s.host.Config()
	s.pal = ui.NewPalette(model.ResolveTheme(s.cfg.Appearance))
	w := s.app.NewWindow("FocusFlow — [ SYSTEM CONFIGURATION ]")
	w.SetPadded(false)
	w.SetCloseIntercept(func() { s.Hide() })
	w.SetContent(s.buildRoot())
	w.Resize(fyne.NewSize(winW, winH))
	w.CenterOnScreen()
	w.Show()
	w.RequestFocus()
	s.win = w
	s.shown = true
	s.placed = true
	if c := w.Canvas(); c != nil {
		s.scale = c.Scale()
	}
	if s.scale <= 0 {
		s.scale = 1
	}
}

// present reveals the settings window and brings it to the foreground.
func (s *Settings) present() {
	if s.win == nil {
		return
	}
	s.win.Show()
	s.win.RequestFocus()
	s.shown = true
	if c := s.win.Canvas(); c != nil {
		c.Focus(nil)
	}
}

func clampToMonitors(r platform.Rect) platform.Rect {
	mons := platform.EnumerateMonitors()
	if len(mons) == 0 {
		return r
	}
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	for _, m := range mons {
		if cx >= m.X && cx < m.X+m.Width && cy >= m.Y && cy < m.Y+m.Height {
			return r
		}
	}
	mon := platform.SelectMonitor(mons, "primary")
	if r.W > mon.Width {
		r.W = mon.Width
	}
	if r.H > mon.Height {
		r.H = mon.Height
	}
	r.X = mon.X + (mon.Width-r.W)/2
	r.Y = mon.Y + (mon.Height-r.H)/2
	return r
}

// Hide hides the window without destroying it.
func (s *Settings) Hide() {
	if s.win != nil {
		s.win.Hide()
	}
	s.shown = false
	s.runCleanups()
}

// CloseWindow destroys the window (called when quitting the app).
func (s *Settings) CloseWindow() {
	s.runCleanups()
	if s.win != nil {
		s.win.SetCloseIntercept(nil)
		s.win.Close()
		s.win = nil
	}
	s.hwnd = 0
	s.built = false
	s.shown = false
	s.placed = false
}

// Rebuild recreates the window contents from the current configuration and
// palette. It is called after any change that alters colours or the theme.
func (s *Settings) Rebuild() {
	if s.win == nil {
		return
	}
	s.rebuild()
}

func (s *Settings) rebuild() {
	if s.win == nil {
		return
	}
	s.runCleanups()
	s.cfg = s.host.Config()
	s.pal = ui.NewPalette(model.ResolveTheme(s.cfg.Appearance))
	s.win.SetContent(s.buildRoot())
	s.built = true
}

// selectTab switches the visible page.
func (s *Settings) selectTab(id string) {
	if normalizeTab(id) == "" || id == s.tab {
		return
	}
	s.tab = id
	s.rebuild()
	if s.win != nil && s.win.Canvas() != nil {
		s.win.Canvas().Focus(nil)
	}
}

// ---------------------------------------------------------------------------
// Root layout

type rootLayout struct{ sideW float32 }

func (l rootLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	if len(objs) < 5 {
		return
	}
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(size)
	objs[1].Move(fyne.NewPos(0, 0))
	objs[1].Resize(fyne.NewSize(l.sideW, size.Height))
	objs[2].Move(fyne.NewPos(0, 0))
	objs[2].Resize(fyne.NewSize(l.sideW, size.Height))
	objs[3].Move(fyne.NewPos(l.sideW, 0))
	objs[3].Resize(fyne.NewSize(1, size.Height))
	objs[4].Move(fyne.NewPos(l.sideW+1, 0))
	objs[4].Resize(fyne.NewSize(size.Width-l.sideW-1, size.Height))
}

func (l rootLayout) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(720, 480) }

type sidebarLayout struct{ bottomH float32 }

func (l sidebarLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	if len(objs) < 2 {
		return
	}
	topH := size.Height - l.bottomH
	if topH < 0 {
		topH = 0
	}
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(fyne.NewSize(size.Width, topH))
	objs[1].Move(fyne.NewPos(0, topH))
	objs[1].Resize(fyne.NewSize(size.Width, l.bottomH))
}

func (l sidebarLayout) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(sideW, winH) }

// dragBar is a mouse-down surface that starts a native window move.
type dragBar struct {
	widget.BaseWidget
	h       *Settings
	content fyne.CanvasObject
}

func newDragBar(s *Settings, content fyne.CanvasObject) *dragBar {
	d := &dragBar{h: s, content: content}
	d.ExtendBaseWidget(d)
	return d
}

func (d *dragBar) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(d.content)
}

func (d *dragBar) MouseDown(*desktop.MouseEvent) {
	platform.BeginWindowDrag(d.h.hwnd)
}

func (d *dragBar) Cursor() desktop.Cursor { return desktop.DefaultCursor }

func (s *Settings) buildRoot() fyne.CanvasObject {
	s.cfg = s.host.Config()
	pal := s.pal

	mainBg := canvas.NewRectangle(ui.WithAlpha(pal.Popup, 255))
	mainBg.CornerRadius = 0

	var sidebarBg color.NRGBA
	if pal.Dark {
		sidebarBg = ui.Mix(pal.Popup, color.NRGBA{R: 0, G: 0, B: 0, A: 255}, 0.26)
	} else {
		sidebarBg = ui.Mix(pal.Popup, pal.Bg, 0.9)
	}
	sidebarBg.A = 255
	sideRect := canvas.NewRectangle(sidebarBg)
	sideRect.CornerRadius = 0
	divider := canvas.NewRectangle(pal.Border)

	side := s.buildSidebar(pal, sidebarBg)
	main := s.buildMain(pal)

	return container.New(rootLayout{sideW: sideW},
		mainBg,
		sideRect,
		side,
		divider,
		main,
	)
}

func (s *Settings) buildSidebar(pal ui.Palette, sideBg color.NRGBA) fyne.CanvasObject {
	brandTitle := ui.Text(pal, "FOCUSFLOW", 14.5, ui.WeightBold, pal.Fg)
	brandSub := ui.Text(pal, "[ SYSTEM CONFIG ]", 10.5, ui.WeightMedium, pal.Accent)
	brand := ui.Inset(ui.Row(10, ui.BrandMark(28), ui.Col(2, brandTitle, brandSub)), 16, 18, 0, 18)

	navTop := make([]fyne.CanvasObject, 0, 5)
	allTabs := getTabs()
	for _, t := range allTabs[:5] {
		navTop = append(navTop, s.navRow(pal, t))
	}
	systemLabel := ui.Inset(ui.Text(pal, "[ SYSTEM ]", 10.4, ui.WeightSemiBold, pal.Tertiary), 0, 22, 0, 22)
	navBottom := make([]fyne.CanvasObject, 0, 2)
	for _, t := range allTabs[5:] {
		navBottom = append(navBottom, s.navRow(pal, t))
	}

	topObjs := []fyne.CanvasObject{
		brand,
		ui.Gap(1, 16),
		ui.Inset(ui.Col(3, navTop...), 0, 12, 0, 12),
		ui.Inset(ui.Col(6, systemLabel, ui.Col(3, navBottom...)), 6, 0, 0, 0),
	}
	topCol := ui.Col(0, topObjs...)

	// --- Bottom block ------------------------------------------------------
	version := ui.Text(pal, "FocusFlow "+model.Version, 11, ui.WeightMedium, pal.Tertiary)
	quitRow := s.sidebarAction(pal, "power", "Quit FocusFlow", func() { s.host.Quit() })
	bottom := ui.Inset(ui.Col(8,
		ui.Inset(ui.Divider(pal, false, 1), 0, 10, 0, 10),
		quitRow,
		ui.Inset(version, 0, 12, 0, 12),
	), 0, 12, 12, 12)
	bottomH := bottom.MinSize().Height

	wrap := container.New(sidebarLayout{bottomH: bottomH}, ui.Fill(topCol, sideW, winH-bottomH), ui.Fill(bottom, sideW, bottomH))
	return wrap
}

func (s *Settings) trafficLight(fill, glyphHex, icon string, onTap func()) fyne.CanvasObject {
	fillCol := ui.Color(fill)
	circle := canvas.NewCircle(fillCol)
	ic := ui.IconImage(icon, ui.Color(glyphHex), 8)
	box := ui.NewTapBox(s.pal, container.NewStack(ui.Slot(circle, 12, 12), container.NewCenter(ic)),
		fillCol, ui.Lighten(fillCol, 0.14), ui.Darken(fillCol, 0.08), 6, onTap)
	box.SetFill(fillCol)
	return box
}

func (s *Settings) centerOnCurrentMonitor() {
	if s.hwnd == 0 {
		return
	}
	r := platform.WindowRect(s.hwnd)
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	mon := platform.SelectMonitor(platform.EnumerateMonitors(), "primary")
	for _, m := range platform.EnumerateMonitors() {
		if cx >= m.X && cx < m.X+m.Width && cy >= m.Y && cy < m.Y+m.Height {
			mon = m
			break
		}
	}
	nr := platform.Rect{
		X: mon.X + (mon.Width-r.W)/2,
		Y: mon.Y + (mon.Height-r.H)/2,
		W: r.W, H: r.H,
	}
	platform.MoveResize(s.hwnd, nr)
}

func (s *Settings) navRow(pal ui.Palette, t tabDef) fyne.CanvasObject {
	selected := s.tab == t.id
	fg := pal.Fg
	iconCol := pal.Secondary
	weight := ui.WeightMedium
	normal, hover, pressed := color.NRGBA{}, ui.WithAlpha(pal.Fg, 20), ui.WithAlpha(pal.Fg, 32)
	if selected {
		fg = pal.OnAccent
		iconCol = pal.OnAccent
		weight = ui.WeightSemiBold
		normal = pal.Accent
		hover = ui.Lighten(pal.Accent, 0.08)
		pressed = ui.Darken(pal.Accent, 0.08)
	}
	rad := float32(6)
	if pal.Theme.Radius == 0 {
		rad = 0
	}
	content := ui.Fill(ui.Inset(ui.Row(10, ui.IconImage(t.icon, iconCol, 15), ui.Text(pal, "[ "+strings.ToUpper(t.label)+" ]", 12.2, weight, fg)), 7, 10, 7, 10), sideW-24, 32)
	id := t.id
	box := ui.NewTapBox(pal, content, normal, hover, pressed, rad, func() { s.selectTab(id) })
	return box
}

func (s *Settings) sidebarAction(pal ui.Palette, icon, label string, onTap func()) fyne.CanvasObject {
	fg := pal.Secondary
	rad := float32(6)
	if pal.Theme.Radius == 0 {
		rad = 0
	}
	content := ui.Fill(ui.Inset(ui.Row(9, ui.IconImage(icon, fg, 14), ui.Text(pal, label, 12, ui.WeightMedium, pal.Fg)), 7, 10, 7, 10), sideW-24, 30)
	return ui.NewTapBox(pal, content, color.NRGBA{}, ui.WithAlpha(pal.Fg, 20), ui.WithAlpha(pal.Fg, 32), rad, onTap)
}

func (s *Settings) buildMain(pal ui.Palette) fyne.CanvasObject {
	title := ""
	subtitle := ""
	var body fyne.CanvasObject
	built := false
	for _, t := range getTabs() {
		if t.id == s.tab {
			p := t.build(s, pal)
			title, subtitle, body = p.title, p.subtitle, p.body
			built = true
			break
		}
	}
	if !built {
		title, subtitle, body = "Settings", "", ui.Gap(0, 0)
	}

	headObjs := []fyne.CanvasObject{
		ui.Text(pal, "[ "+strings.ToUpper(title)+" ]", 20, ui.WeightBold, pal.Fg),
	}
	if subtitle != "" {
		headObjs = append(headObjs, ui.Inset(ui.Text(pal, subtitle, 12, ui.WeightRegular, pal.Secondary), 4, 0, 0, 0))
	}
	header := ui.Inset(ui.Col(0, headObjs...), 0, 0, headerGap, 0)

	scroll := container.NewVScroll(body)
	content := container.NewBorder(header, nil, nil, nil, scroll)
	return ui.Inset(content, mainTop, mainPadX, mainBot, mainPadX)
}

var _ = strings.TrimSpace
