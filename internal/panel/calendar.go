package panel

import (
	"fmt"
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"focusflow/internal/ui"
)

const (
	calWidth = float32(320)
	calCellW = float32(44)
	calCellH = float32(34)
	calGap   = float32(2)
)

type calendarUI struct {
	p     *Panel
	ps    *popupState
	pal   ui.Palette
	title *canvas.Text
	grid  *fyne.Container
	info  *canvas.Text
	rel   *canvas.Text
	week  *canvas.Text

	year     int
	month    time.Month
	selected time.Time
	today    time.Time
}

func (p *Panel) buildCalendarPopup(ps *popupState) fyne.CanvasObject {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	cu := &calendarUI{
		p: p, ps: ps, pal: ps.pal,
		year: today.Year(), month: today.Month(),
		selected: today, today: today,
	}
	pal := ps.pal

	cu.title = ui.Text(pal, "", 16, ui.WeightSemiBold, pal.Fg)
	todayBtn := ui.Button(pal, "Today", "", ui.ButtonGhost, ui.ButtonSmall, func() {
		cu.year, cu.month = cu.today.Year(), cu.today.Month()
		cu.selected = cu.today
		cu.rebuild()
	})
	prev := ui.IconButton(pal, "chevron-left", 15, ui.ButtonGhost, func() {
		d := time.Date(cu.year, cu.month, 1, 0, 0, 0, 0, time.Local).AddDate(0, -1, 0)
		cu.year, cu.month = d.Year(), d.Month()
		cu.rebuild()
	})
	next := ui.IconButton(pal, "chevron-right", 15, ui.ButtonGhost, func() {
		d := time.Date(cu.year, cu.month, 1, 0, 0, 0, 0, time.Local).AddDate(0, 1, 0)
		cu.year, cu.month = d.Year(), d.Month()
		cu.rebuild()
	})
	header := ui.Between(cu.title, ui.Row(2, todayBtn, prev, next))

	// Weekday header (Monday first).
	names := []string{"Mo", "Tu", "We", "Th", "Fr", "Sa", "Su"}
	wdCells := make([]fyne.CanvasObject, 0, 7)
	for _, n := range names {
		col := pal.Secondary
		if n == "Sa" || n == "Su" {
			col = pal.Tertiary
		}
		t := ui.Text(pal, n, 11.2, ui.WeightSemiBold, col)
		wdCells = append(wdCells, ui.Fill(container.NewCenter(t), calCellW, 18))
	}
	weekdays := ui.Row(calGap, wdCells...)

	cu.grid = ui.Col(calGap)
	cu.info = ui.Text(pal, "", 12.8, ui.WeightSemiBold, pal.Fg)
	cu.rel = ui.Text(pal, "", 11.5, ui.WeightRegular, pal.Secondary)
	cu.week = ui.Text(pal, "", 11.3, ui.WeightMedium, pal.Secondary)
	weekBadge := ui.Surface(pal, pal.Card, pal.BorderSoft, 1, 8, 9, 4, cu.week)
	infoRow := ui.Between(ui.Col(1, cu.info, cu.rel), weekBadge)

	divider := ui.Divider(pal, false, 1)
	content := ui.Col(8, header, ui.Col(4, weekdays, cu.grid), ui.Inset(divider, 4, 0, 4, 0), ui.Inset(infoRow, 2, 0, 2, 0))

	cu.rebuild()
	ps.size(calWidth, content.MinSize().Height)
	return content
}

func (cu *calendarUI) rebuild() {
	pal := cu.pal
	monthStart := time.Date(cu.year, cu.month, 1, 0, 0, 0, 0, time.Local)
	cu.title.Text = monthStart.Format("January 2006")
	cu.title.Refresh()

	// Monday-based offset of the first day of the month.
	offset := (int(monthStart.Weekday()) + 6) % 7
	gridStart := monthStart.AddDate(0, 0, -offset)
	selY, selM, selD := cu.selected.Date()
	todayY, todayM, todayD := cu.today.Date()

	accentFill := pal.Accent
	accentHover := ui.Lighten(pal.Accent, 0.10)
	accentPress := ui.Darken(pal.Accent, 0.08)
	todayFill := ui.Mix(pal.Popup, pal.Accent, 0.24)
	todayHover := ui.Mix(pal.Popup, pal.Accent, 0.32)
	hover := ui.WithAlpha(pal.Fg, 22)

	rows := make([]fyne.CanvasObject, 0, 6)
	for w := 0; w < 6; w++ {
		cells := make([]fyne.CanvasObject, 0, 7)
		for d := 0; d < 7; d++ {
			date := gridStart.AddDate(0, 0, w*7+d)
			y, m, day := date.Date()
			inMonth := m == cu.month && y == cu.year
			isSelected := y == selY && m == selM && day == selD
			isToday := y == todayY && m == todayM && day == todayD

			txtCol := pal.Fg
			weight := ui.WeightMedium
			var normal, hov, press color.NRGBA
			text := ui.Text(pal, fmt.Sprintf("%d", day), 12.5, weight, txtCol)
			switch {
			case isSelected:
				normal, hov, press = accentFill, accentHover, accentPress
				text.Color = pal.OnAccent
				text.TextSize = 12.8
			case isToday:
				normal, hov, press = todayFill, todayHover, accentPress
				text.Color = pal.Accent
				text.FontSource = ui.FontFor(pal.Theme.FontFamily, ui.WeightSemiBold)
			case !inMonth:
				text.Color = pal.Tertiary
				text.FontSource = ui.FontFor(pal.Theme.FontFamily, ui.WeightRegular)
				hov, press = ui.WithAlpha(pal.Fg, 14), ui.WithAlpha(pal.Fg, 22)
			default:
				hov, press = hover, ui.WithAlpha(pal.Fg, 34)
			}
			box := ui.NewTapBox(pal, ui.Fill(container.NewCenter(text), calCellW, calCellH), normal, hov, press, 9, nil)
			box.SetOnTap(func() {
				cu.selected = date
				cu.year, cu.month = date.Year(), date.Month()
				cu.rebuild()
			})
			cells = append(cells, box)
		}
		rows = append(rows, ui.Row(calGap, cells...))
	}
	cu.grid.Objects = rows
	cu.grid.Refresh()

	cu.info.Text = cu.selected.Format("Monday, 2 January 2006")
	cu.info.Refresh()
	cu.rel.Text = relativeDayLabel(cu.today, cu.selected)
	cu.rel.Refresh()
	_, wk := cu.selected.ISOWeek()
	cu.week.Text = fmt.Sprintf("Week %d", wk)
	cu.week.Refresh()
}

// relativeDayLabel describes the selected date relative to today.
func relativeDayLabel(today, selected time.Time) string {
	ty, tm, td := today.Date()
	sy, sm, sd := selected.Date()
	a := time.Date(ty, tm, td, 0, 0, 0, 0, time.UTC)
	b := time.Date(sy, sm, sd, 0, 0, 0, 0, time.UTC)
	days := int(b.Sub(a) / (24 * time.Hour))
	switch days {
	case 0:
		return "Today"
	case 1:
		return "Tomorrow"
	case -1:
		return "Yesterday"
	}
	if days > 1 {
		return fmt.Sprintf("In %d days", days)
	}
	return fmt.Sprintf("%d days ago", -days)
}
