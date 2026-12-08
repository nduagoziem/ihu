# Repository guide

ihu is a Windows desktop app for WSL2, built with Go, Wails v3, and Vue 3/Vite. Run it on Windows 10/11 with WSL2 and a default Linux distro that has Bash.

## Code map

- `main.go` starts Wails and embeds `frontend/dist`. `app.go` exposes the `App` service to Vue and manages startup and shutdown.
- `internal/engine/` manages the background Bash session, scoped `wsl.exe` commands, path quoting, and hidden Windows helpers. It does not import feature packages.
- `wsl/` owns the WSL features: `files.go`, `distros.go`, `users.go`, and `stats.go`. `wsl/terminal/` owns a separate ConPTY session; `wsl/janitor/` handles disk reclamation.
- `internal/config/` stores Windows per-user settings. `internal/appupdate/` handles updates from GitHub Releases.
- Windows packaging lives in `.github/workflows/release.yml` and `build/windows/app.wxs`. Documentation screenshots belong in `docs/images/`.
- `frontend/src/App.vue` is the UI shell. Components live in `frontend/src/components/` and shared reactive helpers in `frontend/src/composables/`.

## Build and test

Use Go 1.26 (see `go.mod`) and Node.js 24 (as used by the release workflow). Run these commands from the repository root in Windows PowerShell (or any terminal):

```powershell
npm.cmd --prefix frontend ci
npm.cmd --prefix frontend run build
go test ./...
go build -tags production -o build/bin/ihu.exe .
```

Build the frontend before the root Go build or tests so `main.go` has assets to embed. Vite alone does not provide the Go bridge. To verify a WSL-backed UI change, launch the rebuilt `build/bin/ihu.exe` on Windows and exercise the affected flow.

Vue imports the generated Wails v3 bindings from `frontend/bindings/`, not the legacy `frontend/wailsjs/` tree. Before changing a bound Go method or model, build the frontend once if `frontend/dist` is missing. After the Go change, regenerate the bindings from the root using the `wails3` CLI version pinned in the release workflow:

```powershell
wails3 generate bindings -d frontend/bindings
```

Review the generated diff and rebuild the frontend. Do not hand-edit generated bindings or commit `frontend/dist`, `node_modules`, or `build/bin`.

## Conventions

- Put new WSL capabilities in `wsl/<feature>/` and expose them through `app.go`. Keep implementation logic in the feature package and UI logic under `frontend/src/`.
- Format Go changes with `gofmt` and match the `GPL-3.0-only` license headers in neighboring source files.
- Reuse the engine's path quoting and command helpers. Preserve distro, user, and elevation arguments through the UI and Go bridge. For filesystem changes, verify a non-default distro or user and paths with spaces; see the opt-in WSL check in `docs/development.md`.
- Use disposable files and a test WSL environment for destructive or elevated checks. Disk reclamation shuts down WSL and can prompt for Windows elevation. The tagged release workflow publishes artifacts; do not use it for local validation.
