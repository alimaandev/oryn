package settingsui

import (
	"fmt"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"focusflow/internal/model"
	"focusflow/internal/platform"
	"focusflow/internal/ui"
)

func pageAbout(s *Settings, pal ui.Palette) page {
	w := bodyW

	hero := ui.Row(20,
		ui.BrandMark(76),
		ui.Col(5,
			ui.Text(pal, "FocusFlow", 28, ui.WeightBold, pal.Fg),
			ui.Text(pal, "A calm, native desktop panel for Windows", 13.2, ui.WeightRegular, pal.Secondary),
			ui.Row(6,
				pill(pal, "VERSION "+model.Version, ui.Mix(pal.Card, pal.Accent, 0.22), pal.Accent),
				pill(pal, "GO + FYNE", ui.WithAlpha(pal.Fg, 20), pal.Secondary),
				pill(pal, "SQLITE", ui.WithAlpha(pal.Fg, 20), pal.Secondary),
				pill(pal, "WIN32 · WMI · CORE AUDIO", ui.WithAlpha(pal.Fg, 20), pal.Secondary),
			),
		),
	)

	appCount := 0
	if mgr := s.host.Launcher(); mgr != nil {
		appCount = mgr.Count()
	}
	shortcuts := len(s.host.Shortcuts())
	pins := len(s.host.Pinned())
	dataPath := s.host.DataPath()
	openFolder := ui.Button(pal, "Open Folder", "folder", ui.ButtonSecondary, ui.ButtonSmall, func() {
		if dataPath != "" {
			_ = platform.OpenFolder(filepath.Dir(dataPath))
		}
	})

	glance := card(pal, w,
		row(pal, w, "Version", "FocusFlow "+model.Version, nil),
		row(pal, w, "Platform", "Windows 10 / 11 (x64) with a native Win32 panel window", nil),
		row(pal, w, "Tech stack", "100% Go · Fyne v2.8.5 UI toolkit · SQLite persistence · native Win32, WMI, WLAN and Core Audio APIs", nil),
		row(pal, w, "Launcher index", fmt.Sprintf("%d apps indexed · %d pinned · %d custom shortcuts", appCount, pins, shortcuts), nil),
		row(pal, w, "Data folder", dataPath, openFolder),
	)

	limit := func(title, text string) fyne.CanvasObject {
		return rowText(pal, w, title, text)
	}
	limits := card(pal, w,
		limit("Frosted glass",
			"True real-time acrylic isn't available to a layered Fyne window on Windows. FocusFlow captures the desktop behind the panel, blurs it and composites the result whenever the panel's geometry or material changes. A static wallpaper looks like real glass; live video behind the panel won't animate through it."),
		limit("Virtual desktops",
			"Windows doesn't let apps list desktops or jump directly to a specific one. Workspaces opens Task View and switches to the previous or next desktop using the standard Win+Ctrl+Arrow shortcuts."),
		limit("Display brightness",
			"Brightness is adjusted through WMI, which only exposes the built-in panel on many laptops. External monitors should use their own buttons or Windows display settings."),
		limit("Launcher coverage",
			"Classic Start Menu shortcuts, built-in inbox tools and your custom shortcuts are indexed. Store (UWP / MSIX) apps are not enumerated because Windows exposes them only through the shell AppsFolder."),
		limit("Wi-Fi",
			"Windows has no supported public API for third-party apps to pick or join a network. The Wi-Fi card opens the system network flyout; FocusFlow reads connection state from the native WLAN API."),
		limit("Power actions",
			"Lock, sleep, sign out, restart and shut down call documented Windows APIs. Restart and shut down request the shutdown privilege for the current process only."),
	)

	footer := container.NewCenter(ui.Text(pal, "Designed to feel at home on your desktop.", 12.2, ui.WeightMedium, pal.Tertiary))

	body := ui.Col(20,
		ui.Inset(hero, 4, 0, 4, 0),
		section(pal, "At a Glance", glance),
		section(pal, "Design Notes & Limitations", limits),
		ui.Inset(footer, 2, 0, 8, 0),
		ui.Gap(1, 6),
	)
	return page{
		title:    "About",
		subtitle: "Version, architecture and honest notes about what Windows allows",
		body:     body,
	}
}
