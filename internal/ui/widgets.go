package ui

import (
	"image"
	"image/color"
	"math"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

// ---------------------------------------------------------------------------
// Layouts

type insetLayout struct{ top, right, bottom, left float32 }

func (l insetLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	if len(objs) == 0 {
		return
	}
	objs[0].Move(fyne.NewPos(l.left, l.top))
	w := size.Width - l.left - l.right
	h := size.Height - l.top - l.bottom
	if w < 0 {
		w = 0
	}
	if h < 0 {
		h = 0
	}
	objs[0].Resize(fyne.NewSize(w, h))
}

func (l insetLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	if len(objs) == 0 {
		return fyne.Size{}
	}
	m := objs[0].MinSize()
	return fyne.NewSize(m.Width+l.left+l.right, m.Height+l.top+l.bottom)
}

// Inset pads a single object by fixed amounts.
func Inset(obj fyne.CanvasObject, top, right, bottom, left float32) *fyne.Container {
	return container.New(insetLayout{top: top, right: right, bottom: bottom, left: left}, obj)
}

// Pad pads a single object symmetrically.
func Pad(obj fyne.CanvasObject, horizontal, vertical float32) *fyne.Container {
	return Inset(obj, vertical, horizontal, vertical, horizontal)
}

type fixedLayout struct {
	minW, minH float32
	stretch    bool
}

func (l fixedLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	if len(objs) == 0 {
		return
	}
	o := objs[0]
	if l.stretch {
		o.Move(fyne.NewPos(0, 0))
		o.Resize(size)
		return
	}
	m := o.MinSize()
	o.Resize(m)
	o.Move(fyne.NewPos((size.Width-m.Width)/2, (size.Height-m.Height)/2))
}

func (l fixedLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	w, h := l.minW, l.minH
	if len(objs) > 0 {
		m := objs[0].MinSize()
		if m.Width > w {
			w = m.Width
		}
		if m.Height > h {
			h = m.Height
		}
	}
	return fyne.NewSize(w, h)
}

// Slot gives an object a minimum size while keeping its natural size centred.
func Slot(obj fyne.CanvasObject, w, h float32) *fyne.Container {
	return container.New(fixedLayout{minW: w, minH: h}, obj)
}

// Fill makes a single object occupy the available area, with a minimum size.
func Fill(obj fyne.CanvasObject, minW, minH float32) *fyne.Container {
	return container.New(fixedLayout{minW: minW, minH: minH, stretch: true}, obj)
}

type rowLayout struct{ gap float32 }

func (l rowLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	total, flexibles := float32(0), 0
	for _, o := range objs {
		if !o.Visible() {
			continue
		}
		total += o.MinSize().Width
		if sp, ok := o.(layout.SpacerObject); ok && sp.ExpandHorizontal() {
			flexibles++
		}
	}
	if n := len(objs); n > 1 {
		visible := 0
		for _, o := range objs {
			if o.Visible() {
				visible++
			}
		}
		if visible > 1 {
			total += l.gap * float32(visible-1)
		}
	}
	extra := size.Width - total
	per := float32(0)
	if flexibles > 0 && extra > 0 {
		per = extra / float32(flexibles)
	}
	x := float32(0)
	first := true
	for _, o := range objs {
		if !o.Visible() {
			continue
		}
		if !first {
			x += l.gap
		}
		first = false
		m := o.MinSize()
		w := m.Width
		if sp, ok := o.(layout.SpacerObject); ok && sp.ExpandHorizontal() && per > 0 {
			w += per
		}
		h := m.Height
		if h > size.Height {
			h = size.Height
		}
		o.Resize(fyne.NewSize(w, h))
		o.Move(fyne.NewPos(x, (size.Height-h)/2))
		x += w
	}
}

func (l rowLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	w, h := float32(0), float32(0)
	visible := 0
	for _, o := range objs {
		if !o.Visible() {
			continue
		}
		m := o.MinSize()
		w += m.Width
		if m.Height > h {
			h = m.Height
		}
		visible++
	}
	if visible > 1 {
		w += l.gap * float32(visible-1)
	}
	return fyne.NewSize(w, h)
}

// Row lays objects out horizontally with a custom gap, vertically centred.
func Row(gap float32, objs ...fyne.CanvasObject) *fyne.Container {
	return container.New(rowLayout{gap: gap}, objs...)
}

type colLayout struct{ gap float32 }

func (l colLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	y := float32(0)
	first := true
	for _, o := range objs {
		if !o.Visible() {
			continue
		}
		if !first {
			y += l.gap
		}
		first = false
		h := o.MinSize().Height
		o.Move(fyne.NewPos(0, y))
		o.Resize(fyne.NewSize(size.Width, h))
		y += h
	}
}

func (l colLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	w, h := float32(0), float32(0)
	visible := 0
	for _, o := range objs {
		if !o.Visible() {
			continue
		}
		m := o.MinSize()
		if m.Width > w {
			w = m.Width
		}
		h += m.Height
		visible++
	}
	if visible > 1 {
		h += l.gap * float32(visible-1)
	}
	return fyne.NewSize(w, h)
}

// Col stacks objects vertically with a custom gap; children span the width.
func Col(gap float32, objs ...fyne.CanvasObject) *fyne.Container {
	return container.New(colLayout{gap: gap}, objs...)
}

type betweenLayout struct{ gap float32 }

func (l betweenLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	if len(objs) < 2 {
		return
	}
	left, right := objs[0], objs[1]
	rm := right.MinSize()
	rw := rm.Width
	if rw > size.Width {
		rw = size.Width
	}
	rh := rm.Height
	if rh > size.Height {
		rh = size.Height
	}
	right.Resize(fyne.NewSize(rw, rh))
	right.Move(fyne.NewPos(size.Width-rw, (size.Height-rh)/2))
	lw := size.Width - rw - l.gap
	if lw < 0 {
		lw = 0
	}
	lh := left.MinSize().Height
	if lh > size.Height {
		lh = size.Height
	}
	left.Resize(fyne.NewSize(lw, lh))
	left.Move(fyne.NewPos(0, (size.Height-lh)/2))
}

func (l betweenLayout) MinSize(objs []fyne.CanvasObject) fyne.Size {
	if len(objs) < 2 {
		return fyne.Size{}
	}
	lm, rm := objs[0].MinSize(), objs[1].MinSize()
	h := lm.Height
	if rm.Height > h {
		h = rm.Height
	}
	return fyne.NewSize(lm.Width+rm.Width+l.gap, h)
}

// Between places a flexible left object and a right-aligned control.
func Between(left, right fyne.CanvasObject) *fyne.Container {
	return container.New(betweenLayout{gap: 12}, left, right)
}

// ---------------------------------------------------------------------------
// Primitive helpers

// Text creates a canvas text with the palette's family and a chosen weight.
func Text(pal Palette, s string, size float32, weight FontWeight, col color.Color) *canvas.Text {
	t := canvas.NewText(s, col)
	t.TextSize = size
	t.FontSource = FontFor(pal.Theme.FontFamily, weight)
	return t
}

// Para creates a wrapping label. Low importance renders in the secondary tone.
func Para(text string, low bool) *widget.Label {
	l := widget.NewLabel(text)
	l.Wrapping = fyne.TextWrapWord
	if low {
		l.Importance = widget.LowImportance
	}
	return l
}

// Divider is a 1px rule. For vertical dividers pass vertical=true and a height.
func Divider(pal Palette, vertical bool, length float32) *canvas.Rectangle {
	r := canvas.NewRectangle(pal.BorderSoft)
	if vertical {
		r.SetMinSize(fyne.NewSize(1, length))
	} else {
		r.SetMinSize(fyne.NewSize(1, 1))
	}
	return r
}

// Gap is a fixed empty space.
func Gap(w, h float32) fyne.CanvasObject {
	r := canvas.NewRectangle(color.NRGBA{A: 0})
	r.SetMinSize(fyne.NewSize(w, h))
	return r
}

// Surface draws a rounded filled (optionally stroked) panel behind content.
func Surface(pal Palette, fill, stroke color.NRGBA, strokeWidth, radius, padH, padV float32, content fyne.CanvasObject) *fyne.Container {
	bg := canvas.NewRectangle(fill)
	bg.CornerRadius = radius
	if strokeWidth > 0 {
		bg.StrokeColor = stroke
		bg.StrokeWidth = strokeWidth
	}
	return container.NewStack(bg, Inset(content, padV, padH, padV, padH))
}

// Card is the standard raised settings/popup surface.
func Card(pal Palette, content fyne.CanvasObject) *fyne.Container {
	return Surface(pal, pal.Card, pal.BorderSoft, 1, 14, 16, 14, content)
}

// IconImage returns a fixed-size tinted vector icon.
func IconImage(name string, col color.Color, size float32) *canvas.Image {
	img := canvas.NewImageFromResource(Icon(name, col, size))
	img.FillMode = canvas.ImageFillContain
	img.ScaleMode = canvas.ImageScaleSmooth
	img.SetMinSize(fyne.NewSize(size, size))
	return img
}

// Monogram renders a coloured circle with the first letter of name.
func Monogram(pal Palette, name string, bg color.NRGBA, size float32) fyne.CanvasObject {
	if bg.A == 0 {
		bg = pal.Accent
	}
	letter := "?"
	for _, r := range strings.TrimSpace(name) {
		letter = strings.ToUpper(string(r))
		break
	}
	circle := canvas.NewCircle(bg)
	text := Text(pal, letter, size*0.42, WeightSemiBold, color.NRGBA{R: 255, G: 255, B: 255, A: 235})
	stack := container.NewStack(circle, container.NewCenter(text))
	return Fill(stack, size, size)
}

// BrandMark draws the FocusFlow app icon at a fixed size.
func BrandMark(size float32) fyne.CanvasObject {
	img := canvas.NewImageFromResource(AppLogo())
	img.FillMode = canvas.ImageFillContain
	img.SetMinSize(fyne.NewSize(size, size))
	return Slot(img, size, size)
}

// AppIcon is a fixed-size image of an extracted application icon.
func AppIcon(img image.Image, size float32, radius float32) *canvas.Image {
	ci := canvas.NewImageFromImage(img)
	ci.FillMode = canvas.ImageFillContain
	ci.ScaleMode = canvas.ImageScaleSmooth
	ci.CornerRadius = radius
	ci.SetMinSize(fyne.NewSize(size, size))
	return ci
}

// ---------------------------------------------------------------------------
// TapBox: the shared clickable surface

// TapBox is a lightweight hoverable surface used for all custom buttons, rows
// and tiles. It avoids the stock Fyne button metrics so the panel can use
// precise spacing.
type TapBox struct {
	widget.BaseWidget

	pal      Palette
	bg       *canvas.Rectangle
	content  fyne.CanvasObject
	normal   color.NRGBA
	hover    color.NRGBA
	pressed  color.NRGBA
	onTap     func(*fyne.PointEvent)
	onSecond  func(*fyne.PointEvent)
	onHoverIn func()
	cursor    desktop.Cursor
	disabled  bool
	stack     *fyne.Container

	hovered bool
	down    bool
	gen     int
}

// NewTapBox builds a clickable surface. Colours are opaque or translucent
// NRGBA values; radius is in DIPs.
func NewTapBox(pal Palette, content fyne.CanvasObject, normal, hover, pressed color.NRGBA, radius float32, onTap func()) *TapBox {
	t := &TapBox{
		pal: pal, content: content,
		normal: normal, hover: hover, pressed: pressed,
		cursor: desktop.PointerCursor,
	}
	if onTap != nil {
		t.onTap = func(*fyne.PointEvent) { onTap() }
	}
	t.bg = canvas.NewRectangle(normal)
	t.bg.CornerRadius = radius
	t.ExtendBaseWidget(t)
	return t
}

// CreateRenderer implements fyne.Widget.
func (t *TapBox) CreateRenderer() fyne.WidgetRenderer {
	t.stack = container.NewStack(t.bg, t.content)
	return widget.NewSimpleRenderer(t.stack)
}

// SetOnTap replaces the primary click handler.
func (t *TapBox) SetOnTap(fn func()) {
	if fn == nil {
		t.onTap = nil
		return
	}
	t.onTap = func(*fyne.PointEvent) { fn() }
}

// SetHoverIn installs a callback fired when the pointer enters the surface.
func (t *TapBox) SetHoverIn(fn func()) { t.onHoverIn = fn }

// SetContent replaces the child object drawn on top of the surface.
func (t *TapBox) SetContent(obj fyne.CanvasObject) {
	t.content = obj
	if t.stack != nil && len(t.stack.Objects) > 1 {
		t.stack.Objects[1] = obj
		t.stack.Refresh()
	}
}

// SetSecondaryTap installs a right-click handler.
func (t *TapBox) SetSecondaryTap(fn func(*fyne.PointEvent)) { t.onSecond = fn }

// SetDisabled changes the interactive state.
func (t *TapBox) SetDisabled(disabled bool) {
	t.disabled = disabled
	if disabled {
		t.hovered, t.down = false, false
	}
	t.apply()
}

// SetFill overrides the idle background colour.
func (t *TapBox) SetFill(c color.NRGBA) {
	t.normal = c
	t.apply()
}

// SetHoverFill overrides the hover background colour.
func (t *TapBox) SetHoverFill(c color.NRGBA) { t.hover = c }

// Fill returns the current idle fill colour.
func (t *TapBox) Fill() color.NRGBA { return t.normal }

// Tapped implements fyne.Tappable.
func (t *TapBox) Tapped(ev *fyne.PointEvent) {
	if t.disabled || t.onTap == nil {
		return
	}
	t.onTap(ev)
}

// TappedSecondary implements fyne.SecondaryTappable.
func (t *TapBox) TappedSecondary(ev *fyne.PointEvent) {
	if t.disabled || t.onSecond == nil {
		return
	}
	t.onSecond(ev)
}

// MouseIn implements desktop.Hoverable.
func (t *TapBox) MouseIn(*desktop.MouseEvent) {
	if t.disabled {
		return
	}
	t.hovered = true
	t.apply()
	if t.onHoverIn != nil {
		t.onHoverIn()
	}
}

// MouseMoved implements desktop.Hoverable.
func (t *TapBox) MouseMoved(*desktop.MouseEvent) {}

// MouseOut implements desktop.Hoverable.
func (t *TapBox) MouseOut() {
	t.hovered, t.down = false, false
	t.apply()
}

// MouseDown implements desktop.Mouseable.
func (t *TapBox) MouseDown(*desktop.MouseEvent) {
	if t.disabled {
		return
	}
	t.down = true
	t.apply()
}

// MouseUp implements desktop.Mouseable.
func (t *TapBox) MouseUp(*desktop.MouseEvent) {
	if !t.down {
		return
	}
	t.down = false
	t.apply()
}

// Cursor implements desktop.Cursorable.
func (t *TapBox) Cursor() desktop.Cursor {
	if t.disabled {
		return desktop.DefaultCursor
	}
	if t.cursor == nil {
		return desktop.PointerCursor
	}
	return t.cursor
}

func (t *TapBox) apply() {
	target := t.normal
	switch {
	case t.disabled:
		target = WithAlpha(t.normal, t.normal.A/3)
	case t.down:
		target = t.pressed
	case t.hovered:
		target = t.hover
	}
	t.fadeTo(target)
}

func (t *TapBox) fadeTo(target color.NRGBA) {
	t.gen++
	gen := t.gen
	from := toNRGBA(t.bg.FillColor)
	if from == target || !Animations.Load() {
		t.bg.FillColor = target
		t.bg.Refresh()
		return
	}
	go func() {
		const steps = 5
		for i := 1; i <= steps; i++ {
			p := float32(i) / steps
			p = p * p * (3 - 2*p)
			c := Mix(from, target, p)
			time.Sleep(12 * time.Millisecond)
			fyne.Do(func() {
				if t.gen != gen {
					return
				}
				t.bg.FillColor = c
				t.bg.Refresh()
			})
		}
	}()
}

func toNRGBA(c color.Color) color.NRGBA {
	if c == nil {
		return color.NRGBA{}
	}
	return color.NRGBAModel.Convert(c).(color.NRGBA)
}

// ---------------------------------------------------------------------------
// Buttons

// ButtonStyle selects the visual treatment of a button.
type ButtonStyle int

// Button styles.
const (
	ButtonGhost ButtonStyle = iota
	ButtonSecondary
	ButtonPrimary
	ButtonSoft
	ButtonDanger
	ButtonDangerSolid
)

// ButtonSize selects metrics.
type ButtonSize int

// Button sizes.
const (
	ButtonSmall ButtonSize = iota
	ButtonMedium
	ButtonLarge
)

// Button builds a text and/or icon button. Pass an empty text for an icon-only
// button and an empty icon for text-only.
func Button(pal Palette, text, icon string, style ButtonStyle, size ButtonSize, onTap func()) *TapBox {
	fg := pal.Fg
	normal, hover, pressed := color.NRGBA{}, WithAlpha(pal.Fg, 24), WithAlpha(pal.Fg, 40)
	switch style {
	case ButtonSecondary:
		normal, hover, pressed = pal.Card, pal.CardHover, pal.CardActive
	case ButtonPrimary:
		normal = pal.Accent
		hover = Lighten(pal.Accent, 0.12)
		pressed = Darken(pal.Accent, 0.08)
		fg = pal.OnAccent
	case ButtonSoft:
		normal = Mix(pal.Popup, pal.Accent, 0.18)
		hover = Mix(pal.Popup, pal.Accent, 0.27)
		pressed = Mix(pal.Popup, pal.Accent, 0.35)
		fg = pal.Accent
	case ButtonDanger:
		normal = Mix(pal.Popup, pal.Danger, 0.15)
		hover = Mix(pal.Popup, pal.Danger, 0.23)
		pressed = Mix(pal.Popup, pal.Danger, 0.31)
		fg = pal.Danger
	case ButtonDangerSolid:
		normal = pal.Danger
		hover = Lighten(pal.Danger, 0.12)
		pressed = Darken(pal.Danger, 0.10)
		fg = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	}

	var textSize, iconSize, padH, padV float32
	switch size {
	case ButtonSmall:
		textSize, iconSize, padH, padV = 12.2, 15, 10, 5
	case ButtonLarge:
		textSize, iconSize, padH, padV = 14.5, 19, 17, 10
	default:
		textSize, iconSize, padH, padV = 13.2, 17, 13, 7
	}

	var children []fyne.CanvasObject
	if icon != "" {
		children = append(children, IconImage(icon, fg, iconSize))
	}
	if text != "" {
		children = append(children, Text(pal, text, textSize, WeightMedium, fg))
	}
	var content fyne.CanvasObject
	switch {
	case len(children) == 0:
		content = Gap(0, 0)
	case len(children) == 1:
		content = children[0]
	default:
		content = Row(6, children...)
	}
	if text == "" && icon != "" {
		padH = padV + 2
	}
	inner := Inset(container.NewCenter(content), padV, padH, padV, padH)
	radius := float32(9)
	if style == ButtonGhost {
		radius = 8
	}
	return NewTapBox(pal, inner, normal, hover, pressed, radius, onTap)
}

// IconButton is a square ghost/soft icon button.
func IconButton(pal Palette, icon string, size float32, style ButtonStyle, onTap func()) *TapBox {
	fg := pal.Fg
	normal, hover, pressed := color.NRGBA{}, WithAlpha(pal.Fg, 26), WithAlpha(pal.Fg, 44)
	switch style {
	case ButtonSecondary:
		normal, hover, pressed = pal.Card, pal.CardHover, pal.CardActive
	case ButtonSoft:
		normal = Mix(pal.Popup, pal.Accent, 0.16)
		hover = Mix(pal.Popup, pal.Accent, 0.26)
		pressed = Mix(pal.Popup, pal.Accent, 0.34)
		fg = pal.Accent
	case ButtonDanger:
		normal = Mix(pal.Popup, pal.Danger, 0.14)
		hover = Mix(pal.Popup, pal.Danger, 0.24)
		pressed = Mix(pal.Popup, pal.Danger, 0.32)
		fg = pal.Danger
	}
	content := Inset(container.NewCenter(IconImage(icon, fg, size)), 6, 6, 6, 6)
	return NewTapBox(pal, content, normal, hover, pressed, 9, onTap)
}

// MenuRow is a context-menu style row.
func MenuRow(pal Palette, icon, label, shortcut string, danger bool, onTap func()) *TapBox {
	fg := pal.Fg
	if danger {
		fg = pal.Danger
	}
	var objs []fyne.CanvasObject
	if icon != "" {
		objs = append(objs, IconImage(icon, fg, 16))
	}
	objs = append(objs, Text(pal, label, 13, WeightMedium, fg))
	if shortcut != "" {
		objs = append(objs, layout.NewSpacer(), Text(pal, shortcut, 11.5, WeightRegular, pal.Tertiary))
	}
	content := Inset(Row(9, objs...), 6, 10, 6, 10)
	normal := color.NRGBA{}
	hover := Mix(pal.Popup, fg, 0.10)
	pressed := Mix(pal.Popup, fg, 0.16)
	if danger {
		hover = Mix(pal.Popup, pal.Danger, 0.13)
		pressed = Mix(pal.Popup, pal.Danger, 0.20)
	}
	return NewTapBox(pal, content, normal, hover, pressed, 8, onTap)
}

// ---------------------------------------------------------------------------
// Switch

// Switch is a compact macOS-style toggle.
type Switch struct {
	widget.BaseWidget
	pal      Palette
	on       bool
	disabled bool
	onChange func(bool)
	track    *canvas.Rectangle
	knob     *canvas.Circle
	rend     *switchRenderer
}

// NewSwitch creates a toggle with the given initial state.
func NewSwitch(pal Palette, on bool, onChange func(bool)) *Switch {
	s := &Switch{pal: pal, on: on, onChange: onChange}
	s.track = canvas.NewRectangle(color.NRGBA{})
	s.track.CornerRadius = 13
	s.knob = canvas.NewCircle(color.NRGBA{R: 255, G: 255, B: 255, A: 255})
	s.ExtendBaseWidget(s)
	return s
}

type switchRenderer struct {
	s   *Switch
	box *fyne.Container
}

func (s *Switch) CreateRenderer() fyne.WidgetRenderer {
	s.rend = &switchRenderer{s: s, box: container.New(switchLayout{s}, s.track, s.knob)}
	s.apply()
	return widget.NewSimpleRenderer(s.rend.box)
}

type switchLayout struct{ s *Switch }

func (switchLayout) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(46, 26) }

func (l switchLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	if len(objs) < 2 {
		return
	}
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(fyne.NewSize(46, 26))
	x := float32(3)
	if l.s.on {
		x = 46 - 23
	}
	objs[1].Move(fyne.NewPos(x, 3))
	objs[1].Resize(fyne.NewSize(20, 20))
}

// Tapped implements fyne.Tappable.
func (s *Switch) Tapped(*fyne.PointEvent) {
	if s.disabled {
		return
	}
	s.on = !s.on
	s.apply()
	if s.onChange != nil {
		s.onChange(s.on)
	}
}

// Cursor implements desktop.Cursorable.
func (s *Switch) Cursor() desktop.Cursor {
	if s.disabled {
		return desktop.DefaultCursor
	}
	return desktop.PointerCursor
}

// SetOn updates the state without firing the change callback.
func (s *Switch) SetOn(on bool) {
	if s.on == on {
		return
	}
	s.on = on
	s.apply()
}

// SetDisabled toggles the interactive state.
func (s *Switch) SetDisabled(d bool) {
	s.disabled = d
	s.apply()
}

func (s *Switch) apply() {
	if s.track == nil {
		return
	}
	track := s.pal.Track
	knob := color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	if s.on {
		track = s.pal.Accent
	}
	if s.disabled {
		track = WithAlpha(track, 90)
		knob = WithAlpha(knob, 150)
	}
	s.track.FillColor = track
	s.track.Refresh()
	s.knob.FillColor = knob
	s.knob.Refresh()
	if s.Size().Width >= 46 {
		x := float32(3)
		if s.on {
			x = 23
		}
		s.knob.Move(fyne.NewPos(x, 3))
		s.knob.Resize(fyne.NewSize(20, 20))
		s.track.Resize(fyne.NewSize(46, 26))
		s.track.Move(fyne.NewPos(0, 0))
	}
}

// ---------------------------------------------------------------------------
// Meter

// Meter is a thin rounded progress bar.
type Meter struct {
	widget.BaseWidget
	pal      Palette
	value    float64
	height   float32
	track    *canvas.Rectangle
	fill     *canvas.Rectangle
	lastSize fyne.Size
	gen      int
}

// NewMeter builds a meter with an accent-coloured fill.
func NewMeter(pal Palette, height float32, fillColor color.NRGBA) *Meter {
	if fillColor.A == 0 {
		fillColor = pal.Accent
	}
	m := &Meter{pal: pal, height: height}
	m.track = canvas.NewRectangle(WithAlpha(pal.Fg, 26))
	m.track.CornerRadius = height / 2
	m.fill = canvas.NewRectangle(fillColor)
	m.fill.CornerRadius = height / 2
	m.ExtendBaseWidget(m)
	return m
}

type meterLayout struct{ m *Meter }

func (l meterLayout) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(32, l.m.height)
}

func (l meterLayout) Layout(objs []fyne.CanvasObject, size fyne.Size) {
	if len(objs) < 2 {
		return
	}
	l.m.lastSize = size
	objs[0].Move(fyne.NewPos(0, 0))
	objs[0].Resize(size)
	l.m.applyFill(size)
}

func (m *Meter) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(container.New(meterLayout{m}, m.track, m.fill))
}

func (m *Meter) applyFill(size fyne.Size) {
	if size.Width <= 0 {
		return
	}
	v := m.value
	if v < 0 {
		v = 0
	} else if v > 1 {
		v = 1
	}
	w := float32(float64(size.Width) * v)
	m.fill.Move(fyne.NewPos(0, 0))
	m.fill.Resize(fyne.NewSize(w, size.Height))
	m.fill.Refresh()
}

// SetValue updates the meter to 0..1, animating when transitions are enabled.
func (m *Meter) SetValue(v float64) {
	if v < 0 {
		v = 0
	} else if v > 1 {
		v = 1
	}
	m.gen++
	gen := m.gen
	if !Animations.Load() || math.Abs(m.value-v) < 0.02 {
		m.value = v
		m.applyFill(m.lastSize)
		return
	}
	from := m.value
	go func() {
		const steps = 6
		for i := 1; i <= steps; i++ {
			p := float32(i) / steps
			p = p * p * (3 - 2*p)
			time.Sleep(20 * time.Millisecond)
			val := from + (v-from)*float64(p)
			fyne.Do(func() {
				if m.gen != gen {
					return
				}
				m.value = val
				m.applyFill(m.lastSize)
			})
		}
	}()
}

// Value returns the current meter value.
func (m *Meter) Value() float64 { return m.value }

// SetFillColor changes the fill colour.
func (m *Meter) SetFillColor(c color.NRGBA) {
	m.fill.FillColor = c
	m.fill.Refresh()
}

// ---------------------------------------------------------------------------
// Segmented control

// SegOption is one choice in a Segmented control.
type SegOption struct {
	Value string
	Label string
}

// Segmented is a macOS-style segmented picker.
type Segmented struct {
	widget.BaseWidget
	pal      Palette
	opts     []SegOption
	selected int
	disabled bool
	onChange func(string)
	boxes    []*TapBox
	labels   []*canvas.Text
	root     *fyne.Container
}

// NewSegmented creates a segmented picker.
func NewSegmented(pal Palette, opts []SegOption, selected string, onChange func(string)) *Segmented {
	s := &Segmented{pal: pal, opts: opts, onChange: onChange}
	for i, opt := range opts {
		if opt.Value == selected {
			s.selected = i
		}
	}
	s.ExtendBaseWidget(s)
	s.build()
	return s
}

func (s *Segmented) build() {
	minW := float32(0)
	for _, o := range s.opts {
		if w := float32(len(o.Label))*7 + 24; w > minW {
			minW = w
		}
	}
	if minW < 54 {
		minW = 54
	}
	objs := make([]fyne.CanvasObject, 0, len(s.opts))
	for i, opt := range s.opts {
		i := i
		label := Text(s.pal, opt.Label, 12.3, WeightMedium, s.pal.Secondary)
		box := NewTapBox(s.pal, Inset(container.NewCenter(Slot(label, minW, 18)), 5, 8, 5, 8),
			color.NRGBA{}, s.pal.CardHover, s.pal.CardActive, 7, func() {
				if s.disabled {
					return
				}
				s.selectIndex(i, true)
			})
		s.boxes = append(s.boxes, box)
		s.labels = append(s.labels, label)
		objs = append(objs, box)
	}
	track := Surface(s.pal, s.pal.Card, s.pal.BorderSoft, 1, 10, 3, 3, Row(2, objs...))
	s.root = track
	s.refresh()
}

func (s *Segmented) selectIndex(i int, notify bool) {
	if i < 0 || i >= len(s.opts) || i == s.selected {
		return
	}
	s.selected = i
	s.refresh()
	if notify && s.onChange != nil {
		s.onChange(s.opts[i].Value)
	}
}

func (s *Segmented) refresh() {
	if s.root == nil {
		return
	}
	for i, box := range s.boxes {
		selected := i == s.selected
		label := s.labels[i]
		if selected {
			bg := s.pal.CardActive
			if !s.pal.Dark {
				bg = s.pal.Popup
			}
			box.normal = bg
			box.hover = bg
			box.pressed = bg
			label.Color = s.pal.Fg
			label.FontSource = FontFor(s.pal.Theme.FontFamily, WeightSemiBold)
		} else {
			box.normal = color.NRGBA{}
			box.hover = s.pal.CardHover
			box.pressed = s.pal.CardActive
			label.Color = s.pal.Secondary
			label.FontSource = FontFor(s.pal.Theme.FontFamily, WeightMedium)
		}
		box.bg.FillColor = box.normal
		box.bg.Refresh()
		label.Refresh()
	}
}

// Selected returns the selected value.
func (s *Segmented) Selected() string {
	if s.selected < 0 || s.selected >= len(s.opts) {
		return ""
	}
	return s.opts[s.selected].Value
}

// SetSelected changes selection without firing onChange.
func (s *Segmented) SetSelected(value string) {
	for i, o := range s.opts {
		if o.Value == value {
			s.selectIndex(i, false)
			return
		}
	}
}

// SetDisabled toggles the control.
func (s *Segmented) SetDisabled(d bool) {
	s.disabled = d
	for _, b := range s.boxes {
		b.SetDisabled(d)
	}
}

// CreateRenderer implements fyne.Widget.
func (s *Segmented) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(s.root)
}

// MinSize returns the segmented control's minimum size.
func (s *Segmented) MinSize() fyne.Size {
	if s.root == nil {
		return fyne.Size{}
	}
	return s.root.MinSize()
}

// Resize sizes the control.
func (s *Segmented) Resize(size fyne.Size) {
	s.BaseWidget.Resize(size)
	if s.root != nil {
		s.root.Resize(size)
	}
}

// ---------------------------------------------------------------------------
// Label + value helper

// ValueLabel is a right-aligned secondary numeric readout for sliders.
func ValueLabel(pal Palette, text string, width float32) *canvas.Text {
	t := Text(pal, text, 12.5, WeightMedium, pal.Secondary)
	t.Alignment = fyne.TextAlignTrailing
	return t
}

// FixedText returns a text object constrained to a fixed width so changing
// values do not shift the surrounding layout. The text is aligned within the
// fixed box.
func FixedText(pal Palette, s string, size float32, weight FontWeight, col color.Color, width float32, align fyne.TextAlign) *fyne.Container {
	t := Text(pal, s, size, weight, col)
	t.Alignment = align
	return Fill(t, width, 16)
}

// WrappedText lays out text as manually broken lines no wider than maxW DIPs.
// It is used instead of a wrapping widget.Label where the surrounding layout
// needs deterministic heights (popups and custom settings cards).
func WrappedText(pal Palette, s string, size float32, weight FontWeight, col color.Color, maxW float32) *fyne.Container {
	font := FontFor(pal.Theme.FontFamily, weight)
	drv := fyne.CurrentApp().Driver()
	measure := func(v string) float32 {
		if drv == nil {
			return 0
		}
		sz, _ := drv.RenderedTextSize(v, size, fyne.TextStyle{}, font)
		return sz.Width
	}
	var lines []string
	for _, para := range strings.Split(s, "\n") {
		words := strings.Fields(para)
		if len(words) == 0 {
			lines = append(lines, "")
			continue
		}
		cur := words[0]
		for _, w := range words[1:] {
			cand := cur + " " + w
			if measure(cand) <= maxW {
				cur = cand
			} else {
				lines = append(lines, cur)
				cur = w
			}
		}
		lines = append(lines, cur)
	}
	objs := make([]fyne.CanvasObject, 0, len(lines))
	for _, ln := range lines {
		objs = append(objs, Text(pal, ln, size, weight, col))
	}
	return Col(3, objs...)
}
