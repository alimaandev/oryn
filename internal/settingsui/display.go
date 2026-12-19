package settingsui

import (
	"fmt"
	"math"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"focusflow/internal/model"
	"focusflow/internal/platform"
	"focusflow/internal/sysinfo"
	"focusflow/internal/ui"
)

func pageDisplay(s *Settings, pal ui.Palette) page {
	cfg := s.cfg
	w := bodyW

	mons := platform.EnumerateMonitors()
	eff := platform.SelectMonitor(mons, cfg.Panel.Monitor)
	var monRows []fyne.CanvasObject
	for _, m := range mons {
		m := m
		selected := m.Device == eff.Device
		iconCol := pal.Secondary
		if selected {
			iconCol = pal.Accent
		}
		detail := fmt.Sprintf("%d × %d · %.0f%% scaling · %d DPI", m.Width, m.Height, m.Scale*100, m.DPI)
		if len(mons) > 1 {
			detail += fmt.Sprintf(" · desktop origin %d, %d", m.X, m.Y)
		}
		left := ui.Row(11, ui.IconImage("monitor", iconCol, 18),
			ui.Col(2, ui.Text(pal, m.Label, 13.2, ui.WeightMedium, pal.Fg), ui.Text(pal, detail, 11.5, ui.WeightRegular, pal.Secondary)))
		var right fyne.CanvasObject
		if selected {
			right = ui.Row(5, ui.Text(pal, "Panel lives here", 11.8, ui.WeightSemiBold, pal.Accent), ui.IconImage("check", pal.Accent, 14))
		} else {
			right = ui.Button(pal, "Use for Panel", "", ui.ButtonSecondary, ui.ButtonSmall, func() {
				key := m.Device
				if m.Primary {
					key = "primary"
				}
				s.host.ApplyConfig(func(c *model.Config) { c.Panel.Monitor = key })
				s.Rebuild()
			})
		}
		monRows = append(monRows, ui.Inset(ui.Fill(ui.Between(left, right), w-32, 0), 10, 16, 10, 16))
	}
	monCard := card(pal, w, monRows...)
	monNote := noteCard(pal, w, "info", "The panel is a single bar. Choose which connected display hosts it; FocusFlow remembers the choice even if monitors are rearranged later.")

	// --- Brightness -------------------------------------------------------
	sn := s.host.SysInfo().Snapshot()
	var brightObj fyne.CanvasObject
	if sn.Brightness.Supported {
		const ctlW = float32(250)
		val := ui.Text(pal, fmt.Sprintf("%d%%", sn.Brightness.Level), 12.3, ui.WeightSemiBold, pal.Secondary)
		val.Alignment = fyne.TextAlignTrailing
		sl := widget.NewSlider(0, 100)
		sl.Step = 1
		sl.Value = float64(sn.Brightness.Level)
		holdUntil := time.Now()
		sl.OnChanged = func(v float64) {
			n := int(v + 0.5)
			val.Text = fmt.Sprintf("%d%%", n)
			val.Refresh()
			holdUntil = time.Now().Add(700 * time.Millisecond)
			s.host.SysInfo().SetBrightness(n)
		}
		unsub := s.host.SysInfo().Subscribe(func(next sysinfo.Snapshot) {
			fyne.Do(func() {
				if !s.shown || s.win == nil || !s.built {
					return
				}
				b := next.Brightness
				if !b.Supported {
					s.Rebuild()
					return
				}
				if time.Now().Before(holdUntil) {
					return
				}
				if math.Abs(sl.Value-float64(b.Level)) >= 0.6 {
					sl.Value = float64(b.Level)
					sl.Refresh()
				}
				txt := fmt.Sprintf("%d%%", b.Level)
				if val.Text != txt {
					val.Text = txt
					val.Refresh()
				}
			})
		})
		s.addCleanup(unsub)
		ctl := ui.Col(2, ui.Fill(val, ctlW, 16), ui.Fill(container.NewThemeOverride(sl, ui.NewAppTheme(pal).AccentSlider()), ctlW, 0))
		brightObj = card(pal, w, rowControl(pal, w, "Display brightness", "Adjusts the built-in panel through Windows WMI. External monitors are usually not exposed.", ctlW, ctl))
	} else {
		openBtn := ui.Button(pal, "Open Display Settings", "external", ui.ButtonSecondary, ui.ButtonMedium, func() {
			_ = platform.OpenSettingsPage("display")
		})
		brightObj = ui.Col(8,
			noteCard(pal, w, "info", "Brightness control is not available on this display. Windows only exposes brightness for some built-in laptop panels; external monitors usually need their own buttons or the monitor's software."),
			ui.Row(1, layout.NewSpacer(), openBtn),
		)
	}

	// --- Windows display settings -----------------------------------------
	openDisplay := ui.Button(pal, "Display Settings", "external", ui.ButtonSecondary, ui.ButtonSmall, func() {
		_ = platform.OpenSettingsPage("display")
	})
	openNight := ui.Button(pal, "Night Light", "moon", ui.ButtonSecondary, ui.ButtonSmall, func() {
		_ = platform.OpenSettingsPage("nightlight")
	})
	winCard := card(pal, w,
		row(pal, w, "Resolution, scaling, HDR & arrangement",
			"These are owned by Windows. Changes made there show up here the next time you open this tab.",
			ui.Row(8, openDisplay, openNight)),
	)

	body := ui.Col(20,
		section(pal, "Panel Display", ui.Col(8, monCard, monNote)),
		section(pal, "Brightness", brightObj),
		section(pal, "Windows Display Settings", winCard),
		ui.Gap(1, 6),
	)
	return page{
		title:    "Display",
		subtitle: "Choose the panel's monitor and control display brightness",
		body:     body,
	}
}
