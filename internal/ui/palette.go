// Package ui contains FocusFlow's visual language: palette, Fyne theme,
// vector icons and lightweight custom controls. It has no dependency on the
// panel or settings code.
package ui

import (
	"image/color"

	"focusflow/internal/model"
)

// Palette is the concrete colour set derived from a resolved theme.
type Palette struct {
	Theme      model.ResolvedTheme
	Dark       bool
	Bg         color.NRGBA // panel/background base colour
	Fg         color.NRGBA // primary text
	Secondary  color.NRGBA // secondary text
	Tertiary   color.NRGBA // faint text
	Accent     color.NRGBA
	OnAccent   color.NRGBA
	Popup      color.NRGBA // solid surface for windows/popups
	Card       color.NRGBA
	CardHover  color.NRGBA
	CardActive color.NRGBA
	Border     color.NRGBA
	BorderSoft color.NRGBA
	Track      color.NRGBA
	Danger     color.NRGBA
	Success    color.NRGBA
	Warning    color.NRGBA
}

// Hex parses a hex colour with an explicit alpha.
func Hex(hex string, alpha uint8) color.NRGBA {
	r, g, b, _ := model.HexToRGB(hex)
	return color.NRGBA{R: r, G: g, B: b, A: alpha}
}

// Color parses a hex colour into an opaque NRGBA.
func Color(hex string) color.NRGBA {
	return Hex(hex, 255)
}

// WithAlpha returns c with a new alpha value.
func WithAlpha(c color.NRGBA, a uint8) color.NRGBA {
	c.A = a
	return c
}

// Mix linearly blends a toward b by t (0..1).
func Mix(a, b color.NRGBA, t float32) color.NRGBA {
	if t <= 0 {
		return a
	}
	if t >= 1 {
		return b
	}
	it := 1 - t
	return color.NRGBA{
		R: uint8(float32(a.R)*it + float32(b.R)*t + 0.5),
		G: uint8(float32(a.G)*it + float32(b.G)*t + 0.5),
		B: uint8(float32(a.B)*it + float32(b.B)*t + 0.5),
		A: uint8(float32(a.A)*it + float32(b.A)*t + 0.5),
	}
}

// Lighten moves c toward white.
func Lighten(c color.NRGBA, t float32) color.NRGBA {
	return Mix(c, color.NRGBA{R: 255, G: 255, B: 255, A: c.A}, t)
}

// Darken moves c toward black.
func Darken(c color.NRGBA, t float32) color.NRGBA {
	return Mix(c, color.NRGBA{R: 0, G: 0, B: 0, A: c.A}, t)
}

// HexString returns the #RRGGBB representation of a colour.
func HexString(c color.NRGBA) string {
	const digits = "0123456789ABCDEF"
	b := []byte{'#', digits[c.R>>4], digits[c.R&15], digits[c.G>>4], digits[c.G&15], digits[c.B>>4], digits[c.B&15]}
	return string(b)
}

// NewPalette resolves a configuration theme into concrete colours.
func NewPalette(rt model.ResolvedTheme) Palette {
	dark := rt.Dark
	bg := Color(rt.Background)
	fg := Color(rt.Foreground)
	secondary := Color(rt.Secondary)
	if rt.Preset == "custom" || secondary == bg {
		secondary = Mix(fg, bg, 0.38)
	}
	accent := Color(rt.Accent)
	onAccent := color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	if model.RelativeLuminance(rt.Accent) > 0.55 {
		onAccent = color.NRGBA{R: 18, G: 18, B: 22, A: 255}
	}
	var popup, card, cardHover, cardActive color.NRGBA
	if dark {
		// On dark themes the settings/popup surface is slightly lighter than the
		// panel colour, like elevated macOS materials.
		popup = Mix(bg, color.NRGBA{R: 255, G: 255, B: 255, A: 255}, 0.055)
		card = Mix(popup, color.NRGBA{R: 255, G: 255, B: 255, A: 255}, 0.055)
		cardHover = Mix(popup, color.NRGBA{R: 255, G: 255, B: 255, A: 255}, 0.105)
		cardActive = Mix(popup, color.NRGBA{R: 255, G: 255, B: 255, A: 255}, 0.155)
	} else {
		popup = Mix(bg, color.NRGBA{R: 255, G: 255, B: 255, A: 255}, 0.80)
		card = Mix(popup, bg, 0.72)
		cardHover = Mix(card, fg, 0.055)
		cardActive = Mix(card, fg, 0.10)
	}
	p := Palette{
		Theme:     rt,
		Dark:      dark,
		Bg:        bg,
		Fg:        fg,
		Secondary: secondary,
		Tertiary:  Mix(secondary, popup, 0.35),
		Accent:    accent,
		OnAccent:  onAccent,
		Popup:     popup,
		Card:      card,
		CardHover: cardHover,
		CardActive: cardActive,
		Border:    Mix(popup, fg, 0.14),
		BorderSoft: Mix(popup, fg, 0.075),
		Track:     Mix(popup, fg, 0.16),
	}
	if dark {
		p.Danger = Color("#FF5F57")
		p.Success = Color("#32D74B")
		p.Warning = Color("#FFD60A")
	} else {
		p.Danger = Color("#D93025")
		p.Success = Color("#1E8E3E")
		p.Warning = Color("#B06000")
	}
	return p
}

// FontFamily returns the configured font family name.
func (p Palette) FontFamily() string { return p.Theme.FontFamily }
