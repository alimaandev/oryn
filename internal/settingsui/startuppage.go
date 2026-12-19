package settingsui

import (
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"focusflow/internal/platform"
	"focusflow/internal/ui"
)

func pageStartup(s *Settings, pal ui.Palette) page {
	w := bodyW

	// --- Sign-in launch ---------------------------------------------------
	startupOn := platform.IsStartupEnabled()
	startupCard := card(pal, w,
		switchRow(pal, w, "Start FocusFlow when I sign in",
			"Registers FocusFlow as a startup item for your Windows account. The panel appears automatically after sign-in.",
			startupOn, func(on bool) {
				if err := platform.SetStartup(on); err != nil {
					s.startupErr = "Couldn't update startup: " + err.Error()
				} else {
					s.startupErr = ""
				}
				s.Rebuild()
			}),
	)
	var startupObjs []fyne.CanvasObject
	startupObjs = append(startupObjs, startupCard)
	if s.startupErr != "" {
		startupObjs = append(startupObjs, noteCard(pal, w, "info", s.startupErr))
	}
	if cmd, err := platform.StartupCommand(); err == nil && cmd != "" {
		startupObjs = append(startupObjs, noteCard(pal, w, "rocket", "Startup command: "+cmd+" --autostart"))
	} else {
		startupObjs = append(startupObjs, noteCard(pal, w, "rocket", "The startup entry runs focusflow.exe --autostart from your user account's Run key. Turning the switch off removes it cleanly."))
	}

	// --- Application control ---------------------------------------------
	restartRow := row(pal, w, "Restart FocusFlow",
		"Saves everything, closes the panel and settings, then launches a fresh instance.",
		ui.Button(pal, "Restart", "restart", ui.ButtonSecondary, ui.ButtonMedium, func() { s.host.Restart() }))
	quitRow := row(pal, w, "Quit FocusFlow",
		"Stops the panel and background monitors. You can start it again from the Start Menu or by running focusflow.exe.",
		ui.Button(pal, "Quit", "power", ui.ButtonDanger, ui.ButtonMedium, func() { s.host.Quit() }))
	appCard := card(pal, w, restartRow, quitRow)

	// --- Data -------------------------------------------------------------
	dataPath := s.host.DataPath()
	openFolder := ui.Button(pal, "Open Folder", "folder", ui.ButtonSecondary, ui.ButtonMedium, func() {
		if dataPath != "" {
			_ = platform.OpenFolder(filepath.Dir(dataPath))
		}
	})
	dataRow := row(pal, w, "Settings database", "SQLite file: "+dataPath, openFolder)

	// Reset needs an inline confirmation step.
	resetSlot := container.NewStack(ui.Gap(0, 0))
	var showIdle func()
	showConfirm := func() {
		cancel := ui.Button(pal, "Cancel", "", ui.ButtonSecondary, ui.ButtonSmall, func() { showIdle() })
		confirm := ui.Button(pal, "Reset Everything", "trash", ui.ButtonDangerSolid, ui.ButtonSmall, func() {
			s.host.ResetAll()
			s.startupErr = ""
			*draftPtr(s) = shortcutDraft{}
			s.Rebuild()
		})
		resetSlot.Objects = []fyne.CanvasObject{ui.Row(8, cancel, confirm)}
		resetSlot.Refresh()
	}
	showIdle = func() {
		resetSlot.Objects = []fyne.CanvasObject{ui.Button(pal, "Reset…", "trash", ui.ButtonDanger, ui.ButtonSmall, func() { showConfirm() })}
		resetSlot.Refresh()
	}
	showIdle()
	resetRow := rowControl(pal, w, "Reset all settings",
		"Restores the default panel, widgets, theme and pinned apps, and removes custom shortcuts. This cannot be undone.",
		170, ui.Fill(resetSlot, 170, 32))

	dataCard := card(pal, w, dataRow, resetRow)

	privacy := noteCard(pal, w, "lock", "Everything FocusFlow stores stays on this PC. The app makes no network requests and has no telemetry.")

	body := ui.Col(20,
		section(pal, "Launch at Sign-in", ui.Col(8, startupObjs...)),
		section(pal, "Application", appCard),
		section(pal, "Data & Reset", ui.Col(8, dataCard, privacy)),
		ui.Gap(1, 6),
	)
	return page{
		title:    "Startup",
		subtitle: "Sign-in launch, restart and local data",
		body:     body,
	}
}

func draftPtr(s *Settings) *shortcutDraft { return &s.draft }
