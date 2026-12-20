# Troubleshooting

This guide covers the setup and behaviour questions that come up most. Each step is taken from the README, `CONTRIBUTING.md` or the source tree. Steps marked **unverified** have not been run on a Windows machine by the author of this guide; if you run one, please tell us the result in an issue.

## WebView2 runtime

Oryn draws its bar and Control Room with the Microsoft Edge WebView2 runtime. It is preinstalled on current Windows 11. On other installs, get it from the [WebView2 page](https://developer.microsoft.com/microsoft-edge/webview2/).

- If the runtime is missing, install it and start `oryn.exe` again.
- **Unverified:** the exact symptom when WebView2 is missing (no window, or an error at launch). Include what you see in a bug report.

## Building from source

Requirements are in [CONTRIBUTING.md](../CONTRIBUTING.md#development-setup). The common mistakes are:

- **`CGO_ENABLED=1` is required.** SQLite (`go-sqlite3`) and the Core Audio helpers need cgo.
- **MinGW-w64 GCC must be on `PATH`.** MSYS2 UCRT64 and w64devkit both work. Check with `gcc --version` in the same terminal you build from.
- **Build the frontend first.** `frontend/dist` is embedded into the Go binary at build time. Run `npm run build` in `frontend/` before `go build`.

```powershell
cd oryn\frontend
npm install
npm run build
cd ..
go build -ldflags="-H windowsgui -s -w" -o oryn.exe ./cmd/focusflow-wails
```

## App does not start, or the window is blank

- The release build is a GUI app (built with `-H=windowsgui`), so it is not attached to a console. Running `oryn.exe` or `oryn.exe -settings` from PowerShell usually prints nothing, even when something is wrong. Do not rely on terminal output: note what you see on screen instead.
- **Unverified:** what a blank window means in practice. Please include your Windows version, the WebView2 runtime version and what you see on screen in a bug report, plus any terminal output if you have it.

## Settings and where they are stored

- Settings, pinned apps, widgets and shortcuts are stored in SQLite at `%APPDATA%\Oryn\oryn.db`.
- The Control Room opens with `oryn.exe -settings` or from the bar.
- **To reset:** quit Oryn, then delete `%APPDATA%\Oryn`. The store creates the folder and a new database on the next start (`internal/store/store.go`).
- **To back up:** quit Oryn, then copy `%APPDATA%\Oryn\oryn.db`. The database runs in WAL mode, so copy `oryn.db-wal` and `oryn.db-shm` too if they exist.
- **To uninstall:** delete `%LOCALAPPDATA%\Programs\Oryn`, remove the Start Menu and Desktop shortcuts, and optionally delete `%APPDATA%\Oryn` to clear settings.

## Controls that are disabled

Oryn disables a control rather than faking it. Two common cases:

- **Previous and next** are enabled only when the active media session reports that skipping is supported. A single YouTube video, for example, does not report it, so the buttons stay off.
- **Brightness** is disabled when the display does not expose brightness through WMI. Some external monitors do not.

Play/pause is disabled when the media session does not report that it can toggle.

Two more things look like missing controls but are current limits:

- **Timeline seeking.** The timeline progress bar is read-only; there is no scrubbing yet.
- **Album art.** Now Playing shows a pixel music tile instead of the album art, because album art is not read from the system media session (SMTC) yet.

## Features that are not active yet

These are listed as inactive in the Control Room and in the README roadmap:

- Album art in Now Playing (a pixel music tile is shown instead)
- Timeline seeking (the progress bar is read-only)
- Auto-hide
- Reserved screen space
- Tray icon
- Dragging the bar directly

If you expected one of these to work, it is not a bug in the current release.

## Windows 10 and Windows 11

Oryn requires Windows 10 or 11 (x64). The v0.1.0 release notes say it has been tested on Windows 11. Windows 10 is not listed as tested. If you run it on Windows 10, please say so in an issue, including what works and what does not.

## Reporting a problem

Include:

1. Windows version and build number
2. WebView2 runtime version, if you know it
3. Oryn version (`oryn.exe` release tag or commit)
4. Steps to reproduce, and what you expected
5. A screenshot, and any terminal output if you have it (the release build usually prints nothing)
