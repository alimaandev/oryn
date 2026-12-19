// Package model contains the persisted configuration schema, theme presets and
// pure helpers used to manipulate widgets. It has no UI or Windows dependencies.
package model

import (
	"crypto/rand"
	"encoding/hex"
	"sort"
	"strings"
)

// Version is the user-visible application version.
const Version = "0.1.0"

// Supported alignment values.
const (
	AlignLeft   = "left"
	AlignCenter = "center"
	AlignRight  = "right"
)

// Supported widget size values.
const (
	SizeCompact = "compact"
	SizeRegular = "regular"
	SizeWide    = "wide"
)

// Widget types.
const (
	WidgetLauncher   = "launcher"
	WidgetPinned     = "pinned-apps"
	WidgetWorkspaces = "workspaces"
	WidgetMedia      = "media"
	WidgetClock      = "clock"
	WidgetIndicators = "indicators"
	WidgetBattery    = "battery"
	WidgetWiFi       = "wifi"
	WidgetVolume     = "volume"
	WidgetCPU        = "cpu"
	WidgetMemory     = "memory"
	WidgetNetwork    = "network"
	WidgetLabel      = "label"
	WidgetSpacer     = "spacer"
	WidgetSeparator  = "separator"
)

// Config is the full persisted configuration.
type Config struct {
	General    GeneralConfig    `json:"general"`
	Panel      PanelConfig      `json:"panel"`
	Appearance AppearanceConfig `json:"appearance"`
	Widgets    []WidgetConfig   `json:"widgets"`
}

// GeneralConfig holds behaviour switches unrelated to layout.
type GeneralConfig struct {
	ConfirmPower      bool `json:"confirmPower"`
	Animations        bool `json:"animations"`
	IncludeSystemApps bool `json:"includeSystemApps"`
}

// PanelConfig holds desktop panel geometry and window behaviour.
type PanelConfig struct {
	Monitor       string `json:"monitor"` // "primary" or a monitor device name
	Edge          string `json:"edge"`    // "top" or "bottom"
	Floating      bool   `json:"floating"`
	WidthPercent  int    `json:"widthPercent"`
	Height        int    `json:"height"` // device independent pixels
	FloatMargin   int    `json:"floatMargin"`
	AutoHide      bool   `json:"autoHide"`
	AutoHideDelay int    `json:"autoHideDelayMs"`
	ReserveSpace  bool   `json:"reserveSpace"`
	AlwaysOnTop   bool   `json:"alwaysOnTop"`
}

// AppearanceConfig holds all visual customisation.
type AppearanceConfig struct {
	Theme         string  `json:"theme"`
	Accent        string  `json:"accent"`
	Background    string  `json:"background"`
	Foreground    string  `json:"foreground"`
	Opacity       float64 `json:"opacity"`
	Frosted       bool    `json:"frosted"`
	Radius        int     `json:"radius"`
	IconSize      int     `json:"iconSize"`
	FontSize      int     `json:"fontSize"`
	FontFamily    string  `json:"fontFamily"` // "pixel" or "system"
	WidgetSpacing int     `json:"widgetSpacing"`
}

// WidgetConfig describes one instance of a panel widget.
type WidgetConfig struct {
	ID      string            `json:"id"`
	Type    string            `json:"type"`
	Align   string            `json:"align"`
	Order   int               `json:"order"`
	Size    string            `json:"size"`
	Visible bool              `json:"visible"`
	Config  map[string]string `json:"config,omitempty"`
}

// CustomShortcut is a user defined launcher entry.
type CustomShortcut struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Target string `json:"target"`
	Args   string `json:"args,omitempty"`
	Icon   string `json:"icon,omitempty"`
}

// ThemePreset describes a built-in look.
type ThemePreset struct {
	ID          string
	Name        string
	Description string
	Style       string
	Dark        bool
	Background  string
	Foreground  string
	Secondary   string
	Accent      string
	Opacity     float64
	Frosted     bool
	Radius      int
	Height      int
	Spacing     int
	IconSize    int
	FontSize    int
}

// ResolvedTheme is a flat, validated theme ready to be turned into colours.
type ResolvedTheme struct {
	Preset     string
	PresetName string
	Style      string
	Dark       bool
	Background string
	Foreground string
	Secondary  string
	Accent     string
	Opacity    float64
	Frosted    bool
	Radius     int
	IconSize   int
	FontSize   int
	Spacing    int
	FontFamily string
}

// WidgetTypeInfo describes an addable widget type.
type WidgetTypeInfo struct {
	Type        string
	Name        string
	Description string
	Default     map[string]string
}

// ThemePresets lists the built-in themes in display order. "custom" is handled
// separately because its colours come from the user's configuration.
var ThemePresets = []ThemePreset{
	{
		ID: "macos", Name: "Translucent", Description: "Frosted glass, airy spacing",
		Style: "macos", Dark: true,
		Background: "#1B1C23", Foreground: "#F5F5F7", Secondary: "#A7A9B5", Accent: "#0A84FF",
		Opacity: 0.72, Frosted: true, Radius: 20, Height: 38, Spacing: 8, IconSize: 18, FontSize: 13,
	},
	{
		ID: "linux", Name: "Minimal", Description: "Compact, crisp KDE-inspired bar",
		Style: "linux", Dark: true,
		Background: "#0E0F11", Foreground: "#FAFAFA", Secondary: "#9AA1AC", Accent: "#3DAEE9",
		Opacity: 0.94, Frosted: false, Radius: 8, Height: 34, Spacing: 5, IconSize: 16, FontSize: 12,
	},
	{
		ID: "dark", Name: "Solid Dark", Description: "Deep graphite, high contrast",
		Style: "solid", Dark: true,
		Background: "#111318", Foreground: "#F3F4F6", Secondary: "#9AA1AE", Accent: "#3B82F6",
		Opacity: 1.0, Frosted: false, Radius: 14, Height: 38, Spacing: 8, IconSize: 18, FontSize: 13,
	},
	{
		ID: "light", Name: "Solid Light", Description: "Soft porcelain, crisp ink",
		Style: "solid", Dark: false,
		Background: "#F2F3F6", Foreground: "#14161B", Secondary: "#5E6673", Accent: "#2563EB",
		Opacity: 1.0, Frosted: false, Radius: 16, Height: 38, Spacing: 8, IconSize: 18, FontSize: 13,
	},
	{
		ID: "pixel", Name: "Pixel Picnic", Description: "Cream, coral & chunky pixel glass",
		Style: "pixel", Dark: true,
		Background: "#1B1420", Foreground: "#FFF6E9", Secondary: "#CDBCCB", Accent: "#FF6B57",
		Opacity: 0.86, Frosted: true, Radius: 18, Height: 38, Spacing: 8, IconSize: 20, FontSize: 14,
	},
}

// CustomThemePreset is the template used for the user-defined theme.
var CustomThemePreset = ThemePreset{
	ID: "custom", Name: "Custom", Description: "Your colours, your rules",
	Style: "solid", Dark: true,
	Background: "#1B1C23", Foreground: "#F5F5F7", Secondary: "#A7A9B5", Accent: "#0A84FF",
	Opacity: 0.92, Frosted: false, Radius: 16, Height: 38, Spacing: 8, IconSize: 18, FontSize: 13,
}

// AccentSwatches is the curated palette shown in Appearance settings.
var AccentSwatches = []string{
	"#FF6B57", "#FFD166", "#7BD8A8", "#7CC6F2", "#C7A6F5",
	"#FF9FB2", "#FF9F43", "#F45B8A", "#4ECDC4", "#FFE9A8",
}

// WidgetCatalog is the ordered list of widget types that can be added.
var WidgetCatalog = []WidgetTypeInfo{
	{WidgetLauncher, "App Launcher", "Button that opens the application launcher", nil},
	{WidgetPinned, "Pinned Apps", "Quick launch icons for pinned applications", map[string]string{"showLabels": "false"}},
	{WidgetWorkspaces, "Window Switcher", "Cycle open windows and open Task View", map[string]string{"label": "Spaces"}},
	{WidgetMedia, "Now Playing", "Current song or video with play, pause and skip controls", nil},
	{WidgetClock, "Clock", "Time, date and calendar popup", map[string]string{"format": "24", "date": "true", "seconds": "false"}},
	{WidgetIndicators, "Quick Settings", "Wi-Fi, volume and battery indicators with a control centre", map[string]string{"wifi": "true", "volume": "true", "battery": "true", "percent": "true"}},
	{WidgetBattery, "Battery", "Standalone battery indicator", nil},
	{WidgetWiFi, "Wi-Fi", "Standalone wireless status indicator", nil},
	{WidgetVolume, "Volume", "Standalone volume indicator", nil},
	{WidgetCPU, "CPU Usage", "Live processor utilisation", nil},
	{WidgetMemory, "Memory", "Live physical memory usage", nil},
	{WidgetNetwork, "Network Speed", "Live download and upload throughput", nil},
	{WidgetLabel, "Text Label", "A short custom label or monogram", map[string]string{"text": "Focus", "dot": "true"}},
	{WidgetSeparator, "Separator", "Thin divider between widget groups", nil},
	{WidgetSpacer, "Spacer", "Fixed empty space", map[string]string{"width": "14"}},
}

// DefaultPinnedNames is the order used when seeding pinned apps on first run.
var DefaultPinnedNames = []string{"File Explorer", "Settings", "Visual Studio Code", "Google Chrome"}

// DefaultConfig returns a complete, polished default configuration.
func DefaultConfig() Config {
	app := AppearanceConfig{
		Theme:         "pixel",
		Accent:        "#FF6B57",
		Background:    "#1B1420",
		Foreground:    "#FFF6E9",
		Opacity:       0.86,
		Frosted:       true,
		Radius:        18,
		IconSize:      20,
		FontSize:      14,
		FontFamily:    "pixel",
		WidgetSpacing: 8,
	}
	return Config{
		General: GeneralConfig{
			ConfirmPower:      true,
			Animations:        true,
			IncludeSystemApps: true,
		},
		Panel: PanelConfig{
			Monitor:       "primary",
			Edge:          "top",
			Floating:      true,
			WidthPercent:  58,
			Height:        38,
			FloatMargin:   8,
			AutoHide:      false,
			AutoHideDelay: 650,
			ReserveSpace:  true,
			AlwaysOnTop:   true,
		},
		Appearance: app,
		Widgets: []WidgetConfig{
			{ID: "w-launcher", Type: WidgetLauncher, Align: AlignLeft, Order: 0, Size: SizeRegular, Visible: true},
			{ID: "w-pinned", Type: WidgetPinned, Align: AlignLeft, Order: 1, Size: SizeRegular, Visible: true, Config: map[string]string{"showLabels": "false"}},
			{ID: "w-workspaces", Type: WidgetWorkspaces, Align: AlignCenter, Order: 0, Size: SizeRegular, Visible: true, Config: map[string]string{"label": "Spaces"}},
			{ID: "w-media", Type: WidgetMedia, Align: AlignCenter, Order: 1, Size: SizeRegular, Visible: true},
			{ID: "w-indicators", Type: WidgetIndicators, Align: AlignRight, Order: 0, Size: SizeRegular, Visible: true, Config: map[string]string{"wifi": "true", "volume": "true", "battery": "true", "percent": "true"}},
			{ID: "w-clock", Type: WidgetClock, Align: AlignRight, Order: 1, Size: SizeRegular, Visible: true, Config: map[string]string{"format": "24", "date": "true", "seconds": "false"}},
		},
	}
}

// IsBuiltinTheme reports whether id is one of the four presets.
func IsBuiltinTheme(id string) bool {
	for _, p := range ThemePresets {
		if p.ID == id {
			return true
		}
	}
	return false
}

// Preset returns the theme preset for id. "custom" returns CustomThemePreset.
func Preset(id string) ThemePreset {
	if id == "custom" {
		return CustomThemePreset
	}
	for _, p := range ThemePresets {
		if p.ID == id {
			return p
		}
	}
	return ThemePresets[0]
}

// ResolveTheme flattens a configuration's appearance into concrete values.
func ResolveTheme(a AppearanceConfig) ResolvedTheme {
	themeID := a.Theme
	if !IsBuiltinTheme(themeID) && themeID != "custom" {
		themeID = "macos"
	}
	base := Preset(themeID)
	bg := base.Background
	fg := base.Foreground
	accent := base.Accent
	if themeID == "custom" {
		if IsValidHex(a.Background) {
			bg = NormalizeHex(a.Background)
		}
		if IsValidHex(a.Foreground) {
			fg = NormalizeHex(a.Foreground)
		}
	}
	if IsValidHex(a.Accent) {
		accent = NormalizeHex(a.Accent)
	}
	opacity := a.Opacity
	if opacity <= 0 {
		opacity = base.Opacity
	}
	frosted := a.Frosted
	if themeID != "custom" && opacity >= 0.999 && !base.Frosted {
		frosted = false
	}
	radius := a.Radius
	iconSize := a.IconSize
	fontSize := a.FontSize
	spacing := a.WidgetSpacing
	if radius < 0 {
		radius = base.Radius
	}
	if iconSize == 0 {
		iconSize = base.IconSize
	}
	if fontSize == 0 {
		fontSize = base.FontSize
	}
	if spacing == 0 {
		spacing = base.Spacing
	}
	fontFamily := a.FontFamily
	if fontFamily == "" {
		fontFamily = "pixel"
	}
	dark := base.Dark
	if themeID == "custom" {
		dark = RelativeLuminance(bg) < 0.5
	}
	style := base.Style
	if themeID == "custom" {
		style = "solid"
	}
	return ResolvedTheme{
		Preset: themeID, PresetName: base.Name, Style: style, Dark: dark,
		Background: bg, Foreground: fg, Secondary: base.Secondary, Accent: accent,
		Opacity: opacity, Frosted: frosted, Radius: radius, IconSize: iconSize,
		FontSize: fontSize, Spacing: spacing, FontFamily: fontFamily,
	}
}

// ApplyThemePreset switches themes and adopts that theme's recommended panel
// metrics. Custom colours are preserved when selecting the custom theme.
func ApplyThemePreset(cfg *Config, id string) {
	if id == "custom" {
		if cfg.Appearance.Theme == "custom" {
			// Already custom; keep the user's colours.
			return
		}
		// Start from whatever the current theme resolves to so switching to
		// Custom does not cause a jarring colour jump.
		resolved := ResolveTheme(cfg.Appearance)
		cfg.Appearance.Theme = "custom"
		cfg.Appearance.Background = resolved.Background
		cfg.Appearance.Foreground = resolved.Foreground
		cfg.Appearance.Accent = resolved.Accent
		return
	}
	p := Preset(id)
	if !IsBuiltinTheme(id) {
		p = ThemePresets[0]
	}
	cfg.Appearance.Theme = p.ID
	cfg.Appearance.Background = p.Background
	cfg.Appearance.Foreground = p.Foreground
	cfg.Appearance.Accent = p.Accent
	cfg.Appearance.Opacity = p.Opacity
	cfg.Appearance.Frosted = p.Frosted
	cfg.Appearance.Radius = p.Radius
	cfg.Appearance.WidgetSpacing = p.Spacing
	cfg.Appearance.IconSize = p.IconSize
	cfg.Appearance.FontSize = p.FontSize
	cfg.Panel.Height = p.Height
}

// Normalize clamps and repairs a configuration in place.
func Normalize(cfg *Config) {
	p := &cfg.Panel
	if p.Monitor == "" {
		p.Monitor = "primary"
	}
	if p.Edge != "bottom" {
		p.Edge = "top"
	}
	if p.WidthPercent == 0 {
		p.WidthPercent = 58
	}
	p.WidthPercent = ClampInt(p.WidthPercent, 40, 96)
	if p.Height == 0 {
		p.Height = 38
	}
	p.Height = ClampInt(p.Height, 30, 68)
	p.FloatMargin = ClampInt(p.FloatMargin, 0, 24)
	if p.AutoHideDelay <= 0 {
		p.AutoHideDelay = 650
	}
	p.AutoHideDelay = ClampInt(p.AutoHideDelay, 150, 5000)

	a := &cfg.Appearance
	if a.Theme == "" {
		a.Theme = "pixel"
	}
	if a.Theme != "custom" && !IsBuiltinTheme(a.Theme) {
		a.Theme = "pixel"
	}
	base := Preset(a.Theme)
	if !IsValidHex(a.Background) {
		a.Background = base.Background
	} else {
		a.Background = NormalizeHex(a.Background)
	}
	if !IsValidHex(a.Foreground) {
		a.Foreground = base.Foreground
	} else {
		a.Foreground = NormalizeHex(a.Foreground)
	}
	if !IsValidHex(a.Accent) {
		a.Accent = base.Accent
	} else {
		a.Accent = NormalizeHex(a.Accent)
	}
	if a.Opacity <= 0 {
		a.Opacity = base.Opacity
	}
	if a.Opacity < 0.35 {
		a.Opacity = 0.35
	}
	if a.Opacity > 1 {
		a.Opacity = 1
	}
	a.Radius = ClampInt(a.Radius, 0, 28)
	if a.IconSize == 0 {
		a.IconSize = base.IconSize
	}
	a.IconSize = ClampInt(a.IconSize, 14, 24)
	if a.FontSize == 0 {
		a.FontSize = base.FontSize
	}
	a.FontSize = ClampInt(a.FontSize, 11, 17)
	if a.WidgetSpacing == 0 {
		a.WidgetSpacing = base.Spacing
	}
	a.WidgetSpacing = ClampInt(a.WidgetSpacing, 2, 16)
	if a.FontFamily == "" {
		a.FontFamily = "pixel"
	}
	if a.FontFamily != "system" {
		a.FontFamily = "pixel"
	}
	if a.Theme != "custom" {
		// Presets own opacity/frosted characteristics; custom edits are only
		// allowed to persist via explicit values set by the UI.
		if a.Opacity < 0.35 {
			a.Opacity = 0.35
		}
	}

	normalizeWidgets(cfg)
}

func normalizeWidgets(cfg *Config) {
	seen := make(map[string]bool, len(cfg.Widgets))
	out := make([]WidgetConfig, 0, len(cfg.Widgets))
	orders := map[string]int{AlignLeft: 0, AlignCenter: 0, AlignRight: 0}
	// Sort by alignment, existing order and id so normalisation is stable.
	sort.SliceStable(cfg.Widgets, func(i, j int) bool {
		ai, aj := alignRank(cfg.Widgets[i].Align), alignRank(cfg.Widgets[j].Align)
		if ai != aj {
			return ai < aj
		}
		if cfg.Widgets[i].Order != cfg.Widgets[j].Order {
			return cfg.Widgets[i].Order < cfg.Widgets[j].Order
		}
		return cfg.Widgets[i].ID < cfg.Widgets[j].ID
	})
	for _, w := range cfg.Widgets {
		if w.ID == "" || seen[w.ID] || !IsWidgetType(w.Type) {
			continue
		}
		seen[w.ID] = true
		if w.Align != AlignLeft && w.Align != AlignCenter && w.Align != AlignRight {
			w.Align = AlignRight
		}
		if w.Size != SizeCompact && w.Size != SizeRegular && w.Size != SizeWide {
			w.Size = SizeRegular
		}
		w.Order = orders[w.Align]
		orders[w.Align]++
		if w.Config == nil {
			w.Config = map[string]string{}
		}
		merged := map[string]string{}
		for k, v := range WidgetDefaultConfig(w.Type) {
			merged[k] = v
		}
		for k, v := range w.Config {
			merged[k] = v
		}
		w.Config = merged
		out = append(out, w)
	}
	cfg.Widgets = out
}

func alignRank(a string) int {
	switch a {
	case AlignLeft:
		return 0
	case AlignCenter:
		return 1
	default:
		return 2
	}
}

// IsWidgetType reports whether typ is a known widget.
func IsWidgetType(typ string) bool {
	for _, info := range WidgetCatalog {
		if info.Type == typ {
			return true
		}
	}
	return false
}

// WidgetInfo returns metadata for a widget type.
func WidgetInfo(typ string) WidgetTypeInfo {
	for _, info := range WidgetCatalog {
		if info.Type == typ {
			return info
		}
	}
	return WidgetTypeInfo{Type: typ, Name: typ, Description: ""}
}

// WidgetDefaultConfig returns a copy of a widget type's default config map.
func WidgetDefaultConfig(typ string) map[string]string {
	out := map[string]string{}
	for k, v := range WidgetInfo(typ).Default {
		out[k] = v
	}
	return out
}

// WidgetsByAlign returns visible widgets for an alignment, sorted by order.
func WidgetsByAlign(cfg Config, align string) []WidgetConfig {
	var out []WidgetConfig
	for _, w := range cfg.Widgets {
		if w.Align == align && w.Visible {
			out = append(out, w)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Order != out[j].Order {
			return out[i].Order < out[j].Order
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// WidgetByID returns a pointer to the widget with id, or nil.
func WidgetByID(cfg *Config, id string) *WidgetConfig {
	for i := range cfg.Widgets {
		if cfg.Widgets[i].ID == id {
			return &cfg.Widgets[i]
		}
	}
	return nil
}

// AddWidget appends a new widget to the chosen alignment.
func AddWidget(cfg *Config, typ, align string) *WidgetConfig {
	if !IsWidgetType(typ) {
		return nil
	}
	if align != AlignLeft && align != AlignCenter && align != AlignRight {
		align = AlignRight
	}
	order := 0
	for _, w := range cfg.Widgets {
		if w.Align == align && w.Order >= order {
			order = w.Order + 1
		}
	}
	w := WidgetConfig{
		ID:      "w-" + randomID(),
		Type:    typ,
		Align:   align,
		Order:   order,
		Size:    SizeRegular,
		Visible: true,
		Config:  WidgetDefaultConfig(typ),
	}
	cfg.Widgets = append(cfg.Widgets, w)
	normalizeWidgets(cfg)
	added := WidgetByID(cfg, w.ID)
	if added != nil {
		cp := *added
		return &cp
	}
	return &w
}

// RemoveWidget deletes a widget by id.
func RemoveWidget(cfg *Config, id string) bool {
	for i := range cfg.Widgets {
		if cfg.Widgets[i].ID == id {
			cfg.Widgets = append(cfg.Widgets[:i], cfg.Widgets[i+1:]...)
			normalizeWidgets(cfg)
			return true
		}
	}
	return false
}

// MoveWidget swaps a widget with its neighbour in the same alignment.
// delta -1 moves toward the start, +1 toward the end.
func MoveWidget(cfg *Config, id string, delta int) bool {
	w := WidgetByID(cfg, id)
	if w == nil || delta == 0 {
		return false
	}
	list := WidgetsByAlign(*cfg, w.Align)
	// Include hidden widgets for order calculations.
	list = list[:0]
	for _, x := range cfg.Widgets {
		if x.Align == w.Align {
			list = append(list, x)
		}
	}
	idx := -1
	for i, x := range list {
		if x.ID == id {
			idx = i
			break
		}
	}
	target := idx + delta
	if idx < 0 || target < 0 || target >= len(list) {
		return false
	}
	ids := []string{list[idx].ID, list[target].ID}
	orderA, orderB := list[idx].Order, list[target].Order
	if orderA == orderB {
		// Ensure deterministic swaps before normalisation.
		orderA, orderB = idx, target
	}
	a, b := WidgetByID(cfg, ids[0]), WidgetByID(cfg, ids[1])
	a.Order, b.Order = orderB, orderA
	normalizeWidgets(cfg)
	return true
}

// SetWidgetAlign moves a widget to the end of another alignment.
func SetWidgetAlign(cfg *Config, id, align string) bool {
	if align != AlignLeft && align != AlignCenter && align != AlignRight {
		return false
	}
	w := WidgetByID(cfg, id)
	if w == nil || w.Align == align {
		return false
	}
	maxOrder := -1
	for _, x := range cfg.Widgets {
		if x.Align == align && x.Order > maxOrder {
			maxOrder = x.Order
		}
	}
	w.Align = align
	w.Order = maxOrder + 1
	normalizeWidgets(cfg)
	return true
}

// SetWidgetConfigValue sets one configuration value for a widget.
func SetWidgetConfigValue(cfg *Config, id, key, value string) bool {
	w := WidgetByID(cfg, id)
	if w == nil {
		return false
	}
	if w.Config == nil {
		w.Config = map[string]string{}
	}
	w.Config[key] = value
	return true
}

// Get returns a widget config value with a fallback.
func (w WidgetConfig) Get(key, fallback string) string {
	if w.Config == nil {
		return fallback
	}
	if v, ok := w.Config[key]; ok && v != "" {
		return v
	}
	return fallback
}

// GetBool returns a boolean widget config value.
func (w WidgetConfig) GetBool(key string, fallback bool) bool {
	v := strings.ToLower(w.Get(key, ""))
	if v == "" {
		return fallback
	}
	return v == "true" || v == "1" || v == "yes" || v == "on"
}

// GetInt returns an integer widget config value.
func (w WidgetConfig) GetInt(key string, fallback int) int {
	v := w.Get(key, "")
	if v == "" {
		return fallback
	}
	n := 0
	neg := false
	for i, r := range v {
		if i == 0 && r == '-' {
			neg = true
			continue
		}
		if r < '0' || r > '9' {
			return fallback
		}
		n = n*10 + int(r-'0')
	}
	if neg {
		return -n
	}
	return n
}

func randomID() string {
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		return "0000"
	}
	return hex.EncodeToString(b)
}

// NewShortcutID creates a random id for a custom shortcut.
func NewShortcutID() string { return "s-" + randomID() }

// Clone returns a deep copy of the configuration.
func (c Config) Clone() Config {
	out := c
	out.Widgets = make([]WidgetConfig, len(c.Widgets))
	for i, w := range c.Widgets {
		out.Widgets[i] = w
		if w.Config != nil {
			out.Widgets[i].Config = make(map[string]string, len(w.Config))
			for k, v := range w.Config {
				out.Widgets[i].Config[k] = v
			}
		}
	}
	return out
}
