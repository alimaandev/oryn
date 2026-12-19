# Oryn

Oryn is a pixel-art desktop panel for Windows — a slim top bar with a launcher, pinned apps, a window switcher, Now Playing controls and system status, backed by a Control Center popup and a full Control Room settings window.

Built with Go, Wails v3, Svelte 5 and native Windows APIs (SMTC, Core Audio, DWM, WMI).

## Features

- **Panel** — floating pixel-glass top bar with:
  - Oryn launcher button and pinned application tiles
  - **Spaces** window switcher: `<` / `>` cycle open windows, center opens Task View
  - **Now Playing** pill: current song or video title/artist with previous, play/pause and next controls
  - **Quick Status** cluster: Wi-Fi, volume, battery, CPU/RAM, and a pixel clock with calendar popup
- **Control Center** popup — quick tiles for Wi-Fi, Bluetooth, Display and Sound, live CPU/RAM readout, Now Playing card with interpolated progress, volume slider, brightness (when the display supports it) and power actions:
  - Restart / Shut down ask for a second confirming click; lock and sleep run immediately
- **Control Room** settings window — General, Appearance, Panel, Widgets, Applications, Displays, Shortcuts and About, persisted to SQLite
- **Now Playing** — Windows System Media Transport Controls (SMTC) integration for Chrome, Edge, Firefox, Spotify, Media Player and other players that publish a media session:
  - Title, artist, source app, playback state and timeline
  - Play / pause toggle and skip previous / next (enabled only when the active session reports support)
  - Progress interpolation between polls
- **Native Windows integration** — window cycling and Task View, volume, brightness, Wi-Fi, battery, power actions, Run at startup, single-instance launch with a command pipe, and data stored in `%APPDATA%\Oryn\oryn.db`

## Tech stack

- Go + [Wails v3](https://v3.wails.io/)
- Svelte 5 + TypeScript + Vite
- SQLite via `go-sqlite3`
- Win32 / Core Audio / WinRT SMTC for system integration

## Prerequisites (Windows)

- Windows 10 or 11 (x64)
- Go 1.27.4+ (as pinned in `go.mod`)
- Node.js 20+ and npm
- MinGW-w64 GCC (`CGO_ENABLED=1` is required for SQLite and the Core Audio helpers)

## Build & Run

1. Install frontend dependencies and build `frontend/dist`:
   ```powershell
   cd frontend
   npm install
   npm run build
   cd ..
   ```
   `frontend/dist` is generated and not committed, but it is required by `go:embed` before building the Go binary.

2. Build the GUI app:
   ```powershell
   go build -ldflags="-H windowsgui -s -w" -o oryn.exe ./cmd/focusflow-wails
   ```

3. Run it:
   ```powershell
   .\oryn.exe
   ```

Open the Control Room directly with `.\oryn.exe -settings`. If Oryn is already running, the request is forwarded to the running instance.

For live hot-reload development with the Wails v3 CLI:

```powershell
wails3 dev
```

## Development checks

```powershell
cd frontend
npm run check
npm run build
cd ..
go test ./internal/platform ./internal/store
```

## Project layout

| Path | Purpose |
| --- | --- |
| `cmd/focusflow-wails` | Wails app entry point: single-instance guard, window setup |
| `internal/wailsapp` | Wails service (bindings, events, state), window geometry |
| `internal/platform` | Native Windows integration: SMTC media, Core Audio volume, brightness, network, battery, window cycling, single instance, power actions |
| `internal/media` | Now Playing polling service |
| `internal/store` | SQLite persistence and migrations |
| `internal/model` | Config, themes, widget catalog, defaults |
| `internal/launcher` | Start Menu and custom shortcut indexing |
| `internal/sysinfo` | System readings aggregation |
| `frontend` | Svelte 5 UI (panel, popups, Control Room) |
| `docs` | Earliest screenshots (pre-Oryn branding) |

The Fyne-based prototype (`cmd/focusflow`, `internal/app`, `internal/panel`, `internal/settingsui`, `internal/ui`) is retained for reference only; `cmd/focusflow-wails` is the Oryn app.

## Notes and current limitations

- Album art is not exposed through SMTC here, so Now Playing uses a pixel music tile.
- Next and previous are enabled only when the active media session reports skip support (a single YouTube video does not).
- Brightness controls are disabled when the display does not expose brightness through WMI.
- Auto-hide, reserved space, tray icon and panel dragging are not implemented yet and are shown as inactive in the settings UI.
