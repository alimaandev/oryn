# Contributing to Oryn

Thanks for considering a contribution! Oryn is a small, native, local-first desktop app, and focused PRs are the easiest to review and merge.

## Good first contributions

- **Bug reports** with clear reproduction steps, screenshots and Windows / display details.
- **Widget or theme ideas** that fit the existing widget catalog and Control Room.
- **Native Windows integrations** — media, audio, display, network, power, shortcuts.
- **Docs, landing page and installer polish** in `README.md`, `site/` and `site/install.ps1`.
- **Fixes for the limitations** listed in the README roadmap. If you want to pick one up, comment on the matching issue first so we don't duplicate work.

For anything larger than a bug fix, please open an issue or start a Discussion before writing code.

## Development setup

**Prerequisites**

| Requirement | Notes |
| --- | --- |
| Windows 10 or 11 (x64) | Needs the Microsoft Edge WebView2 runtime (preinstalled on current Windows 11). |
| Go 1.27.4+ | The version pinned in `go.mod`. |
| Node.js 20+ and npm | Node 22 is used in CI. |
| MinGW-w64 GCC | `CGO_ENABLED=1` is required for SQLite (`go-sqlite3`) and the Core Audio helpers. MSYS2 UCRT64 or w64devkit both work — keep `gcc` on your `PATH`. |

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

`frontend/dist` is generated and not committed, but it is embedded into the Go binary at build time — always build the frontend before `go build`.

The exe icon and version resource come from `cmd/focusflow-wails/oryn.rc` compiled to `cmd/focusflow-wails/rsrc_windows_amd64.syso`. The compiled `.syso` is committed, so a normal build needs nothing extra. After changing the icon or `oryn.rc`, regenerate it with the `windres` tool shipped with MinGW-w64:

```powershell
windres -O coff -I cmd/focusflow-wails -i cmd/focusflow-wails/oryn.rc -o cmd/focusflow-wails/rsrc_windows_amd64.syso
```

## Checks before opening a PR

Run everything CI runs:

```powershell
# From the repository root, with MinGW-w64's gcc on PATH
go test ./internal/platform ./internal/store ./internal/media ./internal/model ./internal/wailsapp -count=1
go vet -unsafeptr=false ./internal/platform ./internal/store ./internal/media ./internal/model ./internal/wailsapp ./cmd/focusflow-wails
go build -ldflags="-H windowsgui -s -w" -o oryn.exe ./cmd/focusflow-wails

# Frontend
cd frontend
npm run check
npm run build
```

`-unsafeptr=false` is needed because the Win32 bindings intentionally pass `uintptr` values through `unsafe.Pointer` to Windows APIs.

CI runs these checks on every push and pull request against `main` (see `.github/workflows/ci.yml`).

## Project conventions

### Honesty about unfinished features

Oryn never fakes a control. If a capability is not implemented or the current machine does not support it (auto-hide, reserved screen space, tray icon, dragging the panel, brightness on displays without WMI brightness), the UI keeps it **disabled or hidden and labelled "Not yet active"**. New work should follow the same rule rather than wiring up a dead button.

### Local-first, zero telemetry

Oryn makes no analytics or background network calls, and the next release must keep it that way. Configuration, widgets, pinned apps and shortcuts belong in the local SQLite database (`%APPDATA%\Oryn\oryn.db`) through `internal/store`. If you propose a feature that needs the network, open an issue first — it will usually be out of scope.

### Tests must not touch real power state

Automated tests and scripts must **never** trigger shutdown, restart, sign-out, sleep or lock. Virtual desktop switching is fine. If you test destructive power actions by hand, only do so when you are ready for the result.

### Go

- Keep the `focusflow` module path (`go.mod`) and the `cmd/focusflow-wails` entry point as they are.
- Service methods exposed to the frontend live on `FocusService` in `internal/wailsapp`; native Windows calls live in `internal/platform`.
- Windows-only files use the `_windows.go` suffix and the `//go:build windows` constraint.
- Use `gofmt`; no new dependency without a clear reason.

### Frontend (Svelte 5 + TypeScript)

- UI lives in `frontend/src/lib/components` — `panel/` widgets, `popovers/` (launcher, Control Center, calendar), `settings/` (Control Room and its `tabs/`).
- Use **Svelte 5 runes** (`$state`, `$derived`, `$effect`, `$props`) and the typed helpers in `frontend/src/lib/stores/focusStore.svelte.ts`. Shared types are in `frontend/src/lib/types.ts`.
- Visual tokens live in `frontend/src/lib/styles/tokens.css` — use CSS variables instead of one-off colours. Typography: **Jersey 10** for display, **Pixelify Sans** for pixel body text, **Silkscreen** for micro labels, **Plus Jakarta Sans** for long-form body copy. The status cluster in the bar uses the body font (not pixel fonts) for legibility.
- Icons are hand-drawn pixel-style SVGs — extend `PixelIcon.svelte` instead of adding an icon package.
- Read the existing components before inventing a new pattern; settings are applied live through the theme helpers in `frontend/src/lib/theme.ts`.

### Adding or changing a widget

1. **Model** — add or update the widget definition, defaults and catalog in `internal/model`.
2. **Persistence** — make sure existing databases pick up the new widget through the migrations and seed logic in `internal/store`; never reset a user's stored layout.
3. **UI** — add the renderer under `frontend/src/lib/components/panel/` and render it from `Panel.svelte`.
4. **Control Room** — make it show / hide, align, reorder and configure in the Widgets tab.
5. **Docs** — update the features table and roadmap in `README.md`.

### Website and installer

`site/` is a plain static landing page (no build step, self-hosted fonts in `site/assets`) deployed to GitHub Pages by `.github/workflows/pages.yml`. `site/install.ps1` is the one-line PowerShell installer; test changes to it with `-NoLaunch` first.

## Commit and pull request style

- Keep each commit focused; history uses short conventional-style subjects such as `feat(media): ...`, `fix(panel): ...`, `docs: ...`.
- Branch from `main`, rebase or merge `main` before opening a PR, and describe **what** changed and **how you tested it** using the PR template.
- UI changes should include a screenshot or short recording.
- One feature or fix per PR. Don't mix refactors with behaviour changes unless they are inseparable.
- Link the issue your PR closes (`Closes #123`).

## Reporting bugs and security issues

- Open a bug report with the issue template and include diagnostics from **Control Room → About**.
- Report vulnerabilities **privately** — follow [SECURITY.md](SECURITY.md). Never file them as public issues.

## Code of Conduct

By participating you agree to follow our [Code of Conduct](CODE_OF_CONDUCT.md). Be kind, be honest about what works, and assume good faith.

## Legacy prototype

The Fyne-based prototype (`cmd/focusflow`, `internal/app`, `internal/panel`, `internal/settingsui`, `internal/ui`) is kept for reference only. New work goes into `cmd/focusflow-wails`, `internal/wailsapp`, `internal/platform` and `frontend/`.

## License

By contributing, you agree that your contributions are licensed under the [MIT License](LICENSE).
