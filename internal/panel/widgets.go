package panel

import (
	"fmt"
	"hash/fnv"
	"image"
	"image/color"
	"math"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"focusflow/internal/model"
	"focusflow/internal/platform"
	"focusflow/internal/sysinfo"
	"focusflow/internal/ui"
)

type snapBinding struct {
	id     string
	update func(sysinfo.Snapshot)
}

type clockBinding struct {
	id     string
	update func(time.Time)
}

// ---------------------------------------------------------------------------
// Layouts

// panelLayout places the left, centre and right widget clusters. The centre
// cluster is centred in the window unless that would collide with a side.
type panelLayout struct{ padX float32 }

func (l panelLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	if len(objs) < 3 {
		return
	}
	left, center, right := objs[0], objs[1], objs[2]
	lm, cm, rm := left.MinSize(), center.MinSize(), right.MinSize()
	maxW := size.Width - 2*l.padX
	if maxW < 0 {
		maxW = 0
	}

	lh := lm.Height
	if lh > size.Height {
		lh = size.Height
	}
	lw := lm.Width
	if lw > maxW {
		lw = maxW
	}
	left.Resize(fyne.NewSize(lw, lh))
	left.Move(fyne.NewPos(l.padX, (size.Height-lh)/2))

	rh := rm.Height
	if rh > size.Height {
		rh = size.Height
	}
	rw := rm.Width
	if rw > maxW {
		rw = maxW
	}
	right.Resize(fyne.NewSize(rw, rh))
	right.Move(fyne.NewPos(size.Width-l.padX-rw, (size.Height-rh)/2))

	ch := cm.Height
	if ch > size.Height {
		ch = size.Height
	}
	cw := cm.Width
	if cw > maxW {
		cw = maxW
	}
	const clusterGap = 10
	prefX := (size.Width - cw) / 2
	minX := l.padX + lw + clusterGap
	maxX := size.Width - l.padX - rw - clusterGap - cw
	cx := prefX
	if cx < minX {
		cx = minX
	}
	if cx > maxX {
		cx = maxX
	}
	if maxX < minX {
		// Not enough room: keep the centre inside the panel bounds.
		if cx < l.padX {
			cx = l.padX
		}
		if cx+cw > size.Width-l.padX {
			cw = size.Width - l.padX - cx
			if cw < 0 {
				cw = 0
			}
		}
	}
	center.Resize(fyne.NewSize(cw, ch))
	center.Move(fyne.NewPos(cx, (size.Height-ch)/2))
}

func (l panelLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	if len(objs) < 3 {
		return fyne.Size{}
	}
	lm, cm, rm := objs[0].MinSize(), objs[1].MinSize(), objs[2].MinSize()
	h := lm.Height
	if cm.Height > h {
		h = cm.Height
	}
	if rm.Height > h {
		h = rm.Height
	}
	return fyne.NewSize(lm.Width+cm.Width+rm.Width+2*l.padX+20, h)
}

// edgeLineLayout draws a single hairline on the panel's inner edge.
type edgeLineLayout struct{ atBottom bool }

func (l edgeLineLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	if len(objs) == 0 {
		return
	}
	y := float32(0)
	if l.atBottom {
		y = size.Height - 1
	}
	objs[0].Move(fyne.NewPos(0, y))
	objs[0].Resize(fyne.NewSize(size.Width, 1))
}

func (l edgeLineLayout) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(1, 1) }

// ---------------------------------------------------------------------------
// Cluster construction

func (p *Panel) buildClusters() (left, center, right *fyne.Container) {
	p.bindings = nil
	p.clocks = nil
	p.needFast = false
	spacing := float32(p.cfg.Appearance.WidgetSpacing)
	if spacing < 2 {
		spacing = 2
	}
	build := func(align string) *fyne.Container {
		list := model.WidgetsByAlign(p.cfg, align)
		objs := make([]fyne.CanvasObject, 0, len(list))
		for _, w := range list {
			obj, sb, cb, fast := p.buildWidget(w)
			if obj == nil {
				continue
			}
			if sb != nil {
				p.bindings = append(p.bindings, snapBinding{id: w.ID, update: sb})
			}
			if cb != nil {
				p.clocks = append(p.clocks, clockBinding{id: w.ID, update: cb})
			}
			if fast {
				p.needFast = true
			}
			objs = append(objs, obj)
		}
		return ui.Row(spacing, objs...)
	}
	return build(model.AlignLeft), build(model.AlignCenter), build(model.AlignRight)
}

func (p *Panel) padFor(size string) (hPad, vPad float32) {
	switch size {
	case model.SizeCompact:
		return 8, 3
	case model.SizeWide:
		return 13, 5
	default:
		return 10, 4
	}
}

func (p *Panel) pillRadius() float32 {
	if p.cfg.Appearance.Radius == 0 {
		return 0
	}
	return 8
}

func (p *Panel) pill(content fyne.CanvasObject, onTap func()) *ui.TapBox {
	return ui.NewTapBox(p.pal, content, color.NRGBA{}, ui.WithAlpha(p.pal.Fg, 24), ui.WithAlpha(p.pal.Fg, 40), p.pillRadius(), onTap)
}

func setIcon(img *canvas.Image, name string, col color.NRGBA, size float32) {
	if img == nil {
		return
	}
	res := ui.Icon(name, col, size)
	if img.Resource == res {
		return
	}
	img.Resource = res
	img.Refresh()
}

// buildWidget constructs one panel widget from its configuration.
func (p *Panel) buildWidget(w model.WidgetConfig) (fyne.CanvasObject, func(sysinfo.Snapshot), func(time.Time), bool) {
	pal := p.pal
	is := float32(p.cfg.Appearance.IconSize)
	if is < 12 {
		is = 12
	}
	fs := float32(p.cfg.Appearance.FontSize)
	if fs < 10 {
		fs = 10
	}
	ph, pv := p.padFor(w.Size)

	switch w.Type {
	case model.WidgetLauncher:
		var box *ui.TapBox
		icon := ui.IconImage("launcher", pal.Fg, is+1)
		var content fyne.CanvasObject
		if w.Size == model.SizeWide {
			content = ui.Inset(ui.Row(6, icon, ui.Text(pal, "Applications", fs, ui.WeightMedium, pal.Fg)), pv+1, ph+2, pv+1, ph)
		} else {
			content = ui.Inset(container.NewCenter(icon), pv+1, ph, pv+1, ph)
		}
		box = ui.NewTapBox(pal, content, color.NRGBA{}, ui.WithAlpha(pal.Fg, 24), ui.WithAlpha(pal.Fg, 42), p.pillRadius(), nil)
		box.SetOnTap(func() {
			p.togglePopup("launcher", popupSpec{
				key:    "launcher",
				anchor: anchorSpec{kind: anchorWidget, obj: box, align: "left"},
				build:  p.buildLauncherPopup,
			})
		})
		return box, nil, nil, false

	case model.WidgetPinned:
		return p.buildPinned(w), nil, nil, false

	case model.WidgetWorkspaces:
		icon := ui.IconImage("workspaces", pal.Fg, is)
		label := w.Get("label", "Desktops")
		children := []fyne.CanvasObject{icon}
		if label != "" && w.Size != model.SizeCompact {
			children = append(children, ui.Text(pal, label, fs-0.2, ui.WeightMedium, pal.Fg))
		}
		content := ui.Inset(ui.Row(6, children...), pv+1, ph+1, pv+1, ph+1)
		var box *ui.TapBox
		box = ui.NewTapBox(pal, content, color.NRGBA{}, ui.WithAlpha(pal.Fg, 24), ui.WithAlpha(pal.Fg, 40), p.pillRadius(), nil)
		box.SetOnTap(func() {
			p.togglePopup("workspaces", popupSpec{
				key:    "workspaces",
				anchor: anchorSpec{kind: anchorWidget, obj: box, align: "left"},
				build:  p.buildWorkspacesPopup,
			})
		})
		return box, nil, nil, false

	case model.WidgetClock:
		fmt24 := w.Get("format", "24") != "12"
		showDate := w.GetBool("date", true)
		showSecs := w.GetBool("seconds", false)
		timeText := ui.Text(pal, "", fs+1.4, ui.WeightSemiBold, pal.Fg)
		var rowObjs []fyne.CanvasObject
		var dateText *canvas.Text
		if showDate {
			dateText = ui.Text(pal, "", fs-0.3, ui.WeightMedium, pal.Secondary)
			rowObjs = append(rowObjs, dateText)
		}
		rowObjs = append(rowObjs, timeText)
		content := ui.Inset(ui.Row(8, rowObjs...), pv+1, ph+2, pv+1, ph+2)
		var box *ui.TapBox
		box = ui.NewTapBox(pal, content, color.NRGBA{}, ui.WithAlpha(pal.Fg, 22), ui.WithAlpha(pal.Fg, 38), p.pillRadius(), nil)
		box.SetOnTap(func() {
			p.togglePopup("calendar", popupSpec{
				key:    "calendar",
				anchor: anchorSpec{kind: anchorWidget, obj: box, align: "center"},
				build:  p.buildCalendarPopup,
			})
		})
		upd := func(t time.Time) {
			layout := "15:04"
			if !fmt24 {
				layout = "3:04 PM"
			}
			if showSecs {
				if fmt24 {
					layout = "15:04:05"
				} else {
					layout = "3:04:05 PM"
				}
			}
			if s := t.Format(layout); timeText.Text != s {
				timeText.Text = s
				timeText.Refresh()
			}
			if dateText != nil {
				if s := t.Format("Mon 2 Jan"); dateText.Text != s {
					dateText.Text = s
					dateText.Refresh()
				}
			}
		}
		return box, nil, upd, false

	case model.WidgetIndicators:
		return p.buildIndicators(w, is, fs, ph, pv)

	case model.WidgetBattery:
		glyph := newBatteryGlyph(pal.Fg)
		pct := ui.Text(pal, "—", fs-0.4, ui.WeightMedium, pal.Fg)
		content := ui.Inset(container.NewCenter(ui.Row(5, glyph, pct)), pv+1, ph, pv+1, ph)
		var box *ui.TapBox
		box = ui.NewTapBox(pal, content, color.NRGBA{}, ui.WithAlpha(pal.Fg, 24), ui.WithAlpha(pal.Fg, 40), p.pillRadius(), nil)
		box.SetOnTap(func() {
			p.togglePopup("quick", popupSpec{
				key:    "quick",
				anchor: anchorSpec{kind: anchorWidget, obj: box, align: "right"},
				build:  p.buildQuickSettings,
			})
		})
		upd := func(s sysinfo.Snapshot) {
			applyBatteryGlyph(glyph, s, pal)
			txt := batteryText(s)
			if pct.Text != txt {
				pct.Text = txt
				pct.Refresh()
			}
		}
		return box, upd, nil, false

	case model.WidgetWiFi:
		img := ui.IconImage("wifi", pal.Fg, is)
		ssid := ui.Text(pal, "", fs-0.6, ui.WeightMedium, pal.Fg)
		var children []fyne.CanvasObject
		children = append(children, img)
		if w.Size == model.SizeWide {
			children = append(children, ssid)
		}
		content := ui.Inset(container.NewCenter(ui.Row(6, children...)), pv+1, ph, pv+1, ph)
		var box *ui.TapBox
		box = ui.NewTapBox(pal, content, color.NRGBA{}, ui.WithAlpha(pal.Fg, 24), ui.WithAlpha(pal.Fg, 40), p.pillRadius(), nil)
		box.SetOnTap(func() {
			p.togglePopup("quick", popupSpec{
				key:    "quick",
				anchor: anchorSpec{kind: anchorWidget, obj: box, align: "right"},
				build:  p.buildQuickSettings,
			})
		})
		upd := func(s sysinfo.Snapshot) {
			name, col := "wifi", pal.Fg
			if !s.WiFi.Supported || !s.WiFi.Connected {
				name, col = "wifi-off", pal.Secondary
			}
			setIcon(img, name, col, is)
			if ssid.Text != "" || s.WiFi.Connected {
				txt := s.WiFi.SSID
				if txt == "" {
					txt = "Not connected"
				}
				if ssid.Text != txt {
					ssid.Text = txt
					ssid.Refresh()
				}
			}
		}
		return box, upd, nil, false

	case model.WidgetVolume:
		img := ui.IconImage("volume", pal.Fg, is)
		pct := ui.Text(pal, "", fs-0.4, ui.WeightMedium, pal.Fg)
		children := []fyne.CanvasObject{img}
		if w.Size != model.SizeCompact {
			children = append(children, pct)
		}
		content := ui.Inset(container.NewCenter(ui.Row(5, children...)), pv+1, ph, pv+1, ph)
		var box *ui.TapBox
		box = ui.NewTapBox(pal, content, color.NRGBA{}, ui.WithAlpha(pal.Fg, 24), ui.WithAlpha(pal.Fg, 40), p.pillRadius(), nil)
		box.SetOnTap(func() {
			p.togglePopup("quick", popupSpec{
				key:    "quick",
				anchor: anchorSpec{kind: anchorWidget, obj: box, align: "right"},
				build:  p.buildQuickSettings,
			})
		})
		box.SetSecondaryTap(func(*fyne.PointEvent) { p.ctrl.SysInfo().ToggleMute() })
		upd := func(s sysinfo.Snapshot) {
			name, col := "volume", pal.Fg
			if !s.Volume.Supported || s.Volume.Muted || s.Volume.Level <= 0.001 {
				name, col = "volume-mute", pal.Secondary
			}
			setIcon(img, name, col, is)
			txt := "—"
			if s.Volume.Supported {
				txt = fmt.Sprintf("%.0f%%", s.Volume.Level*100)
			}
			if pct.Text != txt {
				pct.Text = txt
				pct.Refresh()
			}
		}
		return box, upd, nil, false

	case model.WidgetCPU, model.WidgetMemory:
		label := "CPU"
		if w.Type == model.WidgetMemory {
			label = "RAM"
		}
		mw := float32(52)
		switch w.Size {
		case model.SizeCompact:
			mw = 34
		case model.SizeWide:
			mw = 78
		}
		lab := ui.Text(pal, label, fs-1.3, ui.WeightSemiBold, pal.Secondary)
		meter := ui.NewMeter(pal, 5, pal.Accent)
		val := ui.Text(pal, "0%", fs-0.7, ui.WeightMedium, pal.Fg)
		val.Alignment = fyne.TextAlignTrailing
		valBox := ui.Fill(val, 36, 16)
		content := ui.Inset(ui.Row(7, lab, ui.Fill(meter, mw, 5), valBox), pv+1, ph/2, pv+1, ph/2)
		isMem := w.Type == model.WidgetMemory
		upd := func(s sysinfo.Snapshot) {
			pct := s.Resources.CPU
			if isMem {
				pct = s.Resources.Memory.Percent
			}
			v := float64(pct) / 100.0
			meter.SetValue(v)
			if pct >= 90 {
				meter.SetFillColor(pal.Danger)
			} else if pct >= 75 {
				meter.SetFillColor(pal.Warning)
			} else {
				meter.SetFillColor(pal.Accent)
			}
			txt := fmt.Sprintf("%.0f%%", pct)
			if val.Text != txt {
				val.Text = txt
				val.Refresh()
			}
		}
		return content, upd, nil, true

	case model.WidgetNetwork:
		downIcon := ui.IconImage("arrow-down", pal.Secondary, fs+1)
		upIcon := ui.IconImage("arrow-up", pal.Secondary, fs+1)
		downText := ui.Text(pal, "0 KB/s", fs-0.8, ui.WeightMedium, pal.Fg)
		upText := ui.Text(pal, "0 KB/s", fs-0.8, ui.WeightMedium, pal.Fg)
		downText.Alignment = fyne.TextAlignLeading
		upText.Alignment = fyne.TextAlignLeading
		content := ui.Inset(ui.Row(4, downIcon, ui.Fill(downText, 66, 16), ui.Gap(4, 0), upIcon, ui.Fill(upText, 66, 16)), pv+1, ph/2, pv+1, ph/2)
		upd := func(s sysinfo.Snapshot) {
			dt := formatRate(s.Resources.Network.RxBytesPerSec)
			ut := formatRate(s.Resources.Network.TxBytesPerSec)
			if downText.Text != dt {
				downText.Text = dt
				downText.Refresh()
			}
			if upText.Text != ut {
				upText.Text = ut
				upText.Refresh()
			}
		}
		return content, upd, nil, true

	case model.WidgetLabel:
		text := w.Get("text", "Focus")
		var objs []fyne.CanvasObject
		if w.GetBool("dot", true) {
			dot := canvas.NewCircle(pal.Accent)
			objs = append(objs, ui.Slot(dot, 7, 7))
		}
		objs = append(objs, ui.Text(pal, text, fs-0.2, ui.WeightMedium, pal.Secondary))
		return ui.Inset(ui.Row(6, objs...), 0, 6, 0, 6), nil, nil, false

	case model.WidgetSeparator:
		line := canvas.NewRectangle(ui.WithAlpha(pal.Fg, 44))
		line.SetMinSize(fyne.NewSize(1, 18))
		return ui.Pad(line, 3, 0), nil, nil, false

	case model.WidgetSpacer:
		width := float32(model.ClampInt(w.GetInt("width", 14), 0, 120))
		if width <= 0 {
			return nil, nil, nil, false
		}
		return ui.Gap(width, 1), nil, nil, false
	}
	return nil, nil, nil, false
}

func batteryText(s sysinfo.Snapshot) string {
	b := s.Battery
	if !b.Supported {
		return "—"
	}
	if b.NoBattery {
		return "AC"
	}
	return fmt.Sprintf("%d%%", b.Percent)
}

func applyBatteryGlyph(glyph *batteryGlyph, s sysinfo.Snapshot, pal ui.Palette) {
	b := s.Battery
	level := 1.0
	if b.HasLevel {
		level = b.Level
	}
	col := pal.Fg
	present := b.Present && !b.NoBattery
	if present && b.Charging {
		col = pal.Success
	} else if present && level <= 0.2 {
		col = pal.Danger
	}
	if !present {
		col = pal.Secondary
	}
	glyph.set(level, present && b.Charging, present, col)
}

func (p *Panel) buildIndicators(w model.WidgetConfig, is, fs, ph, pv float32) (fyne.CanvasObject, func(sysinfo.Snapshot), func(time.Time), bool) {
	pal := p.pal
	showWifi := w.GetBool("wifi", true)
	showVol := w.GetBool("volume", true)
	showBatt := w.GetBool("battery", true)
	showPct := w.GetBool("percent", true)

	var wifiImg, volImg *canvas.Image
	var batt *batteryGlyph
	var pctText *canvas.Text
	var objs []fyne.CanvasObject
	if showWifi {
		wifiImg = ui.IconImage("wifi", pal.Fg, is)
		objs = append(objs, wifiImg)
	}
	if showVol {
		volImg = ui.IconImage("volume", pal.Fg, is)
		objs = append(objs, volImg)
	}
	if showBatt {
		batt = newBatteryGlyph(pal.Fg)
	}
	if showBatt && showPct {
		pctText = ui.Text(pal, "—", fs-0.4, ui.WeightMedium, pal.Fg)
		objs = append(objs, ui.Row(5, batt, pctText))
	} else if showBatt {
		objs = append(objs, batt)
	}
	if len(objs) == 0 {
		img := ui.IconImage("sliders", pal.Fg, is)
		objs = append(objs, img)
	}
	content := ui.Inset(ui.Row(7, objs...), pv, ph, pv, ph)
	var box *ui.TapBox
	box = ui.NewTapBox(pal, content, color.NRGBA{}, ui.WithAlpha(pal.Fg, 24), ui.WithAlpha(pal.Fg, 40), 10, nil)
	box.SetOnTap(func() {
		p.togglePopup("quick", popupSpec{
			key:    "quick",
			anchor: anchorSpec{kind: anchorWidget, obj: box, align: "right"},
			build:  p.buildQuickSettings,
		})
	})
	upd := func(s sysinfo.Snapshot) {
		if wifiImg != nil {
			name, col := "wifi", pal.Fg
			if !s.WiFi.Supported || !s.WiFi.Connected {
				name, col = "wifi-off", pal.Secondary
			}
			setIcon(wifiImg, name, col, is)
		}
		if volImg != nil {
			name, col := "volume", pal.Fg
			if !s.Volume.Supported || s.Volume.Muted || s.Volume.Level <= 0.001 {
				name, col = "volume-mute", pal.Secondary
			}
			setIcon(volImg, name, col, is)
		}
		if batt != nil {
			applyBatteryGlyph(batt, s, pal)
		}
		if pctText != nil {
			txt := batteryText(s)
			if pctText.Text != txt {
				pctText.Text = txt
				pctText.Refresh()
			}
		}
	}
	return box, upd, nil, false
}

// buildPinned renders the row of pinned application icons.
func (p *Panel) buildPinned(w model.WidgetConfig) fyne.CanvasObject {
	pal := p.pal
	ids := p.ctrl.Pinned()
	showLabels := w.GetBool("showLabels", false)
	iconSize := float32(p.cfg.Appearance.IconSize)
	size := iconSize
	fs := float32(p.cfg.Appearance.FontSize)
	mgr := p.ctrl.Launcher()

	var items []fyne.CanvasObject
	for _, id := range ids {
		app, ok := mgr.Lookup(id)
		if !ok {
			continue
		}
		placeholder := p.appPlaceholder(app.Name, size)
		var nameText *canvas.Text
		if showLabels {
			nameText = ui.Text(pal, fitText(p.app.Driver(), pal, app.Name, fs-0.4, ui.WeightMedium, 150), fs-0.4, ui.WeightMedium, pal.Fg)
		}
		rowFor := func(iconObj fyne.CanvasObject) fyne.CanvasObject {
			if showLabels {
				return ui.Inset(ui.Row(7, ui.Slot(iconObj, size, size), nameText), 4, 8, 4, 5)
			}
			return ui.Inset(container.NewCenter(ui.Slot(iconObj, size, size)), 2, 3, 2, 3)
		}
		box := ui.NewTapBox(pal, rowFor(placeholder), color.NRGBA{}, ui.WithAlpha(pal.Fg, 26), ui.WithAlpha(pal.Fg, 42), p.pillRadius(), nil)
		box.SetOnTap(func() { p.launchApp(app) })
		box.SetSecondaryTap(func(*fyne.PointEvent) {
			cx, cy := platform.CursorPos()
			p.showAppMenu(app, cx, cy)
		})
		p.loadAppIcon(app, func(img image.Image) {
			box.SetContent(rowFor(ui.AppIcon(img, size, 6)))
		})
		items = append(items, box)
	}
	if len(items) == 0 {
		return ui.Gap(0, 0)
	}
	return ui.Row(2, items...)
}

// appPlaceholder draws a rounded monogram tile used until an icon loads.
func (p *Panel) appPlaceholder(name string, size float32) fyne.CanvasObject {
	h := fnv.New32a()
	_, _ = h.Write([]byte(strings.ToLower(name)))
	hue := float64(h.Sum32() % 360)
	r, g, b := hslToRGB(hue, 0.52, 0.50)
	bg := color.NRGBA{R: r, G: g, B: b, A: 255}
	letter := "?"
	for _, rn := range strings.TrimSpace(name) {
		letter = strings.ToUpper(string(rn))
		break
	}
	rect := canvas.NewRectangle(bg)
	rect.CornerRadius = size * 0.24
	txt := ui.Text(p.pal, letter, size*0.46, ui.WeightSemiBold, color.NRGBA{R: 255, G: 255, B: 255, A: 242})
	return container.NewStack(rect, container.NewCenter(txt))
}

func hslToRGB(h, s, l float64) (uint8, uint8, uint8) {
	h = math.Mod(h, 360)
	if h < 0 {
		h += 360
	}
	c := (1 - math.Abs(2*l-1)) * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := l - c/2
	var r, g, b float64
	switch {
	case h < 60:
		r, g, b = c, x, 0
	case h < 120:
		r, g, b = x, c, 0
	case h < 180:
		r, g, b = 0, c, x
	case h < 240:
		r, g, b = 0, x, c
	case h < 300:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	to8 := func(v float64) uint8 {
		v = (v + m) * 255
		if v < 0 {
			return 0
		}
		if v > 255 {
			return 255
		}
		return uint8(v + 0.5)
	}
	return to8(r), to8(g), to8(b)
}

// fitText trims text with an ellipsis so it fits within maxW DIPs.
func fitText(drv fyne.Driver, pal ui.Palette, s string, size float32, weight ui.FontWeight, maxW float32) string {
	if drv == nil || s == "" {
		return s
	}
	font := ui.FontFor(pal.Theme.FontFamily, weight)
	measure := func(v string) float32 {
		sz, _ := drv.RenderedTextSize(v, size, fyne.TextStyle{}, font)
		return sz.Width
	}
	if measure(s) <= maxW {
		return s
	}
	runes := []rune(s)
	for len(runes) > 1 {
		runes = runes[:len(runes)-1]
		cand := strings.TrimRight(string(runes), " ") + "…"
		if measure(cand) <= maxW {
			return cand
		}
	}
	return "…"
}

func formatRate(bps float64) string {
	if bps < 0 || math.IsNaN(bps) || math.IsInf(bps, 0) {
		bps = 0
	}
	switch {
	case bps >= 1024*1024*1024:
		return fmt.Sprintf("%.2f GB/s", bps/(1024*1024*1024))
	case bps >= 1024*1024:
		return fmt.Sprintf("%.1f MB/s", bps/(1024*1024))
	case bps >= 1024:
		return fmt.Sprintf("%.0f KB/s", bps/1024)
	default:
		return fmt.Sprintf("%.0f B/s", bps)
	}
}

// ---------------------------------------------------------------------------
// Battery glyph

type batteryGlyph struct {
	widget.BaseWidget
	color    color.NRGBA
	level    float64
	charging bool
	present  bool
	root     *fyne.Container
	frame    *canvas.Rectangle
	fill     *canvas.Rectangle
	capRect  *canvas.Rectangle
	bolt     *canvas.Image
}

func newBatteryGlyph(col color.NRGBA) *batteryGlyph {
	frame := canvas.NewRectangle(color.NRGBA{})
	frame.StrokeWidth = 1.4
	frame.StrokeColor = col
	frame.CornerRadius = 3.4
	fill := canvas.NewRectangle(col)
	fill.CornerRadius = 1.6
	capRect := canvas.NewRectangle(ui.WithAlpha(col, 190))
	capRect.CornerRadius = 1.2
	bolt := ui.IconImage("bolt", color.NRGBA{R: 255, G: 255, B: 255, A: 245}, 9.5)
	bolt.Hide()
	g := &batteryGlyph{
		color: col, level: 1, present: true,
		frame: frame, fill: fill, capRect: capRect, bolt: bolt,
	}
	g.root = container.New(batteryLayout{g}, frame, fill, capRect, bolt)
	g.ExtendBaseWidget(g)
	g.relayout()
	return g
}

type batteryLayout struct{ g *batteryGlyph }

func (l batteryLayout) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(26.5, 14) }

func (l batteryLayout) Layout([]fyne.CanvasObject, fyne.Size) { l.g.relayout() }

func (g *batteryGlyph) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(g.root)
}

func (g *batteryGlyph) set(level float64, charging, present bool, col color.NRGBA) {
	if level < 0 {
		level = 0
	}
	if level > 1 {
		level = 1
	}
	if g.level == level && g.charging == charging && g.present == present && g.color == col {
		return
	}
	g.level, g.charging, g.present, g.color = level, charging, present, col
	g.relayout()
	g.Refresh()
}

func (g *batteryGlyph) relayout() {
	frame, fill, capRect, bolt := g.frame, g.fill, g.capRect, g.bolt
	frame.Move(fyne.NewPos(0.7, 1.5))
	frame.Resize(fyne.NewSize(21.8, 11))
	frame.StrokeColor = g.color
	frame.Refresh()
	capRect.Move(fyne.NewPos(23.3, 4.6))
	capRect.Resize(fyne.NewSize(2.6, 4.8))
	capRect.FillColor = ui.WithAlpha(g.color, 200)
	capRect.Refresh()
	const innerX, innerY, innerH, innerMaxW = float32(2.7), float32(3.5), float32(7), float32(17.8)
	w := float32(g.level) * innerMaxW
	if w > 0 && w < 2.2 {
		w = 2.2
	}
	fill.Move(fyne.NewPos(innerX, innerY))
	if w <= 0 {
		fill.Hide()
	} else {
		fill.Show()
		fill.Resize(fyne.NewSize(w, innerH))
	}
	fill.FillColor = g.color
	fill.Refresh()
	if g.charging && g.present {
		bolt.Show()
	} else {
		bolt.Hide()
	}
	bolt.Move(fyne.NewPos(6.6, 2.1))
	bolt.Resize(fyne.NewSize(9.6, 9.6))
}
