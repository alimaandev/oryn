package settingsui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"focusflow/internal/model"
	"focusflow/internal/ui"
)

func widgetIcon(typ string) string {
	switch typ {
	case model.WidgetLauncher:
		return "launcher"
	case model.WidgetPinned:
		return "pin"
	case model.WidgetWorkspaces:
		return "workspaces"
	case model.WidgetClock:
		return "clock"
	case model.WidgetIndicators:
		return "sliders"
	case model.WidgetBattery:
		return "battery"
	case model.WidgetWiFi:
		return "wifi"
	case model.WidgetVolume:
		return "volume"
	case model.WidgetCPU:
		return "bolt"
	case model.WidgetMemory:
		return "grid"
	case model.WidgetNetwork:
		return "external"
	case model.WidgetLabel:
		return "edit"
	case model.WidgetSeparator:
		return "minus"
	case model.WidgetSpacer:
		return "plus"
	}
	return "widgets"
}

func pageWidgets(s *Settings, pal ui.Palette) page {
	cfg := s.cfg
	w := bodyW

	alignSections := []struct {
		align string
		label string
		hint  string
	}{
		{model.AlignLeft, "Left Group", "Widgets anchored to the leading edge"},
		{model.AlignCenter, "Centre Group", "Widgets centred on the panel"},
		{model.AlignRight, "Right Group", "Widgets anchored to the trailing edge"},
	}

	var sections []fyne.CanvasObject
	for _, as := range alignSections {
		list := make([]model.WidgetConfig, 0)
		for _, wc := range cfg.Widgets {
			if wc.Align == as.align {
				list = append(list, wc)
			}
		}
		var blocks []fyne.CanvasObject
		if len(list) == 0 {
			blocks = append(blocks, ui.Inset(ui.Text(pal, "No widgets in this group. Add one below.", 12.2, ui.WeightRegular, pal.Secondary), 13, 16, 13, 16))
		}
		for i, wc := range list {
			wc := wc
			i := i
			info := model.WidgetInfo(wc.Type)
			titleCol := pal.Fg
			iconCol := pal.Secondary
			sub := info.Description
			if !wc.Visible {
				titleCol = pal.Secondary
				sub = "Hidden · " + sub
			}
			title := ui.Text(pal, info.Name, 13.2, ui.WeightMedium, titleCol)
			desc := ui.Text(pal, sub, 11.5, ui.WeightRegular, pal.Secondary)
			left := ui.Row(11, ui.IconImage(widgetIcon(wc.Type), iconCol, 17), ui.Col(2, title, desc))

			up := ui.IconButton(pal, "chevron-up", 14, ui.ButtonGhost, func() {
				s.host.ApplyConfig(func(c *model.Config) { model.MoveWidget(c, wc.ID, -1) })
				s.Rebuild()
			})
			if i == 0 {
				up.SetDisabled(true)
			}
			down := ui.IconButton(pal, "chevron-down", 14, ui.ButtonGhost, func() {
				s.host.ApplyConfig(func(c *model.Config) { model.MoveWidget(c, wc.ID, 1) })
				s.Rebuild()
			})
			if i == len(list)-1 {
				down.SetDisabled(true)
			}
			vis := ui.NewSwitch(pal, wc.Visible, func(on bool) {
				id := wc.ID
				s.host.ApplyConfig(func(c *model.Config) {
					if ww := model.WidgetByID(c, id); ww != nil {
						ww.Visible = on
					}
				})
				s.Rebuild()
			})
			controls := ui.Row(2, up, down, ui.Gap(6, 1), vis)
			rowObj := ui.Inset(ui.Fill(ui.Between(left, controls), w-32, 0), 9, 16, 9, 16)
			block := []fyne.CanvasObject{rowObj}
			if opt := widgetOptions(s, pal, w, wc); opt != nil {
				block = append(block, opt)
			}
			blocks = append(blocks, ui.Col(0, block...))
		}
		cardObj := ui.Surface(pal, pal.Card, pal.BorderSoft, 1, 14, 0, 0, ui.Fill(ui.Col(0, dividerJoin(pal, w, blocks)...), w, 0))
		sections = append(sections, section(pal, as.label, ui.Col(0, ui.Fill(cardObj, w, 0))))
	}

	// --- Add a widget -----------------------------------------------------
	addState := s.addWidgetState
	var addBlocks []fyne.CanvasObject
	for _, info := range model.WidgetCatalog {
		info := info
		seg := ui.NewSegmented(pal, []ui.SegOption{
			{Value: model.AlignLeft, Label: "Left"},
			{Value: model.AlignCenter, Label: "Center"},
			{Value: model.AlignRight, Label: "Right"},
		}, addState[info.Type], func(v string) {
			if s.addWidgetState == nil {
				s.addWidgetState = map[string]string{}
			}
			s.addWidgetState[info.Type] = v
		})
		if seg.Selected() == "" {
			seg.SetSelected(model.AlignRight)
			if s.addWidgetState == nil {
				s.addWidgetState = map[string]string{}
			}
			s.addWidgetState[info.Type] = model.AlignRight
		}
		addBtn := ui.Button(pal, "Add", "", ui.ButtonSecondary, ui.ButtonSmall, func() {
			align := addState[info.Type]
			if align == "" {
				align = model.AlignRight
			}
			typ := info.Type
			s.host.ApplyConfig(func(c *model.Config) { model.AddWidget(c, typ, align) })
			s.Rebuild()
		})
		left := ui.Row(11, ui.IconImage(widgetIcon(info.Type), pal.Secondary, 17),
			ui.Col(2, ui.Text(pal, info.Name, 13.2, ui.WeightMedium, pal.Fg), ui.Text(pal, info.Description, 11.5, ui.WeightRegular, pal.Secondary)))
		controls := ui.Row(8, seg, addBtn)
		addBlocks = append(addBlocks, ui.Inset(ui.Fill(ui.Between(left, controls), w-32, 0), 8, 16, 8, 16))
	}

	resetBtn := ui.Button(pal, "Restore Default Widgets", "refresh", ui.ButtonSecondary, ui.ButtonMedium, func() {
		s.host.ApplyConfig(func(c *model.Config) {
			c.Widgets = model.DefaultConfig().Widgets
		})
		s.Rebuild()
	})
	resetRow := ui.Fill(ui.Between(
		ui.Col(1, ui.Text(pal, "Start over", 13.2, ui.WeightMedium, pal.Fg),
			ui.Text(pal, "Put back the default launcher, pinned apps, clock and indicators.", 11.6, ui.WeightRegular, pal.Secondary)),
		resetBtn), w-32, 0)

	all := append([]fyne.CanvasObject{}, sections...)
	all = append(all,
		section(pal, "Add a Widget", ui.Fill(ui.Surface(pal, pal.Card, pal.BorderSoft, 1, 14, 0, 0, ui.Fill(ui.Col(0, dividerJoin(pal, w, addBlocks)...), w, 0)), w, 0)),
		ui.Gap(1, 2),
		ui.Fill(ui.Surface(pal, ui.WithAlpha(pal.Fg, 12), pal.BorderSoft, 1, 14, 16, 11, resetRow), w, 0),
		ui.Gap(1, 6),
	)
	return page{
		title:    "Widgets",
		subtitle: "Arrange, show or hide panel modules and add new ones",
		body:     ui.Col(18, all...),
	}
}

// dividerJoin interleaves hairlines between blocks.
func dividerJoin(pal ui.Palette, w float32, blocks []fyne.CanvasObject) []fyne.CanvasObject {
	out := make([]fyne.CanvasObject, 0, len(blocks)*2)
	for i, b := range blocks {
		if i > 0 {
			out = append(out, ui.Fill(ui.Inset(ui.Divider(pal, false, 1), 0, 16, 0, 16), w, 1))
		}
		out = append(out, b)
	}
	return out
}

// widgetOptions renders the expandable per-widget settings row.
func widgetOptions(s *Settings, pal ui.Palette, w float32, wc model.WidgetConfig) fyne.CanvasObject {
	id := wc.ID
	setOpt := func(key, value string) {
		s.host.ApplyConfig(func(c *model.Config) { model.SetWidgetConfigValue(c, id, key, value) })
		s.Rebuild()
	}
	toggle := func(label, key string, def bool) fyne.CanvasObject {
		on := wc.GetBool(key, def)
		sw := ui.NewSwitch(pal, on, func(v bool) {
			setOpt(key, map[bool]string{true: "true", false: "false"}[v])
		})
		return ui.Row(8, ui.Text(pal, label, 12.2, ui.WeightMedium, pal.Fg), sw)
	}
	optW := w - 32 - 68 // card row inset + option indent

	var content fyne.CanvasObject
	switch wc.Type {
	case model.WidgetClock:
		content = ui.Fill(ui.Row(20,
			toggle("24-hour clock", "format", true),
			ui.Fill(toggle("Show date", "date", true), 128, 0),
			toggle("Show seconds", "seconds", false),
		), optW, 0)
	case model.WidgetIndicators:
		content = ui.Fill(ui.Row(18,
			toggle("Wi-Fi", "wifi", true),
			ui.Fill(toggle("Volume", "volume", true), 116, 0),
			ui.Fill(toggle("Battery", "battery", true), 116, 0),
			toggle("Battery %", "percent", true),
		), optW, 0)
	case model.WidgetPinned:
		content = ui.Fill(toggle("Show app names next to icons", "showLabels", false), optW, 0)
	case model.WidgetLabel:
		entry := widget.NewEntry()
		entry.PlaceHolder = "Label text"
		entry.Text = wc.Get("text", "Focus")
		entry.OnSubmitted = func(v string) { setOpt("text", v) }
		applyBtn := ui.Button(pal, "Apply", "", ui.ButtonSecondary, ui.ButtonSmall, func() {
			setOpt("text", entry.Text)
		})
		entryW := optW - 76 - 46 - 118 - 20
		dot := toggle("Accent dot", "dot", true)
		content = ui.Fill(ui.Row(10, ui.Fill(inputField(pal, entry, entryW, 36), entryW, 36), applyBtn, ui.Fill(dot, 118, 0)), optW, 0)
	case model.WidgetWorkspaces:
		entry := widget.NewEntry()
		entry.PlaceHolder = "Label (leave empty for icon only)"
		entry.Text = wc.Get("label", "Desktops")
		applyBtn := ui.Button(pal, "Apply", "", ui.ButtonSecondary, ui.ButtonSmall, func() {
			setOpt("label", entry.Text)
		})
		entryW := optW - 66
		content = ui.Fill(ui.Row(10, ui.Fill(inputField(pal, entry, entryW, 36), entryW, 36), applyBtn), optW, 0)
	case model.WidgetSpacer:
		width := wc.GetInt("width", 14)
		val := ui.Text(pal, itoa(width)+" DIPs", 12.2, ui.WeightSemiBold, pal.Secondary)
		val.Alignment = fyne.TextAlignTrailing
		sl := widget.NewSlider(0, 100)
		sl.Step = 2
		sl.Value = float64(width)
		sl.OnChanged = func(v float64) {
			n := int(v + 0.5)
			val.Text = itoa(n) + " DIPs"
			val.Refresh()
			sv := itoa(n)
			s.host.ApplyConfig(func(c *model.Config) { model.SetWidgetConfigValue(c, id, "width", sv) })
		}
		slTheme := container.NewThemeOverride(sl, ui.NewAppTheme(pal).AccentSlider())
		slW := float32(220)
		content = ui.Fill(ui.Row(10, ui.Text(pal, "Width", 12.2, ui.WeightMedium, pal.Fg), ui.Gap(1, 1), ui.Fill(val, 52, 16), ui.Fill(slTheme, slW, 0)), optW, 0)
	default:
		return nil
	}
	bg := ui.WithAlpha(pal.Fg, 10)
	return ui.Fill(ui.Surface(pal, bg, color.NRGBA{}, 0, 0, 16, 9, ui.Fill(ui.Inset(content, 2, 34, 2, 34), optW, 0)), w, 0)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [12]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
