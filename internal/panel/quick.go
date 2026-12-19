package panel

import (
	"fmt"
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"focusflow/internal/platform"
	"focusflow/internal/sysinfo"
	"focusflow/internal/ui"
)

const quickWidth = float32(360)

type powerAction struct {
	id      string
	label   string
	icon    string
	tint    color.NRGBA
	confirm string // confirmation button label
	title   string
	body    string
	run     func() error
}

type quickUI struct {
	p     *Panel
	ps    *popupState
	pal   ui.Palette
	width float32

	wifiIcon  *canvas.Image
	wifiSub   *canvas.Text
	wifiPct   *canvas.Text
	volBtn    *ui.TapBox
	volSlider *widget.Slider
	volPct    *canvas.Text
	volNote   *canvas.Text
	volHold   time.Time
	volGen    int
	volTimer  *time.Timer
	volLast   float64

	brightSlot    *fyne.Container
	brightState   int // -1 unknown, 0 unsupported, 1 supported
	brightSlider  *widget.Slider
	brightPct     *canvas.Text
	brightHold    time.Time
	brightGen     int
	brightTimer   *time.Timer
	brightLast    int
	brightNote    *canvas.Text

	cpuVal  *canvas.Text
	ramVal  *canvas.Text
	netIn   *canvas.Text
	netOut  *canvas.Text
	cpuMeter *ui.Meter
	ramMeter *ui.Meter

	unsub func()
}

func tintFor(pal ui.Palette, hexDark, hexLight string) color.NRGBA {
	if pal.Dark {
		return ui.Color(hexDark)
	}
	return ui.Color(hexLight)
}

func (qs *quickUI) actions() []powerAction {
	pal := qs.pal
	return []powerAction{
		{
			id: "lock", label: "Lock", icon: "lock", tint: pal.Accent,
			run: func() error { return platform.LockWorkStation() },
		},
		{
			id: "sleep", label: "Sleep", icon: "moon", tint: tintFor(pal, "#A78BFA", "#7C5CE0"),
			title: "Put this PC to sleep?", confirm: "Sleep",
			body: "Open apps and files stay where they are. Press the power button or a key to wake the PC.",
			run:  func() error { return platform.SleepSystem() },
		},
		{
			id: "signout", label: "Sign out", icon: "logout", tint: pal.Warning,
			title: "Sign out of Windows?", confirm: "Sign Out",
			body: "All apps will be closed. Make sure your work is saved before you continue.",
			run:  func() error { return platform.SignOut() },
		},
		{
			id: "restart", label: "Restart", icon: "restart", tint: tintFor(pal, "#FF9F0A", "#C26400"),
			title: "Restart this PC?", confirm: "Restart",
			body: "Windows will close all apps and restart the PC. Save your work before continuing.",
			run:  func() error { return platform.RestartWindows() },
		},
		{
			id: "shutdown", label: "Shut down", icon: "power", tint: pal.Danger,
			title: "Shut down this PC?", confirm: "Shut Down",
			body: "Windows will close all apps and turn off the PC. Save your work before continuing.",
			run:  func() error { return platform.ShutdownWindows() },
		},
	}
}

func (p *Panel) buildQuickSettings(ps *popupState) fyne.CanvasObject {
	pal := ps.pal
	w := quickWidth
	qs := &quickUI{p: p, ps: ps, pal: pal, width: w, brightState: -2}

	// --- Header -----------------------------------------------------------
	title := ui.Text(pal, "Quick Settings", 15.5, ui.WeightSemiBold, pal.Fg)

	// --- Wi-Fi card -------------------------------------------------------
	qs.wifiIcon = ui.IconImage("wifi", pal.Accent, 20)
	wifiTitle := ui.Text(pal, "Wi-Fi", 12.2, ui.WeightMedium, pal.Secondary)
	qs.wifiSub = ui.Text(pal, "Checking…", 13.8, ui.WeightSemiBold, pal.Fg)
	qs.wifiPct = ui.Text(pal, "", 12.6, ui.WeightSemiBold, pal.Accent)
	qs.wifiPct.Alignment = fyne.TextAlignTrailing
	chev := ui.IconImage("chevron-right", pal.Tertiary, 14)
	cardInner := w - 28
	wifiRow := ui.Row(12, qs.wifiIcon, ui.Col(1, wifiTitle, qs.wifiSub), ui.Fill(qs.wifiPct, 40, 16), chev)
	wifiBox := ui.NewTapBox(pal, ui.Fill(ui.Inset(wifiRow, 12, 14, 12, 14), cardInner, 0), pal.Card, pal.CardHover, pal.CardActive, 14, nil)
	wifiBox.SetOnTap(func() {
		p.closePopup(false)
		if err := platform.LaunchCommand("ms-availablenetworks:", "", ""); err != nil {
			_ = platform.OpenSettingsPage("network-wifi")
		}
	})

	// --- Volume card ------------------------------------------------------
	qs.volBtn = ui.NewTapBox(pal, ui.Inset(container.NewCenter(ui.IconImage("volume", pal.Fg, 17)), 6, 6, 6, 6), ui.WithAlpha(pal.Fg, 18), ui.WithAlpha(pal.Fg, 30), ui.WithAlpha(pal.Fg, 42), 9, func() {
		p.ctrl.SysInfo().ToggleMute()
	})
	volTitle := ui.Text(pal, "Volume", 12.2, ui.WeightMedium, pal.Secondary)
	qs.volPct = ui.Text(pal, "—", 12.2, ui.WeightSemiBold, pal.Secondary)
	qs.volPct.Alignment = fyne.TextAlignTrailing
	qs.volSlider = widget.NewSlider(0, 100)
	qs.volSlider.Step = 1
	qs.volSlider.Value = 0
	qs.volSlider.OnChanged = func(v float64) {
		qs.volHold = time.Now().Add(450 * time.Millisecond)
		qs.volLast = v
		qs.volPct.Text = fmt.Sprintf("%.0f%%", v)
		qs.volPct.Refresh()
		qs.scheduleVolume(v)
	}
	qs.volSlider.OnChangeEnded = func(v float64) {
		qs.volHold = time.Now().Add(250 * time.Millisecond)
		qs.flushVolume(v)
	}
	volSliderTheme := container.NewThemeOverride(qs.volSlider, ui.NewAppTheme(pal).AccentSlider())
	volColW := cardInner - 12 - 30
	qs.volNote = ui.Text(pal, "No audio output device was found.", 11.6, ui.WeightRegular, pal.Secondary)
	qs.volNote.Hide()
	volCol := ui.Col(2, ui.Between(volTitle, qs.volPct), ui.Fill(volSliderTheme, volColW, 0), qs.volNote)
	volCard := ui.Surface(pal, pal.Card, pal.BorderSoft, 1, 14, 12, 10, ui.Row(12, qs.volBtn, ui.Fill(volCol, volColW, 0)))

	// --- Brightness (built dynamically once the reading is known) ---------
	qs.brightSlot = container.NewStack(ui.Gap(0, 0))

	// --- Stats card -------------------------------------------------------
	capCol := func(label string) *canvas.Text {
		return ui.Text(pal, label, 11.2, ui.WeightSemiBold, pal.Secondary)
	}
	qs.cpuVal = ui.Text(pal, "—", 16, ui.WeightSemiBold, pal.Fg)
	qs.ramVal = ui.Text(pal, "—", 16, ui.WeightSemiBold, pal.Fg)
	qs.netIn = ui.Text(pal, "—", 13.2, ui.WeightSemiBold, pal.Fg)
	qs.netOut = ui.Text(pal, "↓ 0 B/s", 11.4, ui.WeightRegular, pal.Secondary)
	qs.cpuMeter = ui.NewMeter(pal, 4, pal.Accent)
	qs.ramMeter = ui.NewMeter(pal, 4, pal.Accent)
	statW := (cardInner - 20 - 2) / 3
	cpuCol := ui.Col(3, capCol("CPU"), qs.cpuVal, ui.Fill(qs.cpuMeter, statW, 4))
	ramCol := ui.Col(3, capCol("Memory"), qs.ramVal, ui.Fill(qs.ramMeter, statW, 4))
	netCol := ui.Col(2, capCol("Network"), qs.netIn, qs.netOut)
	statsRow := ui.Row(10,
		ui.Fill(cpuCol, statW, 0),
		ui.Fill(ui.Divider(pal, true, 40), 1, 40),
		ui.Fill(ramCol, statW, 0),
		ui.Fill(ui.Divider(pal, true, 40), 1, 40),
		ui.Fill(netCol, statW, 0),
	)
	statsCard := ui.Surface(pal, pal.Card, pal.BorderSoft, 1, 14, 12, 12, statsRow)

	// --- Power tiles ------------------------------------------------------
	acts := qs.actions()
	tileW := (w - 4*6) / 5
	tiles := make([]fyne.CanvasObject, 0, len(acts))
	for _, act := range acts {
		act := act
		circle := canvas.NewCircle(ui.Mix(pal.Card, act.tint, 0.26))
		iconStack := container.NewStack(ui.Slot(circle, 34, 34), container.NewCenter(ui.IconImage(act.icon, act.tint, 17)))
		label := ui.Text(pal, act.label, 11.3, ui.WeightMedium, pal.Fg)
		inner := ui.Fill(ui.Inset(ui.Col(6, container.NewCenter(iconStack), container.NewCenter(label)), 8, 6, 8, 6), tileW, 74)
		box := ui.NewTapBox(pal, inner, pal.Card, pal.CardHover, pal.CardActive, 13, func() { qs.doPower(act) })
		tiles = append(tiles, box)
	}
	powerRow := ui.Row(6, tiles...)

	content := ui.Col(10, title, wifiBox, volCard, qs.brightSlot, statsCard, powerRow)

	// Initial paint from the latest snapshot, then live updates.
	qs.apply(p.ctrl.SysInfo().Snapshot())
	qs.unsub = p.ctrl.SysInfo().Subscribe(func(sn sysinfo.Snapshot) {
		fyne.Do(func() {
			if ps.closed {
				return
			}
			qs.apply(sn)
		})
	})
	ps.onClose(func() {
		if qs.unsub != nil {
			qs.unsub()
			qs.unsub = nil
		}
		if qs.volTimer != nil {
			qs.volTimer.Stop()
		}
		if qs.brightTimer != nil {
			qs.brightTimer.Stop()
		}
		p.ctrl.SysInfo().SetFastSource("popup", false)
	})
	p.ctrl.SysInfo().SetFastSource("popup", true)

	ps.width = w
	return content
}

func (qs *quickUI) scheduleVolume(v float64) {
	qs.volGen++
	gen := qs.volGen
	if qs.volTimer != nil {
		qs.volTimer.Stop()
	}
	qs.volTimer = time.AfterFunc(55*time.Millisecond, func() {
		fyne.Do(func() {
			if qs.ps.closed || qs.volGen != gen {
				return
			}
			qs.p.ctrl.SysInfo().SetVolume(qs.volLast / 100)
		})
	})
}

func (qs *quickUI) flushVolume(v float64) {
	qs.volGen++
	if qs.volTimer != nil {
		qs.volTimer.Stop()
		qs.volTimer = nil
	}
	qs.p.ctrl.SysInfo().SetVolume(v / 100)
}

func (qs *quickUI) scheduleBrightness(level int) {
	qs.brightGen++
	gen := qs.brightGen
	if qs.brightTimer != nil {
		qs.brightTimer.Stop()
	}
	qs.brightTimer = time.AfterFunc(70*time.Millisecond, func() {
		fyne.Do(func() {
			if qs.ps.closed || qs.brightGen != gen {
				return
			}
			qs.p.ctrl.SysInfo().SetBrightness(qs.brightLast)
		})
	})
}

func (qs *quickUI) flushBrightness(level int) {
	qs.brightGen++
	if qs.brightTimer != nil {
		qs.brightTimer.Stop()
		qs.brightTimer = nil
	}
	qs.p.ctrl.SysInfo().SetBrightness(level)
}

func (qs *quickUI) doPower(act powerAction) {
	p := qs.p
	confirm := p.ctrl.Config().General.ConfirmPower && act.id != "lock"
	if confirm {
		p.showPowerConfirm(act)
		return
	}
	p.closePopup(false)
	if err := act.run(); err != nil {
		p.showErrorToast("Couldn't " + actionVerb(act.id) + ": " + err.Error())
	}
}

func actionVerb(id string) string {
	switch id {
	case "lock":
		return "lock the PC"
	case "sleep":
		return "sleep"
	case "signout":
		return "sign out"
	case "restart":
		return "restart"
	case "shutdown":
		return "shut down"
	}
	return id
}

func (p *Panel) showErrorToast(msg string) {
	if p.closed {
		return
	}
	if len(msg) > 120 {
		msg = msg[:119] + "…"
	}
	cx, cy := platform.CursorPos()
	p.showMenuAt(cx, cy, []menuItem{
		{label: msg, icon: "info", disabled: true},
		{divider: true},
		{label: "Dismiss"},
	})
}

func (p *Panel) showPowerConfirm(act powerAction) {
	danger := act.id == "signout" || act.id == "restart" || act.id == "shutdown"
	p.openPopup(popupSpec{
		key:    "confirm",
		anchor: anchorSpec{kind: anchorCenter},
		build: func(ps *popupState) fyne.CanvasObject {
			pal := ps.pal
			const w = float32(380)
			circle := canvas.NewCircle(ui.Mix(pal.Popup, act.tint, 0.22))
			icon := container.NewStack(ui.Slot(circle, 52, 52), container.NewCenter(ui.IconImage(act.icon, act.tint, 25)))
			title := ui.Text(pal, act.title, 17, ui.WeightSemiBold, pal.Fg)
			body := container.NewCenter(ui.WrappedText(pal, act.body, 12.8, ui.WeightRegular, pal.Secondary, w-56))
			cancel := ui.Button(pal, "Cancel", "", ui.ButtonSecondary, ui.ButtonMedium, func() { p.closePopup(true) })
			confirmStyle := ui.ButtonDangerSolid
			if !danger {
				confirmStyle = ui.ButtonPrimary
			}
			confirmBtn := ui.Button(pal, act.confirm, "", confirmStyle, ui.ButtonMedium, func() {
				p.closePopup(false)
				if err := act.run(); err != nil {
					p.showErrorToast("Couldn't " + actionVerb(act.id) + ": " + err.Error())
				}
			})
			half := (w - 10) / 2
			btnRow := ui.Row(10,
				ui.Fill(cancel, half, cancel.MinSize().Height),
				ui.Fill(confirmBtn, half, confirmBtn.MinSize().Height),
			)
			col := ui.Col(14,
				container.NewCenter(icon),
				container.NewCenter(title),
				body,
				ui.Gap(2, 2),
				btnRow,
			)
			ps.size(w, col.MinSize().Height)
			return ui.Inset(col, 8, 6, 6, 6)
		},
	})
}

// apply reflects a new system snapshot in the quick settings popup.
func (qs *quickUI) apply(sn sysinfo.Snapshot) {
	pal := qs.pal

	// Wi-Fi
	{
		wf := sn.WiFi
		name, col := "wifi-off", pal.Secondary
		sub := "Not connected"
		pct := ""
		switch {
		case !wf.Supported:
			sub = "No wireless adapter found"
		case wf.Connected:
			name, col = "wifi", pal.Accent
			sub = wf.SSID
			if sub == "" {
				sub = "Connected"
			}
			pct = fmt.Sprintf("%d%%", wf.Signal)
		}
		sub = fitText(fyne.CurrentApp().Driver(), pal, sub, 13.8, ui.WeightSemiBold, 200)
		qs.wifiIcon.Resource = ui.Icon(name, col, 20)
		qs.wifiIcon.Refresh()
		if qs.wifiSub.Text != sub {
			qs.wifiSub.Text = sub
			qs.wifiSub.Refresh()
		}
		if qs.wifiPct != nil && qs.wifiPct.Text != pct {
			qs.wifiPct.Text = pct
			qs.wifiPct.Refresh()
		}
	}

	// Volume
	{
		v := sn.Volume
		supported := v.Supported
		if supported {
			qs.volSlider.Enable()
		} else {
			qs.volSlider.Disable()
		}
		qs.volBtn.SetDisabled(!supported)
		if qs.volNote.Visible() == supported {
			if supported {
				qs.volNote.Hide()
			} else {
				qs.volNote.Show()
			}
		}
		iconName := "volume"
		if !supported || v.Muted || v.Level <= 0.001 {
			iconName = "volume-mute"
		}
		if !supported {
			iconName = "volume-mute"
		}
		qs.volBtn.SetContent(ui.Inset(container.NewCenter(ui.IconImage(iconName, pal.Fg, 17)), 6, 6, 6, 6))
		pct := "—"
		if supported {
			pct = fmt.Sprintf("%.0f%%", v.Level*100)
			if time.Now().After(qs.volHold) {
				lvl := v.Level * 100
				if supported && (qs.volSlider.Value < lvl-0.6 || qs.volSlider.Value > lvl+0.6) {
					qs.volSlider.Value = lvl
					qs.volSlider.Refresh()
				}
			}
		}
		if qs.volPct.Text != pct {
			qs.volPct.Text = pct
			qs.volPct.Refresh()
		}
	}

	// Brightness
	{
		b := sn.Brightness
		if b.Supported {
			if qs.brightState != 1 {
				qs.brightState = 1
				qs.buildBrightnessSlider()
				qs.ps.fitHeight()
			}
			if qs.brightSlider != nil {
				pct := fmt.Sprintf("%d%%", b.Level)
				if qs.brightPct != nil && qs.brightPct.Text != pct {
					qs.brightPct.Text = pct
					qs.brightPct.Refresh()
				}
				if time.Now().After(qs.brightHold) {
					if qs.brightSlider.Value < float64(b.Level)-0.6 || qs.brightSlider.Value > float64(b.Level)+0.6 {
						qs.brightSlider.Value = float64(b.Level)
						qs.brightSlider.Refresh()
					}
				}
			}
		} else if qs.brightState != 0 {
			qs.brightState = 0
			qs.buildBrightnessUnsupported()
			qs.ps.fitHeight()
		}
	}

	// Resources
	{
		res := sn.Resources
		cpu := res.CPU
		if cpu < 0 {
			cpu = 0
		}
		ram := res.Memory.Percent
		if res.Memory.TotalBytes > 0 {
			qs.setText(qs.cpuVal, fmt.Sprintf("%.0f%%", cpu))
			qs.cpuMeter.SetValue(cpu / 100)
			qs.setText(qs.ramVal, fmt.Sprintf("%.0f%%", ram))
			qs.ramMeter.SetValue(ram / 100)
			qs.setText(qs.netIn, formatRate(res.Network.RxBytesPerSec))
			qs.setText(qs.netOut, "↑ "+formatRate(res.Network.TxBytesPerSec))
		}
	}
}

func (qs *quickUI) setText(t *canvas.Text, s string) {
	if t == nil || t.Text == s {
		return
	}
	t.Text = s
	t.Refresh()
}

func (qs *quickUI) buildBrightnessSlider() {
	pal := qs.pal
	w := qs.width
	cardInner := w - 28
	icon := ui.IconImage("sun", pal.Fg, 18)
	qs.brightPct = ui.Text(pal, "—", 12.2, ui.WeightSemiBold, pal.Secondary)
	qs.brightPct.Alignment = fyne.TextAlignTrailing
	title := ui.Text(pal, "Brightness", 12.2, ui.WeightMedium, pal.Secondary)
	qs.brightSlider = widget.NewSlider(0, 100)
	qs.brightSlider.Step = 1
	qs.brightSlider.Value = float64(qs.p.ctrl.SysInfo().Snapshot().Brightness.Level)
	qs.brightSlider.OnChanged = func(v float64) {
		qs.brightHold = time.Now().Add(600 * time.Millisecond)
		qs.brightLast = int(v + 0.5)
		qs.brightPct.Text = fmt.Sprintf("%d%%", qs.brightLast)
		qs.brightPct.Refresh()
		qs.scheduleBrightness(qs.brightLast)
	}
	qs.brightSlider.OnChangeEnded = func(v float64) {
		qs.brightHold = time.Now().Add(350 * time.Millisecond)
		qs.brightLast = int(v + 0.5)
		qs.flushBrightness(qs.brightLast)
	}
	sliderTheme := container.NewThemeOverride(qs.brightSlider, ui.NewAppTheme(pal).AccentSlider())
	colW := cardInner - 12 - 18
	col := ui.Col(2, ui.Between(title, qs.brightPct), ui.Fill(sliderTheme, colW, 0))
	card := ui.Surface(pal, pal.Card, pal.BorderSoft, 1, 14, 12, 10, ui.Row(12, icon, ui.Fill(col, colW, 0)))
	qs.brightSlot.Objects = []fyne.CanvasObject{card}
	qs.brightSlot.Refresh()
}

func (qs *quickUI) buildBrightnessUnsupported() {
	pal := qs.pal
	w := qs.width
	cardInner := w - 28
	icon := ui.IconImage("sun", pal.Secondary, 18)
	title := ui.Text(pal, "Brightness", 12.6, ui.WeightSemiBold, pal.Fg)
	note := ui.WrappedText(pal, "Not available on this display. Windows only exposes brightness for some built-in panels — use your monitor's buttons or Windows display settings.", 11.4, ui.WeightRegular, pal.Secondary, cardInner-24-30-18)
	open := ui.IconButton(pal, "external", 15, ui.ButtonSecondary, func() {
		qs.p.closePopup(false)
		_ = platform.OpenSettingsPage("display")
	})
	colW := cardInner - 12 - 18
	col := ui.Col(2, title, note)
	card := ui.Surface(pal, pal.Card, pal.BorderSoft, 1, 14, 12, 10, ui.Row(12, icon, ui.Fill(col, colW, 0), open))
	qs.brightSlot.Objects = []fyne.CanvasObject{card}
	qs.brightSlot.Refresh()
}
