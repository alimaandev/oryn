package ui

import (
	"fmt"
	"image/color"
	"strings"
	"sync"

	"fyne.io/fyne/v2"
)

// iconPaths holds 24x24 stroke icons. {c} is replaced by the requested colour.
// Solid marks inside an icon opt out of stroke with fill="{c}" stroke="none".
var iconPaths = map[string]string{
	"launcher":      `<rect x="3.5" y="3.5" width="7" height="7" rx="2"/><rect x="13.5" y="3.5" width="7" height="7" rx="2"/><rect x="3.5" y="13.5" width="7" height="7" rx="2"/><rect x="13.5" y="13.5" width="7" height="7" rx="2"/>`,
	"wifi":          `<path d="M2.5 9a15 15 0 0 1 19 0"/><path d="M5.5 12.5a10.5 10.5 0 0 1 13 0"/><path d="M8.7 16a5.8 5.8 0 0 1 6.6 0"/><circle cx="12" cy="19.3" r="1.2" fill="{c}" stroke="none"/>`,
	"wifi-off":      `<path d="M3 3l18 18"/><path d="M8.5 16a5.8 5.8 0 0 1 4.2-.7"/><path d="M5 12.3a11 11 0 0 1 3.5-2.2"/><path d="M2.5 9a15 15 0 0 1 4.2-3"/><path d="M10.5 6.1A15 15 0 0 1 21.5 9"/><path d="M14.7 10.4a10.5 10.5 0 0 1 3.8 2.1"/><circle cx="12" cy="19.3" r="1.2" fill="{c}" stroke="none"/>`,
	"volume":        `<path d="M4 9.5h3l4.5-3.8v12.6L7 14.5H4a1 1 0 0 1-1-1v-3a1 1 0 0 1 1-1z"/><path d="M15.5 9a4.3 4.3 0 0 1 0 6"/><path d="M18.3 6.3a8.2 8.2 0 0 1 0 11.4"/>`,
	"volume-mute":   `<path d="M4 9.5h3l4.5-3.8v12.6L7 14.5H4a1 1 0 0 1-1-1v-3a1 1 0 0 1 1-1z"/><path d="M16 9.5l5 5"/><path d="M21 9.5l-5 5"/>`,
	"battery":       `<rect x="2.5" y="7.5" width="16" height="9" rx="2.6"/><path d="M21.5 10.5v3"/><rect x="5" y="10" width="7" height="4" rx="1" fill="{c}" stroke="none"/>`,
	"battery-charge": `<rect x="2.5" y="7.5" width="16" height="9" rx="2.6"/><path d="M21.5 10.5v3"/><path d="M11.8 8.2l-3.1 4.8h2.8l-.9 3.8 3.4-4.8h-2.8z" fill="{c}" stroke="none"/>`,
	"chevron-left":  `<path d="M14.5 5.5L8 12l6.5 6.5"/>`,
	"chevron-right": `<path d="M9.5 5.5L16 12l-6.5 6.5"/>`,
	"chevron-up":    `<path d="M5.5 14.5L12 8l6.5 6.5"/>`,
	"chevron-down":  `<path d="M5.5 9.5L12 16l6.5-6.5"/>`,
	"sliders":       `<path d="M4 7h8.5"/><path d="M17.5 7H20"/><circle cx="15" cy="7" r="2.2"/><path d="M4 12h2.5"/><path d="M11.5 12H20"/><circle cx="9" cy="12" r="2.2"/><path d="M4 17h10.5"/><path d="M19.5 17H20"/><circle cx="17" cy="17" r="2.2"/>`,
	"calendar":      `<rect x="3.5" y="5" width="17" height="15.5" rx="3"/><path d="M3.5 10h17"/><path d="M8 3v4M16 3v4"/>`,
	"clock":         `<circle cx="12" cy="12" r="8.8"/><path d="M12 7.2V12l3.2 2"/>`,
	"search":        `<circle cx="11" cy="11" r="6.8"/><path d="M20 20l-4.2-4.2"/>`,
	"pin":           `<path d="M9 3.5h6l-1 5 3 3v1.5H7V11.5l3-3z"/><path d="M12 13v7.5"/>`,
	"pin-filled":    `<path d="M9 3.5h6l-1 5 3 3v1.5H7V11.5l3-3z" fill="{c}"/><path d="M12 13v7.5"/>`,
	"close":         `<path d="M6 6l12 12M18 6L6 18"/>`,
	"minus":         `<path d="M5 12h14"/>`,
	"check":         `<path d="M4.5 12.5l5 5L19.5 7"/>`,
	"plus":          `<path d="M12 5v14M5 12h14"/>`,
	"trash":         `<path d="M4 7h16"/><path d="M9 7V4.5h6V7"/><path d="M6.5 7l.9 12.2a1.5 1.5 0 0 0 1.5 1.3h6.2a1.5 1.5 0 0 0 1.5-1.3L17.5 7"/><path d="M10 11v5.5M14 11v5.5"/>`,
	"arrow-up":      `<path d="M12 19V5M6 11l6-6 6 6"/>`,
	"arrow-down":    `<path d="M12 5v14M6 13l6 6 6-6"/>`,
	"power":         `<path d="M12 3v9"/><path d="M6.3 6.8a8 8 0 1 0 11.4 0"/>`,
	"lock":          `<rect x="5" y="10.5" width="14" height="10" rx="3"/><path d="M8 10.5V8a4 4 0 0 1 8 0v2.5"/><circle cx="12" cy="15.5" r="1.2" fill="{c}" stroke="none"/>`,
	"moon":          `<path d="M20 14.5A8.5 8.5 0 0 1 9.5 4 8.5 8.5 0 1 0 20 14.5z"/>`,
	"logout":        `<path d="M10 4H6.5A2.5 2.5 0 0 0 4 6.5v11A2.5 2.5 0 0 0 6.5 20H10"/><path d="M9.5 12h10"/><path d="M15.5 8l4 4-4 4"/>`,
	"restart":       `<path d="M20 12a8 8 0 1 1-2.6-5.9"/><path d="M20 4.5V9h-4.5"/>`,
	"workspaces":    `<rect x="3" y="7" width="13" height="12" rx="2.5"/><path d="M8 4h10.5A2.5 2.5 0 0 1 21 6.5V16"/>`,
	"taskview":      `<rect x="3" y="5" width="11" height="4.4" rx="1.4"/><rect x="3" y="11" width="11" height="4.4" rx="1.4"/><rect x="16.5" y="5" width="4.5" height="10.4" rx="1.4"/>`,
	"sun":           `<circle cx="12" cy="12" r="4"/><path d="M12 2.5v2.2M12 19.3v2.2M2.5 12h2.2M19.3 12h2.2M5.3 5.3l1.6 1.6M17.1 17.1l1.6 1.6M18.7 5.3l-1.6 1.6M6.9 17.1l-1.6 1.6"/>`,
	"monitor":       `<rect x="2.5" y="4" width="19" height="12.5" rx="2.5"/><path d="M8.5 20.5h7M12 16.5v4"/>`,
	"info":          `<circle cx="12" cy="12" r="9"/><path d="M12 11v5.5"/><circle cx="12" cy="7.8" r="1.1" fill="{c}" stroke="none"/>`,
	"external":      `<path d="M14 4h6v6"/><path d="M20 4l-9 9"/><path d="M18 14v3.5a2.5 2.5 0 0 1-2.5 2.5h-8A2.5 2.5 0 0 1 5 17.5v-8A2.5 2.5 0 0 1 7.5 7H11"/>`,
	"palette":       `<path d="M12 3a9 9 0 1 0 0 18c1.3 0 2-.9 2-2 0-.6-.2-1-.5-1.4-.3-.4-.5-.8-.5-1.3 0-1.1.9-2 2-2h2.3A3.7 3.7 0 0 0 21 10.6 9 9 0 0 0 12 3z"/><circle cx="7.7" cy="11.5" r="1" fill="{c}" stroke="none"/><circle cx="10" cy="7.5" r="1" fill="{c}" stroke="none"/><circle cx="14.5" cy="7.3" r="1" fill="{c}" stroke="none"/>`,
	"widgets":       `<path d="M12 3l8.5 4.7L12 12.4 3.5 7.7z"/><path d="M3.5 12l8.5 4.7 8.5-4.7"/><path d="M3.5 16.3L12 21l8.5-4.7"/>`,
	"rocket":        `<path d="M12 3c3.5 1 6 4.2 6 8.2 0 2-.7 3.7-1.9 5.1H7.9A8 8 0 0 1 6 11.2C6 7.2 8.5 4 12 3z"/><circle cx="12" cy="10" r="1.8"/><path d="M8.4 16.4L6.5 19l2.6-.8M15.6 16.4l1.9 2.6-2.6-.8"/>`,
	"edit":          `<path d="M4 20l4.2-1 10.6-10.6a2.2 2.2 0 0 0 0-3.1l-.1-.1a2.2 2.2 0 0 0-3.1 0L5 15.8z"/><path d="M14 6.5l3.5 3.5"/>`,
	"folder":        `<path d="M3 7.5A2.5 2.5 0 0 1 5.5 5h3.6l2 2.3h7.4A2.5 2.5 0 0 1 21 9.8v7.7a2.5 2.5 0 0 1-2.5 2.5h-13A2.5 2.5 0 0 1 3 17.5z"/>`,
	"refresh":       `<path d="M4 12a8 8 0 0 1 13.7-5.6L20 8.5"/><path d="M20 4v4.5h-4.5"/><path d="M20 12a8 8 0 0 1-13.7 5.6L4 15.5"/><path d="M4 20v-4.5h4.5"/>`,
	"dot":           `<circle cx="12" cy="12" r="4" fill="{c}" stroke="none"/>`,
	"apps":          `<rect x="3.5" y="3.5" width="7" height="7" rx="2"/><rect x="13.5" y="3.5" width="7" height="7" rx="2"/><rect x="3.5" y="13.5" width="7" height="7" rx="2"/><path d="M17 13.5v7M13.5 17h7"/>`,
	"eye":           `<path d="M2.5 12S6 5.5 12 5.5 21.5 12 21.5 12 18 18.5 12 18.5 2.5 12 2.5 12z"/><circle cx="12" cy="12" r="3"/>`,
	"eye-off":       `<path d="M3 3l18 18"/><path d="M10.6 5.7A9.8 9.8 0 0 1 12 5.5c6 0 9.5 6.5 9.5 6.5a16.6 16.6 0 0 1-3.2 4"/><path d="M6.3 6.8A16.4 16.4 0 0 0 2.5 12S6 18.5 12 18.5c1.5 0 2.9-.4 4.1-1"/><path d="M9.9 9.9a3 3 0 0 0 4.2 4.2"/>`,
	"bolt":          `<path d="M13 2.5L4.5 13.5H11l-1 8 8.5-11H12z"/>`,
	"grid":          `<rect x="3.5" y="3.5" width="17" height="17" rx="3"/><path d="M3.5 9.5h17M3.5 15h17M9.5 3.5v17"/>`,
	"keyboard":      `<rect x="2.5" y="6" width="19" height="12" rx="3"/><path d="M6.5 10h1M10 10h1M13.5 10h1M17 10h.5M7.5 14h9"/>`,
	"terminal":      `<rect x="2.5" y="4" width="19" height="16" rx="3"/><path d="M7 9.5l3 2.7-3 2.7M12.5 15h4.5"/>`,
}

var iconCache sync.Map

func colorHex(c color.Color) string {
	if c == nil {
		return "#FFFFFF"
	}
	n := color.NRGBAModel.Convert(c).(color.NRGBA)
	return fmt.Sprintf("#%02X%02X%02X", n.R, n.G, n.B)
}

// HasIcon reports whether a named vector icon exists.
func HasIcon(name string) bool {
	_, ok := iconPaths[name]
	return ok
}

// Icon returns a tinted SVG resource for the named icon. Results are cached by
// icon name and colour.
func Icon(name string, col color.Color, px float32) fyne.Resource {
	body, ok := iconPaths[name]
	if !ok {
		body = iconPaths["dot"]
	}
	hex := colorHex(col)
	key := name + "|" + hex
	if v, found := iconCache.Load(key); found {
		return v.(fyne.Resource)
	}
	body = strings.ReplaceAll(body, "{c}", hex)
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="` + hex +
		`" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round">` + body + `</svg>`
	res := fyne.NewStaticResource(fmt.Sprintf("icon-%s-%s.svg", name, strings.TrimPrefix(hex, "#")), []byte(svg))
	iconCache.Store(key, res)
	return res
}

// AppLogo returns the FocusFlow application icon as an SVG resource.
func AppLogo() fyne.Resource {
	const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="256" height="256" viewBox="0 0 256 256">
<defs>
<linearGradient id="g" x1="0" y1="0" x2="1" y2="1">
<stop offset="0" stop-color="#38A3FF"/><stop offset="0.55" stop-color="#0A84FF"/><stop offset="1" stop-color="#5856D6"/>
</linearGradient>
</defs>
<rect x="12" y="12" width="232" height="232" rx="56" fill="url(#g)"/>
<rect x="46" y="78" width="164" height="34" rx="17" fill="#FFFFFF" fill-opacity="0.95"/>
<circle cx="76" cy="148" r="17" fill="#FFFFFF" fill-opacity="0.95"/>
<circle cx="128" cy="148" r="17" fill="#FFFFFF" fill-opacity="0.72"/>
<circle cx="180" cy="148" r="17" fill="#FFFFFF" fill-opacity="0.5"/>
<rect x="46" y="184" width="86" height="14" rx="7" fill="#FFFFFF" fill-opacity="0.45"/>
</svg>`
	return fyne.NewStaticResource("focusflow-logo.svg", []byte(svg))
}
