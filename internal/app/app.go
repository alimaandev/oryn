// Package app wires FocusFlow's pieces together: persistence, the panel, the
// settings window, the launcher index and the system monitor. It implements
// the controller interfaces both UI packages talk to.
package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"

	"focusflow/internal/launcher"
	"focusflow/internal/model"
	"focusflow/internal/panel"
	"focusflow/internal/settingsui"
	"focusflow/internal/store"
	"focusflow/internal/sysinfo"
	"focusflow/internal/ui"
)

// App is the running FocusFlow instance.
type App struct {
	fyne fyne.App

	store    *store.Store
	launcher *launcher.Manager
	sys      *sysinfo.Service
	panel    *panel.Panel
	settings *settingsui.Settings

	mu        sync.Mutex
	cfg       model.Config
	pinned    []string
	shortcuts []model.CustomShortcut

	saveTimer *time.Timer
	quitOnce  sync.Once
}

// New loads persisted state and builds every subsystem. It does not show any
// window yet; call Start once Fyne's event loop is running.
func New(fa fyne.App) (*App, error) {
	path, err := store.DefaultPath()
	if err != nil {
		return nil, err
	}
	st, err := store.Open(path)
	if err != nil {
		return nil, err
	}
	res, err := st.Load()
	if err != nil {
		st.Close()
		return nil, err
	}

	a := &App{
		fyne:      fa,
		store:     st,
		cfg:       res.Config,
		pinned:    append([]string(nil), res.Pinned...),
		shortcuts: append([]model.CustomShortcut(nil), res.Shortcuts...),
	}

	iconDir := filepath.Join(filepath.Dir(path), "icons")
	a.launcher = launcher.New(iconDir)
	a.launcher.Reload(res.Config.General.IncludeSystemApps)
	a.launcher.SetCustom(res.Shortcuts)

	// Seed a few pinned apps on the very first run.
	if res.FirstRun {
		a.pinned = seedPins(a.launcher, res.Config.General.IncludeSystemApps)
		_ = st.SavePinned(a.pinned)
		_ = st.SaveConfig(res.Config)
	}

	a.sys = sysinfo.New()
	a.settings = settingsui.New(fa, a)
	a.panel = panel.New(fa, a)

	a.applyTheme(res.Config)
	return a, nil
}

// seedPins resolves the friendly default pin names to app ids that exist on
// this machine.
func seedPins(mgr *launcher.Manager, includeSystem bool) []string {
	if !includeSystem {
		mgr.Reload(true)
	}
	apps := mgr.Apps()
	var ids []string
	seen := map[string]bool{}
	for _, want := range model.DefaultPinnedNames {
		for _, app := range apps {
			if strings.EqualFold(app.Name, want) && !seen[app.ID] {
				ids = append(ids, app.ID)
				seen[app.ID] = true
				break
			}
		}
	}
	if !includeSystem {
		mgr.Reload(includeSystem)
	}
	return ids
}

// Start reveals the panel and optionally opens Settings.
func (a *App) Start(openSettings bool) {
	// Apply the persisted theme before any window paints.
	a.applyTheme(a.Config())
	a.panel.Show()
	if openSettings {
		a.settings.Show("")
	}
}

// applyTheme installs the Fyne theme derived from cfg.
func (a *App) applyTheme(cfg model.Config) {
	pal := ui.NewPalette(model.ResolveTheme(cfg.Appearance))
	a.fyne.Settings().SetTheme(ui.NewAppTheme(pal))
	ui.Animations.Store(cfg.General.Animations)
}

// ---------------------------------------------------------------------------
// panel.Controller

// Config returns a copy of the current configuration.
func (a *App) Config() model.Config {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.cfg.Clone()
}

// ApplyConfig mutates a copy of the configuration, normalises it, applies it
// live to every subsystem and schedules a debounced SQLite save.
func (a *App) ApplyConfig(fn func(cfg *model.Config)) model.Config {
	a.mu.Lock()
	cfg := a.cfg.Clone()
	fn(&cfg)
	model.Normalize(&cfg)
	prevSys := a.cfg.General.IncludeSystemApps
	a.cfg = cfg
	includeSys := cfg.General.IncludeSystemApps
	a.mu.Unlock()

	if includeSys != prevSys {
		a.launcher.Reload(includeSys)
	}
	a.applyTheme(cfg)
	a.panel.SetConfig(cfg)
	a.scheduleSave()
	return cfg.Clone()
}

// Launcher returns the application index.
func (a *App) Launcher() *launcher.Manager { return a.launcher }

// SysInfo returns the system monitoring service.
func (a *App) SysInfo() *sysinfo.Service { return a.sys }

// Pinned returns the pinned app ids in display order.
func (a *App) Pinned() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]string(nil), a.pinned...)
}

// SetPinned stores a new pinned list, refreshes the panel and saves it.
func (a *App) SetPinned(ids []string) {
	a.mu.Lock()
	a.pinned = append([]string(nil), ids...)
	a.mu.Unlock()
	if a.store != nil {
		_ = a.store.SavePinned(ids)
	}
	if a.panel != nil {
		a.panel.RefreshPinned()
	}
}

// Shortcuts returns the custom launcher shortcuts.
func (a *App) Shortcuts() []model.CustomShortcut {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]model.CustomShortcut(nil), a.shortcuts...)
}

// SetShortcuts replaces the custom launcher shortcuts.
func (a *App) SetShortcuts(items []model.CustomShortcut) {
	clean := make([]model.CustomShortcut, 0, len(items))
	for _, sc := range items {
		sc.Name = strings.TrimSpace(sc.Name)
		sc.Target = strings.TrimSpace(sc.Target)
		sc.Args = strings.TrimSpace(sc.Args)
		sc.Icon = strings.TrimSpace(sc.Icon)
		if sc.ID == "" {
			sc.ID = model.NewShortcutID()
		}
		if sc.Target == "" {
			continue
		}
		clean = append(clean, sc)
	}
	a.mu.Lock()
	a.shortcuts = clean
	a.mu.Unlock()
	if a.launcher != nil {
		a.launcher.SetCustom(clean)
	}
	if a.store != nil {
		_ = a.store.SaveShortcuts(clean)
	}
}

// OpenSettings brings up the settings window on the requested tab.
func (a *App) OpenSettings(tab string) {
	fyne.Do(func() {
		if a.settings != nil {
			a.settings.Show(tab)
		}
	})
}

// Restart saves state, starts a fresh copy of the executable and quits this
// instance. The new process waits for this PID to exit before taking over.
func (a *App) Restart() {
	a.saveNow()
	exe, err := os.Executable()
	if err == nil {
		var args []string
		for _, arg := range os.Args[1:] {
			if strings.HasPrefix(arg, "--restart-from") {
				continue
			}
			args = append(args, arg)
		}
		args = append(args, "--restart-from="+strconv.Itoa(os.Getpid()))
		cmd := exec.Command(exe, args...)
		if wd, err := os.Getwd(); err == nil {
			cmd.Dir = wd
		}
		if err := cmd.Start(); err == nil {
			// Detach: the child keeps running after this process exits.
			_ = cmd.Process.Release()
		}
	}
	a.Quit()
}

// Quit shuts the application down cleanly.
func (a *App) Quit() {
	a.quitOnce.Do(func() {
		a.saveNow()
		if a.saveTimer != nil {
			a.saveTimer.Stop()
		}
		if a.panel != nil {
			a.panel.Close()
		}
		if a.settings != nil {
			a.settings.CloseWindow()
		}
		if a.sys != nil {
			go a.sys.Close()
		}
		if a.store != nil {
			_ = a.store.Close()
		}
		a.fyne.Quit()
	})
}

// ---------------------------------------------------------------------------
// settingsui.Host helpers

// SaveNow flushes the configuration to disk immediately.
func (a *App) SaveNow() { a.saveNow() }

func (a *App) saveNow() {
	a.mu.Lock()
	cfg := a.cfg.Clone()
	a.mu.Unlock()
	if a.store != nil {
		_ = a.store.SaveConfig(cfg)
	}
}

func (a *App) scheduleSave() {
	a.mu.Lock()
	if a.saveTimer != nil {
		a.saveTimer.Stop()
	}
	a.saveTimer = time.AfterFunc(350*time.Millisecond, func() {
		fyne.Do(func() { a.saveNow() })
	})
	a.mu.Unlock()
}

// DataPath returns the SQLite database path.
func (a *App) DataPath() string {
	if a.store == nil {
		return ""
	}
	return a.store.Path()
}

// ResetAll restores defaults, clears custom shortcuts and re-seeds pins.
func (a *App) ResetAll() model.Config {
	cfg := model.DefaultConfig()
	model.Normalize(&cfg)
	if a.saveTimer != nil {
		a.saveTimer.Stop()
	}
	a.launcher.Reload(cfg.General.IncludeSystemApps)
	a.launcher.SetCustom(nil)
	pins := seedPins(a.launcher, cfg.General.IncludeSystemApps)

	a.mu.Lock()
	a.cfg = cfg
	a.pinned = pins
	a.shortcuts = nil
	a.mu.Unlock()

	if a.store != nil {
		_ = a.store.SaveConfig(cfg)
		_ = a.store.SavePinned(pins)
		_ = a.store.SaveShortcuts(nil)
	}
	a.applyTheme(cfg)
	a.panel.SetConfig(cfg)
	a.panel.RefreshPinned()
	return cfg.Clone()
}
