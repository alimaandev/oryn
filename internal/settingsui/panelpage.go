package settingsui

import (
	"fmt"

	"fyne.io/fyne/v2"

	"focusflow/internal/model"
	"focusflow/internal/ui"
)

func pagePanel(s *Settings, pal ui.Palette) page {
	cfg := s.cfg
	w := bodyW

	edgeSeg := ui.NewSegmented(pal, []ui.SegOption{
		{Value: "top", Label: "Top"},
		{Value: "bottom", Label: "Bottom"},
	}, cfg.Panel.Edge, func(v string) {
		s.host.ApplyConfig(func(c *model.Config) { c.Panel.Edge = v })
	})

	floating := cfg.Panel.Floating
	styleSeg := ui.NewSegmented(pal, []ui.SegOption{
		{Value: "full", Label: "Full width"},
		{Value: "floating", Label: "Floating"},
	}, map[bool]string{true: "floating", false: "full"}[floating], func(v string) {
		s.host.ApplyConfig(func(c *model.Config) { c.Panel.Floating = v == "floating" })
		s.Rebuild()
	})

	position := card(pal, w,
		row(pal, w, "Screen edge", "Anchor the panel to the top or the bottom of the display.", edgeSeg),
		row(pal, w, "Panel style", "Full width sits flush like a system bar. Floating becomes a centred, rounded island.", styleSeg),
		sliderRow(pal, w, "Panel height", "Height of the bar in device-independent pixels.", 32, 64, 1, float64(cfg.Panel.Height),
			func(v float64) string { return fmt.Sprintf("%.0f", v) },
			func(v float64) {
				s.host.ApplyConfig(func(c *model.Config) { c.Panel.Height = int(v + 0.5) })
			}),
		sliderRowEnabled(pal, w, "Island width", "Share of the display width used by the floating panel.", 50, 96, 1, float64(cfg.Panel.WidthPercent), floating,
			func(v float64) string { return fmt.Sprintf("%.0f%%", v) },
			func(v float64) {
				s.host.ApplyConfig(func(c *model.Config) { c.Panel.WidthPercent = int(v + 0.5) })
			}),
		sliderRowEnabled(pal, w, "Corner radius", "Rounded corners for the floating panel. Full-width bars stay square.", 0, 28, 1, float64(cfg.Appearance.Radius), floating,
			func(v float64) string { return fmt.Sprintf("%.0f", v) },
			func(v float64) {
				s.host.ApplyConfig(func(c *model.Config) { c.Appearance.Radius = int(v + 0.5) })
			}),
		sliderRowEnabled(pal, w, "Edge margin", "Gap between the floating panel and the screen edges.", 0, 24, 1, float64(cfg.Panel.FloatMargin), floating,
			func(v float64) string { return fmt.Sprintf("%.0f", v) },
			func(v float64) {
				s.host.ApplyConfig(func(c *model.Config) { c.Panel.FloatMargin = int(v + 0.5) })
			}),
	)

	behaviour := card(pal, w,
		switchRow(pal, w, "Always on top", "Keep the panel above normal windows.", cfg.Panel.AlwaysOnTop, func(on bool) {
			s.host.ApplyConfig(func(c *model.Config) { c.Panel.AlwaysOnTop = on })
		}),
		switchRow(pal, w, "Reserve screen space",
			"Shrink the desktop work area so maximised windows stop at the panel. Ignored while floating or auto-hiding.",
			cfg.Panel.ReserveSpace, func(on bool) {
				s.host.ApplyConfig(func(c *model.Config) { c.Panel.ReserveSpace = on })
			}),
		switchRow(pal, w, "Auto-hide",
			"Hide the panel and reveal it when the pointer touches the screen edge.",
			cfg.Panel.AutoHide, func(on bool) {
				s.host.ApplyConfig(func(c *model.Config) { c.Panel.AutoHide = on })
				s.Rebuild()
			}),
		sliderRowEnabled(pal, w, "Auto-hide delay", "How long the pointer must rest at the edge before the panel slides in.", 150, 2000, 50, float64(cfg.Panel.AutoHideDelay), cfg.Panel.AutoHide,
			func(v float64) string { return fmt.Sprintf("%.0f ms", v) },
			func(v float64) {
				s.host.ApplyConfig(func(c *model.Config) { c.Panel.AutoHideDelay = int(v + 0.5) })
			}),
	)

	tip := noteCard(pal, w, "info", "Floating panels can show the desktop through frosted glass. Pick which monitor hosts the panel on the Display tab. Changes apply immediately — no restart needed.")

	body := ui.Col(20,
		section(pal, "Position & Size", position),
		section(pal, "Behaviour", behaviour),
		tip,
		ui.Gap(1, 6),
	)
	return page{
		title:    "Panel",
		subtitle: "Placement, sizing and window behaviour",
		body:     body,
	}
}

var _ = fyne.KeyEscape
