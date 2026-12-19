package ui

import (
	"image/color"
	"sync"
	"sync/atomic"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"

	"focusflow/internal/assets"
)

// Animations toggles subtle hover/meter transitions. It mirrors the persisted
// "Smooth transitions" preference.
var Animations atomic.Bool

// FontWeight selects one of the bundled font weights.
type FontWeight int

// Font weights.
const (
	WeightRegular FontWeight = iota
	WeightMedium
	WeightSemiBold
	WeightBold
)

var fontStore struct {
	once                             sync.Once
	regular, medium, semibold, bold  fyne.Resource
}

func loadFonts() {
	fontStore.once.Do(func() {
		fontStore.regular = fyne.NewStaticResource("PlusJakartaSans-Regular.ttf", assets.FontRegular)
		fontStore.medium = fyne.NewStaticResource("PlusJakartaSans-Medium.ttf", assets.FontMedium)
		fontStore.semibold = fyne.NewStaticResource("PlusJakartaSans-SemiBold.ttf", assets.FontSemiBold)
		fontStore.bold = fyne.NewStaticResource("PlusJakartaSans-Bold.ttf", assets.FontBold)
	})
}

// FontFor returns the font resource for a family ("jakarta" or "system") and
// weight. System falls back to Fyne's bundled Noto Sans.
func FontFor(family string, w FontWeight) fyne.Resource {
	if family == "mono" {
		return theme.DefaultTheme().Font(fyne.TextStyle{
			Monospace: true,
			Bold:      w == WeightSemiBold || w == WeightBold,
		})
	}
	if family == "system" {
		def := theme.DefaultTheme()
		switch w {
		case WeightSemiBold, WeightBold:
			return def.Font(fyne.TextStyle{Bold: true})
		case WeightMedium:
			return def.Font(fyne.TextStyle{})
		default:
			return def.Font(fyne.TextStyle{})
		}
	}
	loadFonts()
	switch w {
	case WeightMedium:
		return fontStore.medium
	case WeightSemiBold:
		return fontStore.semibold
	case WeightBold:
		return fontStore.bold
	default:
		return fontStore.regular
	}
}

// AppTheme adapts a Palette to Fyne's theme system so stock widgets (entries,
// sliders, selects, scrollbars) match the custom drawn controls.
type AppTheme struct {
	pal          Palette
	flat         bool
	accentSlider bool
	textSize     float32
}

// NewAppTheme builds a Fyne theme from a palette.
func NewAppTheme(pal Palette) *AppTheme { return &AppTheme{pal: pal} }

// Flat returns a copy of the theme whose input widgets draw without their own
// background or border. Wrap an entry in container.NewThemeOverride with this
// theme to place it seamlessly inside a custom surface.
func (t *AppTheme) Flat() *AppTheme {
	return &AppTheme{pal: t.pal, flat: true, textSize: t.textSize}
}

// AccentSlider returns a copy of the theme that styles sliders with the accent
// colour for the active track and thumb. Apply it only to slider widgets.
func (t *AppTheme) AccentSlider() *AppTheme {
	return &AppTheme{pal: t.pal, accentSlider: true}
}

// TextSize returns a copy of the theme with a different base text size, used
// for larger inputs such as the launcher search field.
func (t *AppTheme) TextSize(size float32) *AppTheme {
	cp := *t
	cp.textSize = size
	return &cp
}

// Palette returns the palette used by the theme.
func (t *AppTheme) Palette() Palette { return t.pal }

// Color implements fyne.Theme.
func (t *AppTheme) Color(n fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	p := t.pal
	if t.flat {
		switch n {
		case theme.ColorNameInputBackground, theme.ColorNameInputBorder, theme.ColorNameFocus, theme.ColorNameSelection:
			return color.NRGBA{}
		case theme.ColorNameForegroundOnPrimary:
			return p.OnAccent
		}
	}
	if t.accentSlider {
		switch n {
		case theme.ColorNameForeground:
			return p.Accent
		case theme.ColorNameInputBackground:
			return WithAlpha(p.Fg, 36)
		case theme.ColorNameFocus, theme.ColorNameHover, theme.ColorNamePressed:
			return color.NRGBA{}
		}
	}
	switch n {
	case theme.ColorNameBackground:
		return p.Popup
	case theme.ColorNameForeground:
		return p.Fg
	case theme.ColorNamePrimary, theme.ColorNameHyperlink:
		return p.Accent
	case theme.ColorNameButton:
		return p.Card
	case theme.ColorNameDisabledButton:
		return p.Card
	case theme.ColorNameDisabled, theme.ColorNamePlaceHolder:
		return Mix(p.Secondary, p.Popup, 0.25)
	case theme.ColorNameInputBackground:
		return p.Card
	case theme.ColorNameInputBorder:
		return p.Border
	case theme.ColorNameSeparator:
		return p.BorderSoft
	case theme.ColorNameHover:
		return p.CardHover
	case theme.ColorNamePressed:
		return p.CardActive
	case theme.ColorNameFocus:
		return WithAlpha(p.Accent, 160)
	case theme.ColorNameSelection:
		return WithAlpha(p.Accent, 70)
	case theme.ColorNameScrollBar:
		return WithAlpha(p.Fg, 70)
	case theme.ColorNameScrollBarBackground:
		return color.NRGBA{A: 0}
	case theme.ColorNameShadow:
		return color.NRGBA{R: 0, G: 0, B: 0, A: 90}
	case theme.ColorNameOverlayBackground:
		return p.Popup
	case theme.ColorNameMenuBackground:
		return p.Popup
	case theme.ColorNameHeaderBackground:
		return p.Popup
	case theme.ColorNameSuccess:
		return p.Success
	case theme.ColorNameWarning:
		return p.Warning
	case theme.ColorNameError:
		return p.Danger
	case theme.ColorNameForegroundOnPrimary, theme.ColorNameForegroundOnError,
		theme.ColorNameForegroundOnSuccess, theme.ColorNameForegroundOnWarning:
		return p.OnAccent
	}
	return p.Fg
}

// Font implements fyne.Theme.
func (t *AppTheme) Font(style fyne.TextStyle) fyne.Resource {
	family := t.pal.Theme.FontFamily
	if style.Monospace {
		return theme.DefaultTheme().Font(style)
	}
	w := WeightRegular
	if style.Bold {
		w = WeightSemiBold
	}
	return FontFor(family, w)
}

// Icon implements fyne.Theme using Fyne's bundled icons for stock widgets.
func (t *AppTheme) Icon(n fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(n)
}

// Size implements fyne.Theme.
func (t *AppTheme) Size(n fyne.ThemeSizeName) float32 {
	switch n {
	case theme.SizeNameText:
		if t.textSize > 0 {
			return t.textSize
		}
		return 13.5
	case theme.SizeNameCaptionText:
		return 11.5
	case theme.SizeNameSubHeadingText:
		return 16
	case theme.SizeNameHeadingText:
		return 22
	case theme.SizeNamePadding:
		return 6
	case theme.SizeNameInnerPadding:
		return 8
	case theme.SizeNameLineSpacing:
		return 4
	case theme.SizeNameInlineIcon:
		return 18
	case theme.SizeNameScrollBar:
		return 10
	case theme.SizeNameScrollBarSmall:
		return 4
	case theme.SizeNameScrollBarRadius:
		return 5
	case theme.SizeNameSeparatorThickness:
		return 1
	case theme.SizeNameInputBorder:
		return 1.2
	case theme.SizeNameInputRadius:
		return 9
	case theme.SizeNameSelectionRadius:
		return 8
	case theme.SizeNameButtonRadius:
		return 9
	case theme.SizeNameCardRadius:
		return 12
	case theme.SizeNamePopupRadius:
		return 12
	case theme.SizeNameMenuRadius:
		return 10
	case theme.SizeNameDialogRadius:
		return 16
	case theme.SizeNameWindowTitleBarHeight:
		return 40
	case theme.SizeNameWindowButtonHeight:
		return 30
	case theme.SizeNameWindowButtonRadius:
		return 8
	case theme.SizeNameInnerWindowRadius:
		return 12
	}
	return 8
}
