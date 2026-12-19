// Package wailsapp provides the Wails v3 backend service and window
// orchestration for Oryn's Svelte 5 frontend.
package wailsapp

import (
	"bytes"
	"encoding/base64"
	"image/png"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"focusflow/internal/launcher"
	"focusflow/internal/media"
	"focusflow/internal/model"
	"focusflow/internal/platform"
	"focusflow/internal/store"
	"focusflow/internal/sysinfo"
)

// SysDTO is a flat, frontend-friendly system status snapshot.
type SysDTO struct {
	CPUPercent          float64 `json:"cpuPercent"`
	RAMPercent          float64 `json:"ramPercent"`
	BatteryPercent      int     `json:"batteryPercent"`
	BatteryPresent      bool    `json:"batteryPresent"`
	BatteryCharging     bool    `json:"batteryCharging"`
	WiFiConnected       bool    `json:"wifiConnected"`
	WiFiSSID            string  `json:"wifiSSID"`
	VolumePercent       float64 `json:"volumePercent"`
	VolumeMuted         bool    `json:"volumeMuted"`
	Brightness          int     `json:"brightness"`
	BrightnessSupported bool    `json:"brightnessSupported"`
	NetDownKBps         float64 `json:"netDownKBps"`
	NetUpKBps           float64 `json:"netUpKBps"`
}

func toSysDTO(snap sysinfo.Snapshot) SysDTO {
	return SysDTO{
		CPUPercent:          snap.Resources.CPU,
		RAMPercent:          snap.Resources.Memory.Percent,
		BatteryPercent:      snap.Battery.Percent,
		BatteryPresent:      snap.Battery.Present,
		BatteryCharging:     snap.Battery.Charging,
		WiFiConnected:       snap.WiFi.Connected,
		WiFiSSID:            snap.WiFi.SSID,
		VolumePercent:       snap.Volume.Level * 100,
		VolumeMuted:         snap.Volume.Muted,
		Brightness:          snap.Brightness.Level,
		BrightnessSupported: snap.Brightness.Supported,
		NetDownKBps:         snap.Resources.Network.RxBytesPerSec / 1024,
		NetUpKBps:           snap.Resources.Network.TxBytesPerSec / 1024,
	}
}

// StatePayload is the complete initial state sent to the frontend.
type StatePayload struct {
	Config    model.Config           `json:"config"`
	Pinned    []string               `json:"pinned"`
	Shortcuts []model.CustomShortcut `json:"shortcuts"`
	Monitors  []platform.Monitor     `json:"monitors"`
	SysInfo   SysDTO                 `json:"sysInfo"`
	Media     platform.MediaStatus   `json:"media"`
	Startup   bool                   `json:"startup"`
	DataPath  string                 `json:"dataPath"`
	Version   string                 `json:"version"`
}

// AppDTO is a JSON-serializable application entry for the Svelte UI.
type AppDTO struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Source  string `json:"source"`
	Command string `json:"command"`
	IconURI string `json:"iconUri,omitempty"`
}

// FocusService exposes Oryn's Go backend to the Wails v3 Svelte frontend.
type FocusService struct {
	app      *application.App
	panelWin *application.WebviewWindow
	setWin   *application.WebviewWindow
	popupWin *application.WebviewWindow

	store    *store.Store
	launcher *launcher.Manager
	sys      *sysinfo.Service
	mediaSvc *media.Service
	dataPath string

	mu            sync.Mutex
	cfg           model.Config
	pinned        []string
	shortcuts     []model.CustomShortcut
	unsubSys      func()
	unsubMedia    func()
	popupOpen     bool
	popupKindName string
	popupHiddenAt time.Time
}

// NewFocusService initializes persistence, launcher indexing, and system monitoring.
func NewFocusService() (*FocusService, error) {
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

	iconDir := filepath.Join(filepath.Dir(path), "icons")
	mgr := launcher.New(iconDir)
	mgr.Reload(res.Config.General.IncludeSystemApps)
	mgr.SetCustom(res.Shortcuts)

	// Seed a few pinned apps on the very first run and mark the database as
	// initialized so later unpinning choices are never overwritten.
	if res.FirstRun {
		pins := seedPinnedApps(mgr, res.Config.General.IncludeSystemApps)
		if err := st.SavePinned(pins); err != nil {
			st.Close()
			return nil, err
		}
		if err := st.SaveConfig(res.Config); err != nil {
			st.Close()
			return nil, err
		}
		res.Pinned = pins
	}

	s := &FocusService{
		store:     st,
		launcher:  mgr,
		sys:       sysinfo.New(),
		dataPath:  path,
		cfg:       res.Config,
		pinned:    cloneStrings(res.Pinned),
		shortcuts: append([]model.CustomShortcut(nil), res.Shortcuts...),
	}
	s.mediaSvc = media.New()
	return s, nil
}

// cloneStrings always returns a non-nil slice so JSON encodes empty lists as
// [] instead of null.
func cloneStrings(in []string) []string {
	out := make([]string, len(in))
	copy(out, in)
	return out
}

// seedPinnedApps resolves the friendly default pin names to app ids that
// exist on this machine.
func seedPinnedApps(mgr *launcher.Manager, includeSystem bool) []string {
	if !includeSystem {
		mgr.Reload(true)
	}
	apps := mgr.Apps()
	out := make([]string, 0, len(model.DefaultPinnedNames))
	seen := map[string]bool{}
	for _, want := range model.DefaultPinnedNames {
		for _, app := range apps {
			if strings.EqualFold(app.Name, want) && !seen[app.ID] {
				out = append(out, app.ID)
				seen[app.ID] = true
				break
			}
		}
	}
	if !includeSystem {
		mgr.Reload(includeSystem)
	}
	return out
}

// AttachWindows binds the Wails application and windows and starts event forwarding.
func (s *FocusService) AttachWindows(app *application.App, panelWin, setWin, popupWin *application.WebviewWindow) {
	s.app = app
	s.panelWin = panelWin
	s.setWin = setWin
	s.popupWin = popupWin
	platform.StartWindowTracker()

	s.sys.SetFastSource("panel", true)
	s.unsubSys = s.sys.Subscribe(func(snap sysinfo.Snapshot) {
		if s.app != nil {
			s.app.Event.Emit("sysinfo:update", toSysDTO(snap))
		}
	})
	if s.mediaSvc != nil {
		s.unsubMedia = s.mediaSvc.Subscribe(func(st platform.MediaStatus) {
			if s.app != nil {
				s.app.Event.Emit("media:update", st)
			}
		})
	}

	if popupWin != nil {
		popupWin.OnWindowEvent(events.Common.WindowHide, func(*application.WindowEvent) {
			s.mu.Lock()
			s.popupOpen = false
			s.popupHiddenAt = time.Now()
			s.mu.Unlock()
		})
	}
	if setWin != nil {
		setWin.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
			e.Cancel()
			setWin.Hide()
		})
	}
}

// Close releases background watchers and database handles.
func (s *FocusService) Close() {
	if s.unsubSys != nil {
		s.unsubSys()
	}
	if s.unsubMedia != nil {
		s.unsubMedia()
	}
	if s.mediaSvc != nil {
		s.mediaSvc.Close()
	}
	if s.sys != nil {
		s.sys.Close()
	}
	if s.store != nil {
		_ = s.store.Close()
	}
}

// GetState returns the full initial state for the frontend.
func (s *FocusService) GetState() StatePayload {
	s.mu.Lock()
	defer s.mu.Unlock()
	startup := platform.IsStartupEnabled()
	return StatePayload{
		Config:    s.cfg,
		Pinned:    cloneStrings(s.pinned),
		Shortcuts: append([]model.CustomShortcut(nil), s.shortcuts...),
		Monitors:  platform.EnumerateMonitors(),
		SysInfo:   toSysDTO(s.sys.Snapshot()),
		Media:     s.mediaSvc.Snapshot(),
		Startup:   startup,
		DataPath:  s.dataPath,
		Version:   model.Version,
	}
}

// SaveConfig persists updated configuration and notifies all windows.
func (s *FocusService) SaveConfig(cfg model.Config) model.Config {
	s.mu.Lock()
	prevInclude := s.cfg.General.IncludeSystemApps
	s.cfg = cfg
	_ = s.store.SaveConfig(cfg)
	s.mu.Unlock()

	if prevInclude != cfg.General.IncludeSystemApps {
		s.launcher.Reload(cfg.General.IncludeSystemApps)
	}
	if s.app != nil {
		s.app.Event.Emit("config:changed", cfg)
	}
	s.ApplyGeometry()
	return cfg
}

// ResetConfig resets all settings to defaults.
func (s *FocusService) ResetConfig() model.Config {
	def := model.DefaultConfig()
	return s.SaveConfig(def)
}

// SetPinned updates the pinned application IDs.
func (s *FocusService) SetPinned(ids []string) []string {
	clean := make([]string, 0, len(ids))
	seen := make(map[string]bool, len(ids))
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		clean = append(clean, id)
	}

	s.mu.Lock()
	s.pinned = clean
	_ = s.store.SavePinned(s.pinned)
	out := cloneStrings(s.pinned)
	s.mu.Unlock()

	if s.app != nil {
		s.app.Event.Emit("pinned:changed", out)
	}
	return out
}

// SetShortcuts updates custom application shortcuts.
func (s *FocusService) SetShortcuts(items []model.CustomShortcut) []model.CustomShortcut {
	s.mu.Lock()
	s.shortcuts = append([]model.CustomShortcut(nil), items...)
	_ = s.store.SaveShortcuts(s.shortcuts)
	s.launcher.SetCustom(s.shortcuts)
	out := append([]model.CustomShortcut(nil), s.shortcuts...)
	s.mu.Unlock()

	if s.app != nil {
		s.app.Event.Emit("shortcuts:changed", out)
	}
	return out
}

// SearchApps searches installed and custom applications.
func (s *FocusService) SearchApps(query string) []AppDTO {
	var apps []launcher.App
	if query == "" {
		apps = s.launcher.Apps()
	} else {
		apps = s.launcher.Search(query)
	}
	out := make([]AppDTO, 0, len(apps))
	for _, a := range apps {
		out = append(out, AppDTO{
			ID:      a.ID,
			Name:    a.Name,
			Source:  launcher.SourceLabel(a.Source),
			Command: a.Target,
		})
	}
	return out
}

// GetAppIcon returns a PNG data URI for an application's icon.
func (s *FocusService) GetAppIcon(id string) string {
	app, ok := s.launcher.Lookup(id)
	if !ok {
		return ""
	}
	img, err := s.launcher.Icon(app)
	if err != nil || img == nil {
		return ""
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return ""
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
}

// LaunchApp launches an application by ID.
func (s *FocusService) LaunchApp(id string) error {
	app, ok := s.launcher.Lookup(id)
	if !ok {
		return nil
	}
	return s.launcher.Launch(app)
}

// SetVolume sets the system master volume (0.0 to 1.0).
func (s *FocusService) SetVolume(level float64) {
	s.sys.SetVolume(level)
}

// ToggleMute toggles the system mute state.
func (s *FocusService) ToggleMute() {
	s.sys.ToggleMute()
}

// SetBrightness sets the display brightness (0 to 100).
func (s *FocusService) SetBrightness(level int) {
	s.sys.SetBrightness(level)
}

// MediaAction controls the active media session ("toggle", "next", "prev",
// "play", "pause").
func (s *FocusService) MediaAction(action string) {
	if s.mediaSvc != nil {
		s.mediaSvc.Action(action)
	}
}

// GetMedia returns the current Now Playing snapshot.
func (s *FocusService) GetMedia() platform.MediaStatus {
	if s.mediaSvc == nil {
		return platform.MediaStatus{}
	}
	return s.mediaSvc.Snapshot()
}

// SwitchWindow cycles focus through open application windows
// (dir -1 = previous, +1 = next, 0 = Task View).
func (s *FocusService) SwitchWindow(dir int) {
	if dir == 0 {
		_ = platform.OpenTaskView()
		return
	}
	_ = platform.SwitchWindow(dir)
}

// OpenSystemSettings opens a native Windows settings page ("wifi", "bluetooth", "display", "sound").
func (s *FocusService) OpenSystemSettings(target string) {
	_ = platform.OpenSettingsPage(target)
}

// PowerAction runs a Windows power action ("lock", "sleep", "restart", "shutdown").
func (s *FocusService) PowerAction(action string) error {
	switch action {
	case "lock":
		return platform.LockWorkStation()
	case "sleep":
		return platform.SleepSystem()
	case "restart":
		return platform.RestartWindows()
	case "shutdown":
		return platform.ShutdownWindows()
	}
	return nil
}

// SetStartup enables or disables Run-at-Windows-startup in the Registry.
func (s *FocusService) SetStartup(enabled bool) error {
	return platform.SetStartup(enabled)
}

// OpenDataFolder opens the SQLite data folder in Windows Explorer.
func (s *FocusService) OpenDataFolder() {
	if s.dataPath != "" {
		_ = platform.OpenFolder(filepath.Dir(s.dataPath))
	}
}

// OpenSettings shows and focuses the opaque Settings window.
func (s *FocusService) OpenSettings() {
	if s.setWin != nil {
		s.setWin.Show()
		s.setWin.Focus()
	}
}

// TogglePopup opens, switches or hides the dedicated popover window
// ("launcher", "quick", "calendar").
func (s *FocusService) TogglePopup(kind string) {
	if s.popupWin == nil {
		return
	}
	s.mu.Lock()
	wasOpen := s.popupOpen
	sameKind := s.popupKindName == kind
	// Clicking the panel control that opened the popup first makes the popup
	// lose focus (and auto-hide); treat that immediate second click as "close".
	if !wasOpen && sameKind && !s.popupHiddenAt.IsZero() && time.Since(s.popupHiddenAt) < 260*time.Millisecond {
		s.mu.Unlock()
		return
	}
	s.mu.Unlock()
	if wasOpen && sameKind {
		s.HidePopup()
		return
	}

	s.mu.Lock()
	s.popupKindName = kind
	s.popupOpen = true
	s.mu.Unlock()

	if s.app != nil {
		s.app.Event.Emit("popup:open", kind)
	}
	s.popupWin.Show()
	s.placePopup(kind)
	s.popupWin.Focus()
}

// HidePopup hides the popover window.
func (s *FocusService) HidePopup() {
	if s.popupWin != nil {
		s.popupWin.Hide()
	}
	s.mu.Lock()
	s.popupOpen = false
	s.popupHiddenAt = time.Now()
	s.mu.Unlock()
}

// Quit exits the application cleanly.
func (s *FocusService) Quit() {
	if s.app != nil {
		s.app.Quit()
	}
}
