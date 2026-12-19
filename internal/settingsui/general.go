package settingsui

import (
	"net/url"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"focusflow/internal/launcher"
	"focusflow/internal/model"
	"focusflow/internal/ui"
)

type shortcutDraft struct {
	editing  string // shortcut id, empty when adding
	name     string
	target   string
	args     string
	icon     string
	err      string
	formOpen bool
}

var monoPalette = []string{"#0A84FF", "#8B7CF6", "#F97316", "#34D399", "#F472B6", "#2DD4BF", "#F5B942", "#FB7185"}

func monoColor(i int) string {
	if i < 0 {
		i = -i
	}
	return monoPalette[i%len(monoPalette)]
}

func pageGeneral(s *Settings, pal ui.Palette) page {
	cfg := s.cfg
	w := bodyW
	draft := &s.draft

	// --- Behaviour -------------------------------------------------------
	beh := card(pal, w,
		switchRow(pal, w, "Confirm destructive power actions",
			"When enabled, shutting down, restarting, signing out and sleeping ask for confirmation first.",
			cfg.General.ConfirmPower, func(on bool) {
				s.host.ApplyConfig(func(c *model.Config) { c.General.ConfirmPower = on })
			}),
		switchRow(pal, w, "Smooth transitions",
			"Animate hover feedback and live meters. Turn off for the most frugal rendering.",
			cfg.General.Animations, func(on bool) {
				s.host.ApplyConfig(func(c *model.Config) { c.General.Animations = on })
			}),
		switchRow(pal, w, "Include built-in Windows apps",
			"Adds Calculator, Notepad, Task Manager and other inbox tools to the launcher alongside Start Menu shortcuts.",
			cfg.General.IncludeSystemApps, func(on bool) {
				s.host.ApplyConfig(func(c *model.Config) { c.General.IncludeSystemApps = on })
				s.Rebuild()
			}),
	)

	// --- Pinned apps -----------------------------------------------------
	pins := s.host.Pinned()
	mgr := s.host.Launcher()
	var pinRows []fyne.CanvasObject
	if len(pins) == 0 {
		pinRows = append(pinRows, rowText(pal, w, "No pinned apps yet",
			"Open the launcher, right-click an app and choose Pin to Panel — or pick one from the list below."))
	}
	for i, id := range pins {
		i, id := i, id
		app, ok := mgr.Lookup(id)
		name := id
		sub := "Application"
		if ok {
			name = app.Name
			sub = launcher.SourceLabel(app.Source)
		}
		left := ui.Row(11, ui.Monogram(pal, name, ui.Color(monoColor(i)), 30),
			ui.Col(1, ui.Text(pal, name, 13.2, ui.WeightMedium, pal.Fg), ui.Text(pal, sub, 11.4, ui.WeightRegular, pal.Secondary)))
		up := ui.IconButton(pal, "arrow-up", 14, ui.ButtonGhost, func() {
			s.movePin(id, -1)
		})
		if i == 0 {
			up.SetDisabled(true)
		}
		down := ui.IconButton(pal, "arrow-down", 14, ui.ButtonGhost, func() {
			s.movePin(id, 1)
		})
		if i == len(pins)-1 {
			down.SetDisabled(true)
		}
		remove := ui.IconButton(pal, "close", 13, ui.ButtonGhost, func() {
			s.removePin(id)
		})
		pinRows = append(pinRows, ui.Inset(ui.Between(left, ui.Row(2, up, down, remove)), 8, 16, 8, 16))
	}
	pinCard := card(pal, w, pinRows...)

	addPinRow := buildAddPinRow(s, pal, w, mgr, pins)

	// --- Custom shortcuts ------------------------------------------------
	shortcuts := s.host.Shortcuts()
	var scRows []fyne.CanvasObject
	for i, sc := range shortcuts {
		sc := sc
		i := i
		name := sc.Name
		if name == "" {
			name = "Shortcut"
		}
		detail := sc.Target
		if sc.Args != "" {
			detail += " " + sc.Args
		}
		left := ui.Row(11, ui.Monogram(pal, name, ui.Color(monoColor(i+3)), 30),
			ui.Fill(ui.Col(1, ui.Text(pal, name, 13.2, ui.WeightMedium, pal.Fg), ui.Text(pal, detail, 11.4, ui.WeightRegular, pal.Secondary)), w-200, 0))
		edit := ui.IconButton(pal, "edit", 14, ui.ButtonGhost, func() {
			draft.editing = sc.ID
			draft.name = sc.Name
			draft.target = sc.Target
			draft.args = sc.Args
			draft.icon = sc.Icon
			draft.err = ""
			draft.formOpen = true
			s.Rebuild()
		})
		del := ui.IconButton(pal, "trash", 14, ui.ButtonGhost, func() {
			items := s.host.Shortcuts()
			out := items[:0]
			for _, it := range items {
				if it.ID != sc.ID {
					out = append(out, it)
				}
			}
			s.host.SetShortcuts(out)
			if draft.editing == sc.ID {
				*draft = shortcutDraft{}
			}
			s.Rebuild()
		})
		scRows = append(scRows, ui.Inset(ui.Between(left, ui.Row(2, edit, del)), 8, 16, 8, 16))
	}
	if len(scRows) == 0 {
		scRows = append(scRows, rowText(pal, w, "No custom shortcuts",
			"Add a program, document, folder or website so it shows up in launcher search and can be pinned to the panel."))
	}

	// --- Shortcut form ---------------------------------------------------
	formCard := buildShortcutForm(s, pal, w)

	body := ui.Col(20,
		section(pal, "Behaviour", beh),
		section(pal, "Pinned Apps", ui.Col(8, ui.Inset(pinCard, 0, 0, 0, 0), addPinRow,
			ui.Inset(ui.WrappedText(pal, "Pinned apps appear in the Pinned Apps widget. Reorder them here or remove ones you no longer need.", 11.4, ui.WeightRegular, pal.Tertiary, w-32), 0, 4, 0, 4))),
		section(pal, "Custom Shortcuts", ui.Col(8, ui.Inset(card(pal, w, scRows...), 0, 0, 0, 0), formCard)),
		ui.Gap(1, 6),
	)

	return page{
		title:    "General",
		subtitle: "Behaviour, pinned apps and launcher shortcuts",
		body:     body,
	}
}

func (s *Settings) movePin(id string, delta int) {
	pins := s.host.Pinned()
	idx := -1
	for i, p := range pins {
		if p == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return
	}
	j := idx + delta
	if j < 0 || j >= len(pins) {
		return
	}
	pins[idx], pins[j] = pins[j], pins[idx]
	s.host.SetPinned(pins)
	s.Rebuild()
}

func (s *Settings) removePin(id string) {
	pins := s.host.Pinned()
	out := pins[:0]
	for _, p := range pins {
		if p != id {
			out = append(out, p)
		}
	}
	s.host.SetPinned(out)
	s.Rebuild()
}

// buildAddPinRow lets the user pin any indexed app without opening the launcher.
func buildAddPinRow(s *Settings, pal ui.Palette, w float32, mgr *launcher.Manager, pins []string) fyne.CanvasObject {
	pinned := map[string]bool{}
	for _, id := range pins {
		pinned[id] = true
	}
	apps := mgr.Apps()
	candidates := make([]launcher.App, 0, len(apps))
	for _, a := range apps {
		if !pinned[a.ID] {
			candidates = append(candidates, a)
		}
	}
	if len(candidates) == 0 {
		return ui.Gap(0, 0)
	}
	// Show up to eight candidates in a searchable picker.
	var pick *widget.Select
	names := make([]string, 0, len(candidates))
	byName := map[string]launcher.App{}
	for _, a := range candidates {
		label := a.Name
		if _, dup := byName[label]; dup {
			label = a.Name + " (" + launcher.SourceLabel(a.Source) + ")"
		}
		byName[label] = a
		names = append(names, label)
	}
	pick = widget.NewSelect(names, nil)
	pick.PlaceHolder = "Choose an app to pin…"
	pickThemeWrap := container.NewThemeOverride(pick, ui.NewAppTheme(pal))
	pickW := float32(270)
	addBtn := ui.Button(pal, "Pin App", "pin", ui.ButtonSecondary, ui.ButtonSmall, func() {
		if pick.Selected == "" {
			return
		}
		app, ok := byName[pick.Selected]
		if !ok {
			return
		}
		ids := append(append([]string(nil), pins...), app.ID)
		s.host.SetPinned(ids)
		s.Rebuild()
	})
	rowContent := ui.Row(10, ui.Fill(pickThemeWrap, pickW, 0), addBtn)
	return ui.Inset(ui.Fill(rowContent, w, 0), 0, 0, 0, 0)
}

// buildShortcutForm renders the collapsible add/edit shortcut form.
func buildShortcutForm(s *Settings, pal ui.Palette, w float32) fyne.CanvasObject {
	draft := &s.draft
	innerW := w - 32
	if !draft.formOpen {
		btn := ui.Button(pal, "New Shortcut", "plus", ui.ButtonSoft, ui.ButtonMedium, func() {
			*draft = shortcutDraft{formOpen: true}
			s.Rebuild()
		})
		content := ui.Fill(ui.Between(
			ui.Col(2, ui.Text(pal, "Add your own launcher entries", 13.2, ui.WeightMedium, pal.Fg),
				ui.Text(pal, "Point to an .exe, .lnk, folder, document or website.", 11.6, ui.WeightRegular, pal.Secondary)),
			btn), innerW, 0)
		return ui.Fill(ui.Surface(pal, pal.Card, pal.BorderSoft, 1, 14, 16, 12, content), w, 0)
	}

	editing := draft.editing != ""
	title := "New Shortcut"
	if editing {
		title = "Edit Shortcut"
	}
	entry := func(value, placeholder string, set func(string)) *widget.Entry {
		e := widget.NewEntry()
		e.PlaceHolder = placeholder
		e.Text = value
		e.OnChanged = set
		return e
	}
	c1 := float32(240)
	c2 := innerW - c1 - 12
	cell := func(label string, e fyne.CanvasObject, width float32) fyne.CanvasObject {
		return ui.Fill(ui.Col(4, ui.Text(pal, label, 11.6, ui.WeightMedium, pal.Secondary), inputField(pal, e, width, 40)), width, 0)
	}
	nameE := entry(draft.name, "e.g. GitHub Desktop", func(v string) { draft.name = v; draft.err = "" })
	targetE := entry(draft.target, "C:\\Path\\To\\App.exe, a folder or https://…", func(v string) { draft.target = v; draft.err = "" })
	argsE := entry(draft.args, "Optional command-line arguments", func(v string) { draft.args = v })
	iconE := entry(draft.icon, "Optional .exe, .dll or .ico for the icon", func(v string) { draft.icon = v })
	grid := ui.Col(10,
		ui.Row(12, cell("Name", nameE, c1), cell("Target", targetE, c2)),
		ui.Row(12, cell("Arguments", argsE, c1), cell("Icon source", iconE, c2)),
	)

	saveLabel := "Add Shortcut"
	if editing {
		saveLabel = "Save Changes"
	}
	saveBtn := ui.Button(pal, saveLabel, "check", ui.ButtonPrimary, ui.ButtonMedium, func() {
		s.saveShortcutDraft()
	})
	cancelBtn := ui.Button(pal, "Cancel", "", ui.ButtonGhost, ui.ButtonMedium, func() {
		*draft = shortcutDraft{}
		s.Rebuild()
	})
	statusW := innerW - 300
	if statusW < 150 {
		statusW = 150
	}
	status := ui.Text(pal, "", 11.8, ui.WeightMedium, pal.Danger)
	status.Alignment = fyne.TextAlignTrailing
	if draft.err != "" {
		status.Text = draft.err
	} else {
		status = ui.Text(pal, "Saved shortcuts are searchable in the launcher immediately.", 11.6, ui.WeightRegular, pal.Secondary)
		status.Alignment = fyne.TextAlignTrailing
	}
	btns := ui.Row(8, cancelBtn, saveBtn)
	footer := ui.Between(ui.Fill(status, statusW, 16), btns)

	content := ui.Col(12,
		ui.Between(ui.Text(pal, title, 14.2, ui.WeightSemiBold, pal.Fg),
			ui.Text(pal, "Targets are launched through Windows ShellExecute", 11.4, ui.WeightRegular, pal.Tertiary)),
		grid,
		footer,
	)
	return ui.Fill(ui.Surface(pal, ui.Mix(pal.Card, pal.Accent, 0.035), pal.BorderSoft, 1, 14, 16, 14, content), w, 0)
}

func (s *Settings) saveShortcutDraft() {
	draft := &s.draft
	target := strings.TrimSpace(draft.target)
	if target == "" {
		draft.err = "Enter a program, folder or URL"
		s.Rebuild()
		return
	}
	// Accept bare domains such as example.com by treating them as https URLs.
	lower := strings.ToLower(target)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") {
		if _, err := url.ParseRequestURI(target); err != nil {
			draft.err = "That URL doesn't look valid"
			s.Rebuild()
			return
		}
	}
	name := strings.TrimSpace(draft.name)
	sc := model.CustomShortcut{
		ID:     draft.editing,
		Name:   name,
		Target: target,
		Args:   strings.TrimSpace(draft.args),
		Icon:   strings.TrimSpace(draft.icon),
	}
	if sc.ID == "" {
		sc.ID = model.NewShortcutID()
	}
	items := s.host.Shortcuts()
	replaced := false
	for i := range items {
		if items[i].ID == sc.ID {
			items[i] = sc
			replaced = true
			break
		}
	}
	if !replaced {
		items = append(items, sc)
	}
	s.host.SetShortcuts(items)
	*draft = shortcutDraft{}
	s.Rebuild()
}
