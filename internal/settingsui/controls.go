package settingsui

import (
	"fmt"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"focusflow/internal/ui"
)

// section wraps content under a small group heading.
func section(pal ui.Palette, title string, content fyne.CanvasObject) fyne.CanvasObject {
	head := ui.Inset(ui.Text(pal, title, 11.8, ui.WeightSemiBold, pal.Secondary), 0, 4, 0, 2)
	return ui.Col(7, head, content)
}

// card stacks rows into a rounded grouped surface with hairline dividers.
func card(pal ui.Palette, w float32, rows ...fyne.CanvasObject) fyne.CanvasObject {
	objs := make([]fyne.CanvasObject, 0, len(rows)*2)
	first := true
	for _, r := range rows {
		if r == nil {
			continue
		}
		if !first {
			objs = append(objs, ui.Inset(ui.Divider(pal, false, 1), 0, 16, 0, 16))
		}
		first = false
		objs = append(objs, ui.Fill(r, w, 0))
	}
	bg := ui.Surface(pal, pal.Card, pal.BorderSoft, 1, 14, 0, 0, ui.Col(0, objs...))
	return ui.Fill(bg, w, 0)
}

// rowText renders a padded full-width row of title and description.
func rowText(pal ui.Palette, w float32, title, desc string) fyne.CanvasObject {
	innerW := w - 32
	objs := []fyne.CanvasObject{ui.Text(pal, title, 13.3, ui.WeightMedium, pal.Fg)}
	if desc != "" {
		objs = append(objs, ui.WrappedText(pal, desc, 11.6, ui.WeightRegular, pal.Secondary, innerW))
	}
	return ui.Inset(ui.Fill(ui.Col(3, objs...), innerW, 0), 11, 16, 11, 16)
}

// row renders a title/description on the left and a control on the right.
func row(pal ui.Palette, w float32, title, desc string, control fyne.CanvasObject) fyne.CanvasObject {
	innerW := w - 32
	ctlW := float32(0)
	if control != nil {
		ctlW = control.MinSize().Width
	}
	leftW := innerW - ctlW - 20
	if leftW < 120 {
		leftW = 120
	}
	objs := []fyne.CanvasObject{ui.Text(pal, title, 13.3, ui.WeightMedium, pal.Fg)}
	if desc != "" {
		objs = append(objs, ui.WrappedText(pal, desc, 11.6, ui.WeightRegular, pal.Secondary, leftW))
	}
	left := ui.Col(3, objs...)
	if control == nil {
		return ui.Inset(ui.Fill(left, innerW, 0), 11, 16, 11, 16)
	}
	return ui.Inset(ui.Fill(ui.Between(left, control), innerW, 0), 11, 16, 11, 16)
}

// rowControl renders a titled row with a fixed-width control column.
func rowControl(pal ui.Palette, w float32, title, desc string, ctlW float32, control fyne.CanvasObject) fyne.CanvasObject {
	innerW := w - 32
	leftW := innerW - ctlW - 20
	if leftW < 120 {
		leftW = 120
	}
	objs := []fyne.CanvasObject{ui.Text(pal, title, 13.3, ui.WeightMedium, pal.Fg)}
	if desc != "" {
		objs = append(objs, ui.WrappedText(pal, desc, 11.6, ui.WeightRegular, pal.Secondary, leftW))
	}
	left := ui.Col(3, objs...)
	return ui.Inset(ui.Fill(ui.Between(left, ui.Fill(control, ctlW, control.MinSize().Height)), innerW, 0), 11, 16, 11, 16)
}

// switchRow is the standard toggle row.
func switchRow(pal ui.Palette, w float32, title, desc string, on bool, onChange func(bool)) fyne.CanvasObject {
	sw := ui.NewSwitch(pal, on, onChange)
	return row(pal, w, title, desc, sw)
}

// sliderRow is a live slider with a right-aligned value readout.
func sliderRow(pal ui.Palette, w float32, title, desc string, min, max, step, value float64, format func(float64) string, onChange func(float64)) fyne.CanvasObject {
	return sliderRowEnabled(pal, w, title, desc, min, max, step, value, true, format, onChange)
}

// sliderRowEnabled is sliderRow with an optional disabled state.
func sliderRowEnabled(pal ui.Palette, w float32, title, desc string, min, max, step, value float64, enabled bool, format func(float64) string, onChange func(float64)) fyne.CanvasObject {
	const ctlW = float32(250)
	val := ui.Text(pal, format(value), 12.3, ui.WeightSemiBold, pal.Secondary)
	val.Alignment = fyne.TextAlignTrailing
	sl := widget.NewSlider(min, max)
	sl.Step = step
	sl.Value = value
	sl.OnChanged = func(v float64) {
		val.Text = format(v)
		val.Refresh()
		if onChange != nil {
			onChange(v)
		}
	}
	if !enabled {
		sl.Disable()
		val.Color = pal.Tertiary
	}
	slTheme := container.NewThemeOverride(sl, ui.NewAppTheme(pal).AccentSlider())
	ctl := ui.Col(2, ui.Fill(val, ctlW, 16), ui.Fill(slTheme, ctlW, 0))
	return rowControl(pal, w, title, desc, ctlW, ctl)
}

// noteCard is an informational card with an icon.
func noteCard(pal ui.Palette, w float32, icon string, text string) fyne.CanvasObject {
	innerW := w - 24 - 18 - 12
	body := ui.WrappedText(pal, text, 12.0, ui.WeightRegular, pal.Secondary, innerW)
	content := ui.Row(12, ui.IconImage(icon, pal.Secondary, 17), ui.Fill(body, innerW, 0))
	bg := ui.Surface(pal, ui.WithAlpha(pal.Fg, 14), pal.BorderSoft, 1, 12, 14, 12, content)
	return ui.Fill(bg, w, 0)
}

// inputField wraps a Fyne entry in a rounded field surface.
func inputField(pal ui.Palette, entry fyne.CanvasObject, w, h float32) fyne.CanvasObject {
	inner := container.NewThemeOverride(entry, ui.NewAppTheme(pal).Flat())
	return ui.Fill(ui.Surface(pal, ui.WithAlpha(pal.Fg, 18), pal.BorderSoft, 1, 9, 10, 5, inner), w, h)
}

// swatch is a circular colour chip with a selection ring.
func swatch(pal ui.Palette, hex string, size float32, selected bool, onTap func()) fyne.CanvasObject {
	col := ui.Color(hex)
	sz := float32(26)
	ring := canvas.NewCircle(color.NRGBA{})
	ring.StrokeWidth = 2
	if selected {
		ring.StrokeColor = pal.Accent
	} else {
		ring.StrokeColor = pal.Border
		ring.StrokeWidth = 1
	}
	dot := canvas.NewCircle(col)
	dot.StrokeColor = ui.WithAlpha(color.NRGBA{R: 0, G: 0, B: 0, A: 255}, 40)
	dot.StrokeWidth = 1
	var check fyne.CanvasObject
	if selected {
		lum := 0.2126*float64(col.R) + 0.7152*float64(col.G) + 0.0722*float64(col.B)
		cc := color.NRGBA{R: 255, G: 255, B: 255, A: 255}
		if lum > 150 {
			cc = color.NRGBA{R: 20, G: 20, B: 24, A: 255}
		}
		check = container.NewCenter(ui.IconImage("check", cc, 11))
	}
	dotSize := size
	stackObjs := []fyne.CanvasObject{ui.Slot(ring, sz, sz), container.NewCenter(ui.Slot(dot, dotSize, dotSize))}
	if check != nil {
		stackObjs = append(stackObjs, check)
	}
	stack := container.NewStack(stackObjs...)
	box := ui.NewTapBox(pal, container.NewCenter(ui.Slot(stack, sz, sz)), color.NRGBA{}, ui.WithAlpha(pal.Fg, 22), ui.WithAlpha(pal.Fg, 34), 14, onTap)
	return box
}

// swatchRow lays out a horizontal run of colour chips.
func swatchRow(pal ui.Palette, hexes []string, selectedHex string, onPick func(string)) fyne.CanvasObject {
	objs := make([]fyne.CanvasObject, 0, len(hexes))
	for _, h := range hexes {
		h := h
		sel := h == selectedHex
		objs = append(objs, swatch(pal, h, 19, sel, func() {
			if onPick != nil {
				onPick(h)
			}
		}))
	}
	return ui.Row(6, objs...)
}

// errorText is a small inline validation/status line.
func statusText(pal ui.Palette, msg string, col color.NRGBA, w float32) *canvas.Text {
	t := ui.Text(pal, msg, 11.6, ui.WeightMedium, col)
	t.Alignment = fyne.TextAlignTrailing
	_ = w
	return t
}

// pill renders a small rounded badge.
func pill(pal ui.Palette, label string, fill, fg color.NRGBA) fyne.CanvasObject {
	return ui.Surface(pal, fill, color.NRGBA{}, 0, 7, 8, 3, ui.Text(pal, label, 10.8, ui.WeightSemiBold, fg))
}

var _ = fmt.Sprintf
var _ = theme.DefaultTheme
