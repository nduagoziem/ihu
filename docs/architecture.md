# Architecture

[ihu documentation](../README.md) / Development

ihu is a native Windows window around a Vue interface. [main.go](../main.go) embeds the Vite build,
registers the Go `App` service with Wails v3, and creates the window. [app.go](../app.go) is the
boundary between the UI and the backend: it exposes methods, starts the background WSL shell, and
stops the background and terminal sessions when the app exits.

The main distinction in the Go code is **what the user can do** versus **how a command runs**.
File browsing and system readings belong in [`wsl/`](../wsl/). Starting a shell, choosing the
effective user, and launching a helper without a console window belong in
[`internal/engine/`](../internal/engine/). Features can import the engine, not the other way around.

## Follow a folder click

1. [Desktop.vue](../frontend/src/components/Desktop.vue) requests `ListDirAs` with the path, distro,
   user, and elevation flag from the current view.
2. The [generated JavaScript binding](../frontend/bindings/ihu/app.js) calls `App.ListDirAs`.
   The service delegates to [wsl/files.go](../wsl/files.go), which builds the directory listing using a quoted Linux path.
3. The [engine](../internal/engine/exec.go) runs it in the shared background shell if there is no
   distro or user override. Otherwise it starts a separate `wsl.exe` with the requested distro and
   effective Linux user. The file feature parses and sorts the entries, and Vue renders the result.

## Two shells, different lifetimes

| | Background shell | Interactive terminal |
| --- | --- | --- |
| Owner | [`engine.Background`](../internal/engine/session.go) | [wsl/terminal/](../wsl/terminal/terminal.go) |
| Lifetime | Starts with the `App` service in the Windows default distro. | Starts when the drawer opens and stops when it closes. |
| Interface | Serializes commands through pipes; supplies the default home, user list, and [system readings](../wsl/stats.go). | Shares the engine's distro/user flags, but attaches its own `wsl.exe` to a [Windows ConPTY](../wsl/terminal/conpty_windows.go). The [xterm.js drawer](../frontend/src/components/TerminalDrawer.vue) sends input and resize requests. |

Most bindings return a result directly. Two features also stream events through the Wails runtime:
the terminal emits `terminal:data` and `terminal:exit`; the [disk cleaner](../wsl/janitor/janitor.go)
emits `janitor:progress` through the `App` service during compaction.

## Where changes belong

| Area | Responsibility |
| --- | --- |
| [wsl/](../wsl/) | Existing features have focused files: [files](../wsl/files.go), [distros](../wsl/distros.go), [users](../wsl/users.go), and [stats](../wsl/stats.go). Put new capabilities in `wsl/<feature>/` and expose them through `app.go`. |
| [Vue frontend](../frontend/README.md) | [App.vue](../frontend/src/App.vue) owns navigation and open panels. `components/` holds feature views, `composables/` shared behavior, and `data/` the command reference. |
| [internal/config/](../internal/config/config.go) | Windows per-user preferences: default distro, pinned Linux paths, and background. Existing v1 settings stay in `%APPDATA%\ihu\config.json` and need no migration. |
| [internal/appupdate/](../internal/appupdate/update.go) | Looks up GitHub Releases and replaces the Windows executable when the user installs an update. |
| [build/windows/](../build/windows/) | The [WiX installer source](../build/windows/app.wxs), icon, and Windows resources used for packaging. The [release workflow](../.github/workflows/release.yml) builds the artifacts. Documentation screenshots live separately in [docs/images/](images/). |

See [Build and run from source](development.md) for the frontend build order and the Wails binding-generation workflow.
