package panel

import (
	"fmt"
	"image"
	"image/color"
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"focusflow/internal/launcher"
	"focusflow/internal/platform"
	"focusflow/internal/ui"
)

const (
	launcherWidth   = float32(560)
	launcherRowH    = float32(48)
	launcherRowGap  = float32(2)
	launcherMaxRows = 7
	launcherMaxHits = 40
)

// searchEntry is a Fyne entry that lets the launcher intercept navigation keys.
type searchEntry struct {
	widget.Entry
	onKey func(*fyne.KeyEvent) bool
}

func newSearchEntry() *searchEntry {
	e := &searchEntry{}
	e.ExtendBaseWidget(e)
	return e
}

// TypedKey implements fyne.Focusable via the embedded entry, with a hook that
// can consume keys before the entry does.
func (e *searchEntry) TypedKey(ev *fyne.KeyEvent) {
	if e.onKey != nil && e.onKey(ev) {
		return
	}
	e.Entry.TypedKey(ev)
}

type launcherRow struct {
	app launcher.App
	box *ui.TapBox
}

type launcherUI struct {
	p      *Panel
	ps     *popupState
	pal    ui.Palette
	width  float32
	entry  *searchEntry
	clear  *ui.TapBox
	scroll *container.Scroll
	list   *fyne.Container
	rows   []*launcherRow

	results  []launcher.App
	selected int
	query    string
	listH    float32
	totalH   float32

	footerInfo *fyne.Container
	openBtn    *ui.TapBox
	pinBtn     *ui.TapBox
	unpinBtn   *ui.TapBox
	editBtn    *ui.TapBox
	pinSlot    *fyne.Container
	actions    *fyne.Container
}

func (p *Panel) buildLauncherPopup(ps *popupState) fyne.CanvasObject {
	lu := &launcherUI{p: p, ps: ps, pal: ps.pal, width: launcherWidth, selected: 0}
	pal := ps.pal
	w := lu.width

	// --- Search field -----------------------------------------------------
	lu.entry = newSearchEntry()
	lu.entry.PlaceHolder = "Search apps and shortcuts"
	lu.entry.OnChanged = func(s string) {
		lu.query = s
		lu.selected = 0
		if s != "" {
			lu.clear.Show()
		} else {
			lu.clear.Hide()
		}
		lu.rebuild()
	}
	lu.entry.onKey = func(ev *fyne.KeyEvent) bool {
		switch ev.Name {
		case fyne.KeyDown:
			lu.moveSelection(1)
			return true
		case fyne.KeyUp:
			lu.moveSelection(-1)
			return true
		case fyne.KeyReturn, fyne.KeyEnter:
			lu.openSelected()
			return true
		case fyne.KeyEscape:
			p.closePopup(true)
			return true
		}
		return false
	}
	ps.focus = lu.entry
	searchIcon := ui.IconImage("search", pal.Secondary, 18)
	lu.clear = ui.IconButton(pal, "close", 12, ui.ButtonGhost, func() {
		if lu.entry.Text != "" {
			lu.entry.SetText("")
		}
		if c := p.popupWin.Canvas(); c != nil {
			c.Focus(lu.entry)
		}
	})
	lu.clear.Hide()
	hint := ui.Surface(pal, pal.Track, color.NRGBA{}, 0, 6, 7, 3, ui.Text(pal, "esc", 10.5, ui.WeightSemiBold, pal.Secondary))
	fieldTheme := container.NewThemeOverride(lu.entry, ui.NewAppTheme(pal).Flat().TextSize(15.5))
	entryW := w - 24 - 18 - 10 - 10 - 24 - 10 - hint.MinSize().Width
	if entryW < 100 {
		entryW = 100
	}
	fieldRow := ui.Row(10, searchIcon, ui.Fill(fieldTheme, entryW, 0), lu.clear, hint)
	searchRow := ui.Surface(pal, pal.Card, pal.BorderSoft, 1, 12, 12, 9, fieldRow)

	// --- Results ----------------------------------------------------------
	lu.list = container.NewStack(ui.Gap(0, 0))

	// --- Footer -----------------------------------------------------------
	lu.footerInfo = container.NewStack(ui.Gap(0, 0))
	lu.openBtn = ui.Button(pal, "Open", "external", ui.ButtonPrimary, ui.ButtonSmall, func() { lu.openSelected() })
	lu.pinBtn = ui.Button(pal, "Pin", "pin", ui.ButtonSecondary, ui.ButtonSmall, func() { lu.togglePinSelected() })
	lu.unpinBtn = ui.Button(pal, "Unpin", "pin-filled", ui.ButtonSecondary, ui.ButtonSmall, func() { lu.togglePinSelected() })
	lu.unpinBtn.Hide()
	lu.pinSlot = container.NewStack(lu.pinBtn, lu.unpinBtn)
	lu.editBtn = ui.Button(pal, "Edit", "edit", ui.ButtonGhost, ui.ButtonSmall, func() { lu.editSelected() })
	lu.editBtn.Hide()
	lu.actions = ui.Row(6, lu.editBtn, lu.pinSlot, lu.openBtn)
	footer := ui.Between(lu.footerInfo, lu.actions)

	content := ui.Col(8, searchRow, lu.list, footer)
	ps.size(w, content.MinSize().Height+6)
	ps.onClose(func() { lu.rows = nil; lu.results = nil })
	lu.rebuild()
	return content
}

// rebuild re-runs the search and updates rows, footer and popup height.
func (lu *launcherUI) rebuild() {
	p := lu.p
	w := lu.width
	all := p.ctrl.Launcher().Search(lu.query)
	if len(all) > launcherMaxHits {
		all = all[:launcherMaxHits]
	}
	lu.results = all
	if len(lu.results) == 0 {
		lu.selected = -1
	} else if lu.selected < 0 || lu.selected >= len(lu.results) {
		lu.selected = 0
	}

	if len(lu.results) == 0 {
		lu.rows = lu.rows[:0]
		lu.scroll = nil
		empty := lu.emptyState()
		lu.listH = empty.MinSize().Height
		lu.totalH = lu.listH
		lu.list.Objects = []fyne.CanvasObject{ui.Fill(empty, w, lu.listH)}
	} else {
		rows := make([]fyne.CanvasObject, 0, len(lu.results))
		lu.rows = make([]*launcherRow, 0, len(lu.results))
		for i, app := range lu.results {
			r := lu.rowFor(app, i)
			lu.rows = append(lu.rows, r)
			rows = append(rows, r.box)
		}
		lu.totalH = float32(len(lu.results))*launcherRowH + float32(len(lu.results)-1)*launcherRowGap
		n := len(lu.results)
		if n > launcherMaxRows {
			n = launcherMaxRows
		}
		lu.listH = float32(n)*launcherRowH + float32(n-1)*launcherRowGap
		listCol := ui.Col(launcherRowGap, rows...)
		lu.scroll = container.NewVScroll(listCol)
		lu.scroll.SetMinSize(fyne.NewSize(w, lu.listH))
		lu.list.Objects = []fyne.CanvasObject{ui.Fill(lu.scroll, w, lu.listH)}
	}
	lu.list.Refresh()
	lu.applySelection(true)
	lu.updateFooter()
	if lu.ps.inner != nil {
		lu.ps.fitHeight()
	}
}

func (lu *launcherUI) rowFor(app launcher.App, idx int) *launcherRow {
	p := lu.p
	pal := lu.pal
	w := lu.width
	const iconSz = float32(34)

	placeholder := p.appPlaceholder(app.Name, iconSz)
	iconSlot := ui.Slot(placeholder, iconSz, iconSz)

	drv := fyne.CurrentApp().Driver()
	name := ui.Text(pal, fitText(drv, pal, app.Name, 13.6, ui.WeightSemiBold, w-150), 13.6, ui.WeightSemiBold, pal.Fg)
	sub := ui.Text(pal, launcher.SourceLabel(app.Source), 11.6, ui.WeightRegular, pal.Secondary)
	texts := ui.Col(1, name, sub)

	badge := ui.IconImage("pin-filled", pal.Accent, 13)
	badge.Hide()
	if p.isPinned(app.ID) {
		badge.Show()
	}
	inner := ui.Row(12, iconSlot, texts, layout.NewSpacer(), badge)
	rowContent := ui.Fill(ui.Inset(inner, 6, 13, 6, 13), w, launcherRowH)

	selFill := ui.Mix(pal.Card, pal.Accent, 0.30)
	pressFill := ui.Mix(pal.Card, pal.Accent, 0.38)
	box := ui.NewTapBox(pal, rowContent, color.NRGBA{}, selFill, pressFill, 10, func() { lu.launchIndex(idx) })
	box.SetHoverIn(func() {
		if lu.selected != idx {
			lu.selected = idx
			lu.applySelection(false)
			lu.updateFooter()
		}
	})
	box.SetSecondaryTap(func(*fyne.PointEvent) {
		cx, cy := platform.CursorPos()
		p.showAppMenu(app, cx, cy)
	})

	p.loadAppIcon(app, func(img image.Image) {
		if lu.ps.closed || len(iconSlot.Objects) == 0 {
			return
		}
		iconSlot.Objects[0] = ui.AppIcon(img, iconSz, 7)
		iconSlot.Refresh()
	})
	return &launcherRow{app: app, box: box}
}

func (lu *launcherUI) emptyState() fyne.CanvasObject {
	pal := lu.pal
	w := lu.width
	drv := fyne.CurrentApp().Driver()
	title := "No results"
	q := strings.TrimSpace(lu.query)
	if q != "" {
		title = fmt.Sprintf("No results for “%s”", fitText(drv, pal, q, 13.8, ui.WeightSemiBold, w-140))
	}
	sub := "Try a different name, or add a shortcut in Settings."
	icon := ui.IconImage("search", pal.Secondary, 24)
	return ui.Inset(ui.Col(8,
		container.NewCenter(icon),
		container.NewCenter(ui.Text(pal, title, 13.8, ui.WeightSemiBold, pal.Fg)),
		container.NewCenter(ui.Text(pal, sub, 12, ui.WeightRegular, pal.Secondary)),
	), 32, 16, 30, 16)
}

func (lu *launcherUI) applySelection(scrollIntoView bool) {
	selFill := ui.Mix(lu.pal.Card, lu.pal.Accent, 0.30)
	for i, r := range lu.rows {
		if i == lu.selected {
			r.box.SetFill(selFill)
		} else {
			r.box.SetFill(color.NRGBA{})
		}
	}
	if !scrollIntoView || lu.scroll == nil || lu.selected < 0 {
		return
	}
	stride := launcherRowH + launcherRowGap
	top := float32(lu.selected) * stride
	bottom := top + launcherRowH
	off := lu.scroll.Offset.Y
	if top < off {
		off = top
	} else if bottom > off+lu.listH {
		off = bottom - lu.listH
	}
	maxOff := lu.totalH - lu.listH
	if off > maxOff {
		off = maxOff
	}
	if off < 0 {
		off = 0
	}
	lu.scroll.Offset = fyne.NewPos(0, off)
	lu.scroll.Refresh()
}

func (lu *launcherUI) moveSelection(delta int) {
	if len(lu.results) == 0 {
		return
	}
	n := len(lu.results)
	sel := lu.selected + delta
	if sel < 0 {
		sel = n - 1
	} else if sel >= n {
		sel = 0
	}
	lu.selected = sel
	lu.applySelection(true)
	lu.updateFooter()
}

func (lu *launcherUI) updateFooter() {
	pal := lu.pal
	drv := fyne.CurrentApp().Driver()
	w := lu.width - 300
	if w < 160 {
		w = 160
	}
	setInfo := func(objs ...fyne.CanvasObject) {
		lu.footerInfo.Objects = []fyne.CanvasObject{ui.Col(1, objs...)}
		lu.footerInfo.Refresh()
	}
	if lu.selected < 0 || lu.selected >= len(lu.results) {
		setInfo(
			ui.Text(pal, "Nothing selected", 12.6, ui.WeightSemiBold, pal.Fg),
			ui.Text(pal, "Type to search installed apps and shortcuts", 11.5, ui.WeightRegular, pal.Secondary),
		)
		lu.openBtn.SetDisabled(true)
		lu.pinSlot.Hide()
		lu.editBtn.Hide()
		lu.actions.Refresh()
		return
	}
	app := lu.results[lu.selected]
	name := fitText(drv, pal, app.Name, 12.6, ui.WeightSemiBold, w)
	detail := launcher.SourceLabel(app.Source) + "  ·  " + shortTarget(app)
	detail = fitText(drv, pal, detail, 11.5, ui.WeightRegular, w)
	setInfo(
		ui.Text(pal, name, 12.6, ui.WeightSemiBold, pal.Fg),
		ui.Text(pal, detail, 11.5, ui.WeightRegular, pal.Secondary),
	)
	lu.openBtn.SetDisabled(false)
	lu.pinSlot.Show()
	if lu.p.isPinned(app.ID) {
		lu.pinBtn.Hide()
		lu.unpinBtn.Show()
	} else {
		lu.unpinBtn.Hide()
		lu.pinBtn.Show()
	}
	lu.pinSlot.Refresh()
	if app.Source == "custom" {
		lu.editBtn.Show()
	} else {
		lu.editBtn.Hide()
	}
	lu.actions.Refresh()
}

func shortTarget(app launcher.App) string {
	switch app.Source {
	case "custom":
		t := strings.TrimSpace(app.Target)
		if t == "" {
			return "Shortcut"
		}
		return t
	case "system":
		base := app.Target
		if app.IconPath != "" {
			base = app.IconPath
		}
		return filepath.Base(base)
	default:
		if app.IconPath != "" {
			return filepath.Base(app.IconPath)
		}
		return filepath.Base(app.Target)
	}
}

func (lu *launcherUI) openSelected() {
	if lu.selected < 0 || lu.selected >= len(lu.results) {
		return
	}
	lu.launchIndex(lu.selected)
}

func (lu *launcherUI) launchIndex(i int) {
	if i < 0 || i >= len(lu.results) {
		return
	}
	lu.p.launchApp(lu.results[i])
}

func (lu *launcherUI) togglePinSelected() {
	if lu.selected < 0 || lu.selected >= len(lu.results) {
		return
	}
	app := lu.results[lu.selected]
	lu.p.togglePin(app)
	lu.rebuild()
}

func (lu *launcherUI) editSelected() {
	if lu.selected < 0 || lu.selected >= len(lu.results) {
		return
	}
	app := lu.results[lu.selected]
	if app.Source != "custom" {
		return
	}
	lu.p.closePopup(false)
	lu.p.ctrl.OpenSettings("shortcuts")
}
