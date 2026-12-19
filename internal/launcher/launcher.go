// Package launcher discovers applications from the Start Menu, adds a small
// set of built-in Windows apps and user-defined shortcuts, and launches them.
package launcher

import (
	"errors"
	"fmt"
	"hash/fnv"
	"image"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"focusflow/internal/model"
	"focusflow/internal/platform"
)

// App is one launchable entry.
type App struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Target   string `json:"target"`
	Args     string `json:"args,omitempty"`
	WorkDir  string `json:"workDir,omitempty"`
	Source   string `json:"source"` // "custom", "system", "startmenu"
	IconPath string `json:"iconPath,omitempty"`
	Keywords string `json:"keywords,omitempty"`
}

// SourceLabel returns a human readable label for an app source.
func SourceLabel(source string) string {
	switch source {
	case "custom":
		return "Shortcut"
	case "system":
		return "Built-in"
	case "startmenu":
		return "Start Menu"
	}
	return source
}

// Manager owns the app index and the icon cache.
type Manager struct {
	mu         sync.RWMutex
	startApps  []App
	customApps []App
	includeSys bool
	apps       []App
	byID       map[string]App

	cacheDir  string
	iconMu    sync.Mutex
	extractMu sync.Mutex
	icons     map[string]image.Image
	failed    map[string]bool
}

// New creates a manager. cacheDir may be empty to disable the disk icon cache.
func New(cacheDir string) *Manager {
	m := &Manager{
		cacheDir: cacheDir,
		icons:    map[string]image.Image{},
		failed:   map[string]bool{},
		byID:     map[string]App{},
	}
	if cacheDir != "" {
		_ = os.MkdirAll(cacheDir, 0o755)
	}
	return m
}

// Reload rescans Start Menu shortcuts and rebuilds the index.
func (m *Manager) Reload(includeSystem bool) {
	start := scanStartMenu()
	m.mu.Lock()
	m.startApps = start
	m.includeSys = includeSystem
	m.mu.Unlock()
	m.rebuild()
}

// SetCustom replaces the custom shortcut entries.
func (m *Manager) SetCustom(items []model.CustomShortcut) {
	custom := make([]App, 0, len(items))
	for _, sc := range items {
		custom = append(custom, CustomApp(sc))
	}
	m.mu.Lock()
	m.customApps = custom
	m.mu.Unlock()
	m.rebuild()
}

// CustomApp converts a persisted custom shortcut into a launchable app.
func CustomApp(sc model.CustomShortcut) App {
	name := strings.TrimSpace(sc.Name)
	if name == "" {
		name = filepath.Base(strings.TrimSpace(sc.Target))
		if name == "." || name == "" {
			name = "Shortcut"
		}
	}
	icon := strings.TrimSpace(sc.Icon)
	if icon == "" {
		icon = strings.TrimSpace(sc.Target)
	}
	return App{
		ID:       "shortcut:" + sc.ID,
		Name:     name,
		Target:   strings.TrimSpace(sc.Target),
		Args:     strings.TrimSpace(sc.Args),
		Source:   "custom",
		IconPath: expandEnv(icon),
		Keywords: "shortcut custom " + expandEnv(sc.Target),
	}
}

func (m *Manager) rebuild() {
	m.mu.Lock()
	defer m.mu.Unlock()
	system := Builtins()
	apps := make([]App, 0, len(m.customApps)+len(system)+len(m.startApps))
	apps = append(apps, m.customApps...)
	if m.includeSys {
		apps = append(apps, system...)
	}
	apps = append(apps, m.startApps...)
	byID := make(map[string]App, len(apps))
	for _, a := range apps {
		byID[a.ID] = a
	}
	m.apps = apps
	m.byID = byID
}

// Apps returns every indexed app in display order: custom shortcuts, built-in
// apps, then Start Menu entries alphabetically.
func (m *Manager) Apps() []App {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]App, len(m.apps))
	copy(out, m.apps)
	return out
}

// Lookup returns an app by id.
func (m *Manager) Lookup(id string) (App, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	a, ok := m.byID[id]
	return a, ok
}

// Count returns the number of indexed apps.
func (m *Manager) Count() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.apps)
}

// Search filters apps by query. An empty query returns Apps in display order.
// Matching is case-insensitive across name and keywords, ranked so that exact
// and prefix matches on the app name come first.
func (m *Manager) Search(query string) []App {
	all := m.Apps()
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return all
	}
	type scored struct {
		app   App
		score int
	}
	var hits []scored
	for _, a := range all {
		if s := scoreApp(a, q); s > 0 {
			hits = append(hits, scored{a, s})
		}
	}
	sort.SliceStable(hits, func(i, j int) bool {
		if hits[i].score != hits[j].score {
			return hits[i].score > hits[j].score
		}
		if hits[i].app.Source != hits[j].app.Source {
			return sourceRank(hits[i].app.Source) < sourceRank(hits[j].app.Source)
		}
		return strings.ToLower(hits[i].app.Name) < strings.ToLower(hits[j].app.Name)
	})
	out := make([]App, len(hits))
	for i, h := range hits {
		out[i] = h.app
	}
	return out
}

func sourceRank(s string) int {
	switch s {
	case "custom":
		return 0
	case "system":
		return 1
	default:
		return 2
	}
}

func scoreApp(a App, q string) int {
	name := strings.ToLower(a.Name)
	if name == q {
		return 120
	}
	score := 0
	switch {
	case strings.HasPrefix(name, q):
		score = 100
	case wordPrefix(name, q):
		score = 85
	case strings.Contains(name, q):
		score = 70
	case subsequence(name, q):
		score = 40
	}
	keywords := strings.ToLower(a.Keywords)
	tokens := strings.Fields(q)
	allMatch := true
	for _, tok := range tokens {
		tokScore := 0
		switch {
		case strings.HasPrefix(name, tok):
			tokScore = 60
		case wordPrefix(name, tok):
			tokScore = 50
		case strings.Contains(name, tok):
			tokScore = 40
		case containsWord(keywords, tok):
			tokScore = 25
		}
		if tokScore == 0 {
			allMatch = false
			break
		}
		score += tokScore
	}
	if !allMatch {
		return 0
	}
	if score > 0 {
		// Shorter names rank slightly higher for equal matches.
		score -= len(name) / 8
		if score < 1 {
			score = 1
		}
	}
	return score
}

func wordPrefix(name, q string) bool {
	if strings.HasPrefix(name, q) {
		return true
	}
	for i := 0; i < len(name); i++ {
		if name[i] == ' ' || name[i] == '-' || name[i] == '_' || name[i] == '(' {
			rest := strings.TrimLeft(name[i+1:], " -_(")
			if strings.HasPrefix(rest, q) {
				return true
			}
		}
	}
	return false
}

func containsWord(keywords, tok string) bool {
	for _, w := range strings.Fields(keywords) {
		if strings.HasPrefix(w, tok) || strings.Contains(w, tok) {
			return true
		}
	}
	return false
}

func subsequence(name, q string) bool {
	if len(q) < 2 {
		return false
	}
	qi := 0
	for i := 0; i < len(name) && qi < len(q); i++ {
		if name[i] == q[qi] {
			qi++
		}
	}
	return qi == len(q)
}

// Launch opens an app using ShellExecute. For custom shortcuts environment
// variables in the target and arguments are expanded.
func (m *Manager) Launch(app App) error {
	target := strings.TrimSpace(app.Target)
	args := app.Args
	if target == "" {
		return errors.New("app has no launch target")
	}
	if app.Source == "custom" {
		target = expandEnv(target)
		args = expandEnv(args)
	}
	if strings.HasPrefix(target, "~") {
		if home, err := os.UserHomeDir(); err == nil {
			target = filepath.Join(home, strings.TrimLeft(target[1:], `\/`))
		}
	}
	if err := platform.LaunchCommand(target, args, app.WorkDir); err != nil {
		return err
	}
	return nil
}

func expandEnv(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return s
	}
	return os.ExpandEnv(s)
}

// Icon returns the extracted shell icon for an app, using the in-memory and
// on-disk caches. Icons are extracted on first use and cached as PNG files.
func (m *Manager) Icon(app App) (image.Image, error) {
	key := app.IconPath
	if key == "" {
		key = app.Target
	}
	if key == "" {
		return nil, errors.New("no icon path")
	}
	m.iconMu.Lock()
	if img, ok := m.icons[key]; ok {
		m.iconMu.Unlock()
		return img, nil
	}
	if m.failed[key] {
		m.iconMu.Unlock()
		return nil, errors.New("icon unavailable")
	}
	m.iconMu.Unlock()

	cachePath := m.iconCachePath(key)
	if cachePath != "" {
		if img, err := loadCachedIcon(cachePath); err == nil {
			m.iconMu.Lock()
			m.icons[key] = img
			m.iconMu.Unlock()
			return img, nil
		}
	}

	// Shell icon extraction is serialised; it is not guaranteed re-entrant.
	m.extractMu.Lock()
	img, err := platform.ExtractFileIcon(key, true)
	m.extractMu.Unlock()
	if err != nil || img == nil {
		m.iconMu.Lock()
		m.failed[key] = true
		m.iconMu.Unlock()
		if err == nil {
			err = errors.New("no icon returned")
		}
		return nil, err
	}
	if cachePath != "" {
		_ = saveCachedIcon(cachePath, img)
	}
	m.iconMu.Lock()
	m.icons[key] = img
	m.iconMu.Unlock()
	return img, nil
}

func (m *Manager) iconCachePath(key string) string {
	if m.cacheDir == "" {
		return ""
	}
	h := fnv.New64a()
	_, _ = h.Write([]byte(strings.ToLower(key)))
	return filepath.Join(m.cacheDir, fmt.Sprintf("%016x.png", h.Sum64()))
}

func loadCachedIcon(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return nil, err
	}
	return img, nil
}

func saveCachedIcon(path string, img image.Image) error {
	tmp := path + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, path)
}

// Builtins returns the small set of always-available Windows applications.
func Builtins() []App {
	sysRoot := os.Getenv("SystemRoot")
	if sysRoot == "" {
		sysRoot = `C:\Windows`
	}
	sys32 := filepath.Join(sysRoot, "System32")
	settingsIcon := filepath.Join(sysRoot, "ImmersiveControlPanel", "SystemSettings.exe")
	if _, err := os.Stat(settingsIcon); err != nil {
		settingsIcon = filepath.Join(sys32, "control.exe")
	}
	mk := func(id, name, target, icon, keywords string) App {
		iconPath := icon
		if iconPath != "" {
			if _, err := os.Stat(iconPath); err != nil {
				iconPath = ""
			}
		}
		return App{
			ID: "builtin:" + id, Name: name, Target: target, Source: "system",
			IconPath: iconPath, Keywords: keywords,
		}
	}
	return []App{
		mk("explorer", "File Explorer", filepath.Join(sysRoot, "explorer.exe"), filepath.Join(sysRoot, "explorer.exe"), "files folders explorer"),
		mk("settings", "Settings", "ms-settings:", settingsIcon, "preferences control panel configure"),
		mk("notepad", "Notepad", filepath.Join(sys32, "notepad.exe"), filepath.Join(sys32, "notepad.exe"), "text editor notes"),
		mk("calculator", "Calculator", "calc.exe", filepath.Join(sys32, "calc.exe"), "math calculate"),
		mk("paint", "Paint", "mspaint.exe", filepath.Join(sys32, "mspaint.exe"), "drawing image mspaint"),
		mk("taskmgr", "Task Manager", filepath.Join(sys32, "Taskmgr.exe"), filepath.Join(sys32, "Taskmgr.exe"), "processes performance"),
		mk("control", "Control Panel", filepath.Join(sys32, "control.exe"), filepath.Join(sys32, "control.exe"), "settings system"),
	}
}

var junkWords = []string{
	"uninstall", "unins", "readme", "release notes", "documentation", "license",
	"website", "manual", "changelog", "what's new", "repair", "modify", "homepage",
}

func isJunkShortcut(name string) bool {
	lower := strings.ToLower(name)
	for _, w := range junkWords {
		if strings.Contains(lower, w) {
			return true
		}
	}
	return false
}

func normalizeName(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func scanStartMenu() []App {
	appData := os.Getenv("APPDATA")
	programData := os.Getenv("ProgramData")
	if appData == "" && programData == "" {
		return nil
	}
	type root struct {
		dir  string
		tier int
	}
	var roots []root
	if appData != "" {
		// Per-user shortcuts win over all-users shortcuts with the same name.
		roots = append(roots, root{filepath.Join(appData, "Microsoft", "Windows", "Start Menu", "Programs"), 0})
	}
	if programData != "" {
		roots = append(roots, root{filepath.Join(programData, "Microsoft", "Windows", "Start Menu", "Programs"), 1})
	}
	seen := map[string]bool{}
	var out []App
	for _, rt := range roots {
		info, err := os.Stat(rt.dir)
		if err != nil || !info.IsDir() {
			continue
		}
		_ = filepath.WalkDir(rt.dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if d.IsDir() {
				return nil
			}
			ext := strings.ToLower(filepath.Ext(path))
			if ext != ".lnk" {
				return nil
			}
			base := strings.TrimSuffix(d.Name(), filepath.Ext(d.Name()))
			name := strings.TrimSpace(base)
			if name == "" || isJunkShortcut(name) {
				return nil
			}
			rel, rerr := filepath.Rel(rt.dir, path)
			if rerr == nil {
				dir := filepath.Dir(rel)
				if dir == "." {
					dir = ""
				}
				if strings.Contains(strings.ToLower(dir), "startup") {
					return nil
				}
			}
			key := normalizeName(name)
			if key == "" || seen[key] {
				return nil
			}
			seen[key] = true
			keywords := "start menu " + strings.ToLower(name)
			if rerr == nil {
				dir := filepath.Dir(rel)
				if dir != "." && dir != "" {
					keywords += " " + strings.ToLower(strings.ReplaceAll(dir, string(filepath.Separator), " "))
				}
			}
			out = append(out, App{
				ID:       "lnk:" + strings.ToLower(path),
				Name:     name,
				Target:   path,
				Source:   "startmenu",
				IconPath: path,
				Keywords: keywords,
			})
			return nil
		})
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := strings.ToLower(out[i].Name), strings.ToLower(out[j].Name)
		if a == b {
			return out[i].ID < out[j].ID
		}
		return a < b
	})
	return out
}
