<div align="center">
  <img src="frontend/src/lib/assets/oryn-logo.png" alt="Oryn logo" width="150" />
  <h1>Oryn</h1>
  <p><strong>A pixel-art desktop panel for Windows.</strong><br />
  App launcher, window switcher, Now Playing media controls and system status — in one slim, always-ready top bar.</p>
  <p>
    <a href="#quick-start"><img src="https://img.shields.io/badge/Platform-Windows%2010%20%7C%2011-4D6BFE?style=flat-square" alt="Platform: Windows 10 and 11" /></a>
    <a href="go.mod"><img src="https://img.shields.io/badge/Stack-Go%20%C2%B7%20Wails%20v3%20%C2%B7%20Svelte%205-FF6B57?style=flat-square" alt="Stack: Go, Wails v3, Svelte 5" /></a>
    <a href="LICENSE"><img src="https://img.shields.io/github/license/alimaandev/oryn?style=flat-square&color=3DA639" alt="License: MIT" /></a>
    <a href="https://github.com/alimaandev/oryn/commits/main"><img src="https://img.shields.io/github/last-commit/alimaandev/oryn/main?style=flat-square&color=7CC6F2" alt="Last commit" /></a>
  </p>
</div>

<p align="center">
  <img src="docs/screenshots/oryn-hero.png" alt="Oryn on Windows: the pixel-art top bar, the Control Room settings window and the Control Center popup" width="100%" />
</p>

**Oryn** is a free, open-source **pixel-art desktop panel and top bar for Windows 10/11** — a retro, deeply customizable alternative to the default Windows taskbar. It is a native desktop app built with **Go**, **Wails v3**, **Svelte 5** and **SQLite**, and it talks directly to Windows through Win32, WMI, Core Audio, the WLAN API and the System Media Transport Controls (SMTC). Everything runs locally: no browser tabs, no accounts, no telemetry.

## Features

### On the bar

| Widget | What it does |
| --- | --- |
| **Oryn launcher** | Opens the application launcher: Start Menu apps, packaged (UWP) apps and your own shortcuts, with instant search. |
| **Pinned apps** | One-click tiles for the applications you pin. |
| **Spaces** | Window switcher — `‹` and `›` cycle through open windows, the center button opens Task View. |
| **Now Playing** | Current song or video with title, artist, and previous / play-pause / next controls. Click it to open the Control Center. |
| **Quick Status** | CPU load, Wi-Fi, master volume and battery chips. Click the cluster to open the Control Center, or the sliders button to open the Control Room. |
| **Clock** | Pixel clock (12h or 24h) and date. Click it for the calendar popup. |

Every widget can be shown, hidden, aligned left / center / right and reordered from the Control Room.

### Control Center

- **Quick tiles** for Wi-Fi, Bluetooth, Display and Sound that jump straight to the matching Windows settings page.
- **Live system card** with CPU load, RAM usage and network throughput, refreshed while the popup is open.
- **Now Playing card** with title, artist, source app, a smoothly interpolated progress bar and transport controls when the player supports them.
- **Volume slider** with mute, plus a **brightness slider** when the display exposes brightness through WMI (otherwise a shortcut to Windows display settings).
- **Shortcuts** to the Control Room and Windows Settings.
- **Power row** — Lock, Sleep, Restart and Shut down. Restart and Shut down ask for a second confirming click by default.

### Control Room

| Tab | What you can do |
| --- | --- |
| **General** | Startup & session (launch with Windows, confirm power actions, index Windows utilities), motion/animation, local data and reset. |
| **Appearance** | Theme presets, ink & accent colours, glass, opacity and corner radius, typography, icon size and panel scale. |
| **Panel** | Choose the monitor, placement and size, floating mode, width/height and always-on-top. |
| **Widgets** | Show or hide, align, reorder and add widgets; each widget type has its own defaults. |
| **Applications** | Curate pinned apps and the launcher library. |
| **Displays** | Monitor overview and quick links to Windows display settings. |
| **Shortcuts** | Manage your own launcher entries. |
| **About** | Version, data folder, handy keys and diagnostics. |

### Native Windows integration

- **SMTC Now Playing** — reads the active media session from Chrome, Edge, Firefox, Spotify, Media Player and any other player that publishes one, and sends play / pause / toggle / previous / next back.
- **Window switching** — cycles through open windows and opens Task View.
- **System readings** — Core Audio master volume and mute, WMI brightness, WLAN Wi-Fi status, battery, CPU, memory and network sampling.
- **Power actions** — lock, sleep, restart and shut down.
- **Single instance** — launching Oryn again forwards `-settings` to the running instance over a named pipe instead of opening a second app.
- **Local-first storage** — configuration, widgets, pinned apps and shortcuts live in SQLite at `%APPDATA%\Oryn\oryn.db`.

## Screenshots

| Control Center | Control Room |
| --- | --- |
| <img src="docs/screenshots/oryn-control-center.png" alt="Oryn Control Center popup with quick tiles, Now Playing card, volume slider and power controls" width="250" /> | <img src="docs/screenshots/oryn-control-room.png" alt="Oryn Control Room settings window showing the Widgets tab and Now Playing row" width="640" /> |

<p align="center">
  <img src="docs/screenshots/oryn-bar.png" alt="The Oryn top bar: launcher, pinned apps, Spaces switcher, Now Playing pill, status cluster and pixel clock" width="100%" />
</p>

## Quick start

**Requirements**

| Requirement | Notes |
| --- | --- |
| **Windows 10 or 11 (x64)** | Uses the Microsoft Edge WebView2 runtime, preinstalled on current Windows 11. |
| **Go 1.27.4+** | As pinned in `go.mod`. |
| **Node.js 20+ and npm** | Needed to build the Svelte frontend. |
| **MinGW-w64 GCC** | `CGO_ENABLED=1` is required for SQLite and the Core Audio helpers — keep `gcc` on your `PATH`. |

**Build and run** (PowerShell)

```powershell
git clone https://github.com/alimaandev/oryn.git
cd oryn\frontend
npm install
npm run build
cd ..
go build -ldflags="-H windowsgui -s -w" -o oryn.exe ./cmd/focusflow-wails
.\oryn.exe
```

> `frontend/dist` is generated and not committed, but it is embedded into Go with `go:embed` — build it before running `go build`.

Oryn appears as a floating bar on your chosen monitor. Open the Control Room at any time with `.\oryn.exe -settings`; if Oryn is already running, the command is forwarded to it.

## Usage

```powershell
.\oryn.exe              # start Oryn (or focus the running instance)
.\oryn.exe -settings    # open the Control Room in the running instance
```

- **Panel** — the bar docks to the top of the selected monitor. Drag-free by design: pick monitor, width, height and margins in **Control Room → Panel**.
- **Control Center** — click the Now Playing pill, the Quick Status cluster, or the clock's neighbours to open the relevant popup.
- **Data** — delete or back up `%APPDATA%\Oryn\oryn.db` to reset or migrate your setup. Widget choices, appearance, pins and shortcuts survive restarts.

## How it works

```mermaid
flowchart LR
    subgraph ui["Svelte 5 UI · WebView2"]
        panel["Panel"] --> popups["Control Center & popups"]
        popups --> room["Control Room"]
    end
    ui <-->|"Wails v3 bindings & events"| service["FocusService"]
    service --> sysinfo["sysinfo"]
    service --> media["media"]
    service --> launcher["launcher"]
    service --> store[("SQLite · oryn.db")]
    sysinfo --> win["Win32 · Core Audio · WMI · WLAN"]
    media --> smtc["SMTC media sessions"]
    launcher --> apps["Start Menu · shortcuts · UWP"]
    service --> shell["Windows · power · startup · single instance"]
```

A single Wails service exposes typed Go methods to the Svelte frontend and pushes `sysinfo:update` / `media:update` events as state changes. The UI is plain Svelte 5 runes with hand-drawn pixel icons and custom CSS — no UI framework, no chart library, no CSS framework.

## Project structure

| Path | Purpose |
| --- | --- |
| `cmd/focusflow-wails` | Wails app entry point: single-instance guard, window setup |
| `internal/wailsapp` | Wails service (bindings, events, state) and window geometry |
| `internal/platform` | Native Windows integration: SMTC media, Core Audio, brightness, WLAN, window cycling, single instance, power actions |
| `internal/media` | Now Playing polling service |
| `internal/store` | SQLite persistence and widget migrations |
| `internal/model` | Config, themes, widget catalog, defaults |
| `internal/launcher` | Start Menu, shortcut and UWP app indexing |
| `internal/sysinfo` | System readings aggregation |
| `frontend` | Svelte 5 + TypeScript UI (panel, popups, Control Room) |
| `docs/screenshots` | Screenshots used in this README and early design captures |

The Fyne-based prototype (`cmd/focusflow`, `internal/app`, `internal/panel`, `internal/settingsui`, `internal/ui`) is kept for reference only; `cmd/focusflow-wails` is the Oryn app.

## Development

```powershell
# Go unit tests
go test ./internal/platform ./internal/store

# Frontend type check and production build
cd frontend
npm run check
npm run build
```

The Go tests cover platform helpers, the window-cycling ring buffer, single-instance ownership and message delivery, media app display names and timeline math, and the Now Playing widget upgrade seed.

For live reload with the Wails v3 CLI:

```powershell
wails3 dev
```

## Limitations & roadmap

- Album art is not exposed through SMTC here, so Now Playing uses a pixel music tile.
- Previous / next are enabled only when the active media session reports skip support (a single YouTube video does not).
- Timeline progress is read-only — there is no seek-bar scrubbing yet.
- Brightness controls are disabled when the display does not expose brightness through WMI.
- Auto-hide, screen-space reservation, tray icon and dragging the bar directly are **not yet active** and are shown as inactive in the Control Room.

Ideas on the roadmap: album-art lookup, seek support, global hotkeys, a tray icon, auto-hide and third-party widgets.

## Contributing

Contributions, bug reports and ideas are welcome.

1. Open an issue to discuss a bug or a larger change before sending code.
2. Keep pull requests focused; one feature or fix per PR.
3. Run `go test ./internal/platform ./internal/store` and `npm run check` before submitting.
4. Adding a widget? Update the model catalog, the panel renderer and the Widgets tab so it stays configurable.

## License

[MIT](LICENSE) © 2026 Ali Sher

## Acknowledgments

- [Wails v3](https://v3.wails.io/), [Svelte 5](https://svelte.dev/) and [Fontsource](https://fontsource.org/)
- Typefaces: Jersey 10, Pixelify Sans, Silkscreen and Plus Jakarta Sans (see `internal/assets/fonts/OFL.txt`)
- Built with Go, SQLite and the Win32 / WinRT APIs
