# Build and run from source

[ihu documentation](../README.md) / Development

Use **Windows PowerShell** (bash also works) in the repository root (the folder containing `go.mod`). To run the
desktop app, first check the [Windows and WSL2 prerequisites](getting-started.md#check-that-wsl2-is-ready).
Install [Go 1.26](https://go.dev/dl/) and [Node.js 24](https://nodejs.org/dist/latest-v24.x/) with npm.
These are the versions used by the [release workflow](../.github/workflows/release.yml).

## First build

```powershell
npm.cmd --prefix frontend ci
npm.cmd --prefix frontend run build
go test ./...
go build -tags production -o build/bin/ihu.exe .
.\build\bin\ihu.exe
```

Run the steps in order. Vite writes `frontend/dist`, which [main.go](../main.go) embeds in the
executable. A clean checkout has no `frontend/dist`, so running Go tests, the app, or the binding
generator before the frontend build can fail with `no matching files found`. Use `npm.cmd` rather
than `npm` if PowerShell blocks the `npm.ps1` shim.

This checkout uses **Wails v3**. [wails.json](../wails.json) lists the frontend scripts, but the
repository doesn't include a Wails task file for building or running the app. Use the npm and Go
commands above, not the old v2 CLI recipes. The generated bindings are
checked in, so you don't need to install the Wails CLI just to build ihu.

## Edit the frontend with live reload

After the first build, start Vite in one PowerShell window:

```powershell
npm.cmd --prefix frontend run dev -- --host 127.0.0.1 --port 5173 --strictPort
```

In a second PowerShell window at the same repository root, start the **development** build:

```powershell
$env:FRONTEND_DEVSERVER_URL = 'http://127.0.0.1:5173'
go run .
```

Work in the **ihu desktop window**, not in a browser tab at the Vite URL. Vite serves changes to
Vue; Wails supplies the bridge to Go and WSL. Restart `go run .` after changing Go code. To stop,
close the desktop window and press **Ctrl+C** in the Vite terminal. Close the second PowerShell
window or run `Remove-Item Env:\FRONTEND_DEVSERVER_URL` there before running without Vite.

## Change a Go binding

The [Go module](../go.mod) uses the Wails v3.0.0 library. For generating bindings, install the
**v3.1.0 CLI** pinned by the release workflow:

```powershell
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
wails3 version
```

If PowerShell can't find `wails3`, add the Go binary directory to your `PATH` (`go env GOBIN`,
or the `bin` directory under `go env GOPATH` when `GOBIN` is empty).

After changing a bound method or model, or moving a model to a different Go package, run from the root:

```powershell
wails3 generate bindings -d frontend/bindings
git diff -- frontend/bindings
npm.cmd --prefix frontend run build
go test ./...
go build -tags production -o build/bin/ihu.exe .
```

Vue imports from [`frontend/bindings/`](../frontend/bindings/), not the legacy `frontend/wailsjs/` tree.
The service entry point is `frontend/bindings/ihu/app.js`. Model directories follow their Go package
paths, such as `frontend/bindings/ihu/internal/config/` for settings. Don't edit generated files by hand.
Launch the rebuilt executable to check the affected WSL flow.

## Test against WSL

The regular Go tests do not require a running Linux distro. To check the desktop service against
real WSL, use a non-root default Linux account and a *different*, unprivileged login account
in that same distro. The second account needs a working login shell and read access to the Windows
temporary directory via the mounted drive. Replace `testuser` with its name:

```powershell
$env:IHU_TEST_WSL_USER = 'testuser'
go test -count=1 -tags wsl_integration -run '^TestWSLService$' .
```

The test writes a disposable file with a space and an apostrophe in its name, reads it as the second
user, and checks that the background shell can close and restart. It doesn't shut down WSL or request elevation.

## How releases differ

The local build produces an executable, not an installer. The [tagged release workflow](../.github/workflows/release.yml)
sets the app version, builds Windows `amd64` and `arm64` executables, archives the portable ZIPs,
and builds MSIs using [WiX](../build/windows/app.wxs). You don't need WiX, GoReleaser, or a release tag
for local development.

**Next:** [Architecture](architecture.md) · [Contributing](../CONTRIBUTING.md)
