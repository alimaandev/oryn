package settingsui

import (
	"fmt"
	"image/color"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"focusflow/internal/model"
	"focusflow/internal/ui"
)

// fitText shortens s with an ellipsis so it fits within maxW DIPs.
func fitText(drv fyne.Driver, pal ui.Palette, s string, size float32, weight ui.FontWeight, maxW float32) string {
	if drv == nil || maxW <= 0 {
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
	lo, hi := 0, len(runes)
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if measure(string(runes[:mid])+"…") <= maxW {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	if lo <= 0 {
		return "…"
	}
	return strings.TrimRight(string(runes[:lo]), " ") + "…"
}

type themeCardInfo struct {
	id     string
	name   string
	desc   string
	bg     string
	fg     string
	accent string
}

func pageAppearance(s *Settings, pal ui.Palette) page {
	cfg := s.cfg
	w := bodyW
	rt := model.ResolveTheme(cfg.Appearance)

	// --- Theme picker -----------------------------------------------------
	const cardGap = float32(10)
	cardW := (w - 4*cardGap) / 5
	prevW := cardW - 20
	cards := make([]themeCardInfo, 0, len(model.ThemePresets)+1)
	for _, p := range model.ThemePresets {
		cards = append(cards, themeCardInfo{id: p.ID, name: p.Name, desc: p.Description, bg: p.Background, fg: p.Foreground, accent: p.Accent})
	}
	cards = append(cards, themeCardInfo{id: "custom", name: "Custom", desc: "Your colours", bg: rt.Background, fg: rt.Foreground, accent: rt.Accent})

	cardObjs := make([]fyne.CanvasObject, 0, len(cards))
	drv := fyne.CurrentApp().Driver()
	for _, ci := range cards {
		ci := ci
		selected := cfg.Appearance.Theme == ci.id
		bgCol := ui.Color(ci.bg)
		fgCol := ui.Color(ci.fg)
		accentCol := ui.Color(ci.accent)

		prevBg := canvas.NewRectangle(bgCol)
		prevBg.CornerRadius = 9
		prevBg.StrokeColor = ui.WithAlpha(fgCol, 44)
		prevBg.StrokeWidth = 1
		bar1 := canvas.NewRectangle(ui.WithAlpha(fgCol, 220))
		bar1.CornerRadius = 1.5
		bar2 := canvas.NewRectangle(ui.WithAlpha(fgCol, 110))
		bar2.CornerRadius = 1.5
		dot := canvas.NewCircle(accentCol)
		pillContent := ui.Row(4, ui.Slot(dot, 6, 6), ui.Slot(bar1, 16, 3), ui.Slot(bar2, 9, 3))
		pillBg := ui.Mix(bgCol, fgCol, 0.14)
		pill := ui.Surface(pal, pillBg, color.NRGBA{}, 0, 6, 6, 4, pillContent)
		preview := container.NewStack(ui.Fill(prevBg, prevW, 62), container.NewCenter(pill))

		nameText := ui.Text(pal, fitText(drv, pal, ci.name, 12.6, ui.WeightSemiBold, prevW-20), 12.6, ui.WeightSemiBold, pal.Fg)
		var check fyne.CanvasObject
		if selected {
			check = ui.IconImage("check", pal.Accent, 13)
		} else {
			check = ui.Gap(0, 0)
		}
		titleRow := ui.Row(4, nameText, layout.NewSpacer(), check)
		descText := ui.Text(pal, fitText(drv, pal, ci.desc, 10.8, ui.WeightRegular, prevW), 10.8, ui.WeightRegular, pal.Secondary)

		inner := ui.Col(3, ui.Fill(preview, prevW, 62), ui.Fill(titleRow, prevW, 0), ui.Fill(descText, prevW, 14))
		content := ui.Inset(inner, 9, 10, 10, 10)

		normal, hover, pressed := pal.Card, pal.CardHover, pal.CardActive
		if selected {
			normal = ui.Mix(pal.Card, pal.Accent, 0.14)
			hover = ui.Mix(pal.Card, pal.Accent, 0.20)
			pressed = ui.Mix(pal.Card, pal.Accent, 0.24)
		}
		id := ci.id
		box := ui.NewTapBox(pal, content, normal, hover, pressed, 13, func() {
			s.host.ApplyConfig(func(c *model.Config) { model.ApplyThemePreset(c, id) })
			s.draft = shortcutDraft{}
			s.Rebuild()
		})
		border := canvas.NewRectangle(color.NRGBA{})
		border.CornerRadius = 13
		border.StrokeWidth = 1
		border.StrokeColor = pal.BorderSoft
		if selected {
			border.StrokeColor = pal.Accent
			border.StrokeWidth = 1.8
		}
		holder := container.NewStack(ui.Fill(box, cardW, 0), border)
		cardObjs = append(cardObjs, holder)
	}
	themeRow := ui.Fill(ui.Row(cardGap, cardObjs...), w, 0)

	// --- Accent colour ----------------------------------------------------
	accentSwatches := swatchRow(pal, model.AccentSwatches, cfg.Appearance.Accent, func(h string) {
		s.host.ApplyConfig(func(c *model.Config) { c.Appearance.Accent = h })
		s.Rebuild()
	})
	accentEntry := widget.NewEntry()
	accentEntry.PlaceHolder = "#0A84FF"
	accentEntry.Text = cfg.Appearance.Accent
	errText := ui.Text(pal, "", 11.1, ui.WeightMedium, pal.Danger)
	errText.Alignment = fyne.TextAlignTrailing
	applyAccent := func() {
		raw := strings.TrimSpace(accentEntry.Text)
		if !strings.HasPrefix(raw, "#") && len(raw) == 6 {
			raw = "#" + raw
		}
		if !model.IsValidHex(raw) {
			errText.Text = "Use a hex colour such as #0A84FF"
			errText.Refresh()
			return
		}
		h := model.NormalizeHex(raw)
		s.host.ApplyConfig(func(c *model.Config) { c.Appearance.Accent = h })
		s.Rebuild()
	}
	accentEntry.OnSubmitted = func(string) { applyAccent() }
	applyBtn := ui.Button(pal, "Apply", "", ui.ButtonSecondary, ui.ButtonSmall, applyAccent)
	hexCtl := ui.Col(4, ui.Row(8, ui.Fill(inputField(pal, accentEntry, 116, 38), 116, 38), applyBtn), ui.Fill(errText, 168, 13))

	accentCard := card(pal, w,
		row(pal, w, "Accent colour", "Drives highlights, switches, sliders and the active sidebar item.", accentSwatches),
		row(pal, w, "Custom hex", "Enter any #RRGGBB value (3-digit shorthand also works).", hexCtl),
	)

	// --- Material ---------------------------------------------------------
	materialCard := card(pal, w,
		switchRow(pal, w, "Frosted glass",
			"Blur whatever is behind the panel. FocusFlow captures and blurs the desktop only when the panel's geometry or material changes — live video behind the panel will not animate through the glass.",
			cfg.Appearance.Frosted, func(on bool) {
				s.host.ApplyConfig(func(c *model.Config) { c.Appearance.Frosted = on })
			}),
		sliderRow(pal, w, "Opacity", "How much of the panel material lets the desktop show through.", 35, 100, 1, cfg.Appearance.Opacity*100,
			func(v float64) string { return fmt.Sprintf("%.0f%%", v) },
			func(v float64) {
				s.host.ApplyConfig(func(c *model.Config) { c.Appearance.Opacity = v / 100 })
			}),
	)

	// --- Custom colours ---------------------------------------------------
	bgSwatches := swatchRow(pal, []string{"#1B1C23", "#0E0F11", "#111318", "#1E1B4B", "#14201C", "#2A1B22", "#E9EDF5", "#F5F5F7", "#FFFFFF"}, cfg.Appearance.Background, func(h string) {
		s.host.ApplyConfig(func(c *model.Config) {
			if c.Appearance.Theme != "custom" {
				model.ApplyThemePreset(c, "custom")
			}
			c.Appearance.Background = h
			if model.RelativeLuminance(h) > 0.45 {
				c.Appearance.Foreground = "#14161B"
			} else {
				c.Appearance.Foreground = "#F5F5F7"
			}
		})
		s.Rebuild()
	})
	fgSwatches := swatchRow(pal, []string{"#F5F5F7", "#FFFFFF", "#E6E8EE", "#14161B", "#2B2F3A"}, cfg.Appearance.Foreground, func(h string) {
		s.host.ApplyConfig(func(c *model.Config) {
			if c.Appearance.Theme != "custom" {
				model.ApplyThemePreset(c, "custom")
			}
			c.Appearance.Foreground = h
		})
		s.Rebuild()
	})
	customBadge := ui.Gap(0, 0)
	if cfg.Appearance.Theme == "custom" {
		customBadge = pill(pal, "ACTIVE", ui.Mix(pal.Card, pal.Accent, 0.24), pal.Accent)
	}
	customCard := card(pal, w,
		row(pal, w, "Background", "Picking a background switches the theme to Custom.", bgSwatches),
		row(pal, w, "Text", "Primary text colour for the Custom theme.", fgSwatches),
	)

	// --- Layout & type ----------------------------------------------------
	fontSeg := ui.NewSegmented(pal, []ui.SegOption{
		{Value: "jakarta", Label: "Plus Jakarta Sans"},
		{Value: "system", Label: "Windows UI"},
	}, cfg.Appearance.FontFamily, func(v string) {
		s.host.ApplyConfig(func(c *model.Config) { c.Appearance.FontFamily = v })
		s.Rebuild()
	})
	layoutCard := card(pal, w,
		row(pal, w, "Typeface", "Plus Jakarta Sans is bundled with FocusFlow. Windows UI uses the stock Fyne font.", fontSeg),
		sliderRow(pal, w, "Icon size", "Base size for panel icons, in DIPs.", 14, 24, 1, float64(cfg.Appearance.IconSize),
			func(v float64) string { return fmt.Sprintf("%.0f px", v) },
			func(v float64) {
				s.host.ApplyConfig(func(c *model.Config) { c.Appearance.IconSize = int(v + 0.5) })
			}),
		sliderRow(pal, w, "Text size", "Base text size used across the panel, in DIPs.", 11, 17, 1, float64(cfg.Appearance.FontSize),
			func(v float64) string { return fmt.Sprintf("%.0f px", v) },
			func(v float64) {
				s.host.ApplyConfig(func(c *model.Config) { c.Appearance.FontSize = int(v + 0.5) })
			}),
		sliderRow(pal, w, "Widget spacing", "Gap between neighbouring widgets.", 2, 16, 1, float64(cfg.Appearance.WidgetSpacing),
			func(v float64) string { return fmt.Sprintf("%.0f px", v) },
			func(v float64) {
				s.host.ApplyConfig(func(c *model.Config) { c.Appearance.WidgetSpacing = int(v + 0.5) })
			}),
	)

	resetBtn := ui.Button(pal, "Restore Translucent Defaults", "refresh", ui.ButtonSecondary, ui.ButtonMedium, func() {
		s.host.ApplyConfig(func(c *model.Config) { model.ApplyThemePreset(c, "macos") })
		s.Rebuild()
	})
	resetRow := ui.Fill(ui.Between(
		ui.Col(1, ui.Text(pal, "Back to the signature look", 13.2, ui.WeightMedium, pal.Fg),
			ui.Text(pal, "Restores the Translucent preset colours, material and panel metrics.", 11.6, ui.WeightRegular, pal.Secondary)),
		resetBtn), w-32, 0)

	body := ui.Col(20,
		section(pal, "Theme", themeRow),
		section(pal, "Accent Colour", accentCard),
		section(pal, "Panel Material", materialCard),
		section(pal, "Custom Colours", customCard),
		section(pal, "Layout & Type", layoutCard),
		ui.Fill(ui.Surface(pal, ui.WithAlpha(pal.Fg, 12), pal.BorderSoft, 1, 14, 16, 11, resetRow), w, 0),
		ui.Gap(1, 6),
	)
	_ = customBadge
	return page{
		title:    "Appearance",
		subtitle: "Theme, colours, material, typography and spacing",
		body:     body,
	}
}
