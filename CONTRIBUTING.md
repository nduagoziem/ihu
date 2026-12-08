# Contributing to ihu

[ihu documentation](README.md) / Contributing

Fixes, feature work, and documentation improvements are welcome. The [roadmap](docs/roadmap.md)
lists planned features in priority order. Start with the [development guide](docs/development.md)
for a working Windows build and the [architecture guide](docs/architecture.md) to find the relevant package.

## Add or change a feature

- Put a new WSL capability in `wsl/<feature>/`. Keep the Go logic there and expose it through `app.go`.
  Put the corresponding Vue view in `frontend/src/components/`.
- Use the [engine's execution and quoting helpers](internal/engine/exec.go). Pass the selected
  distro, user, and elevation flag through the UI and service. Put shared process or session changes
  in `internal/engine/`, not in a feature or in the interactive terminal.
- Format Go changes with `gofmt` and follow the neighboring `GPL-3.0-only` source headers.
  If the Go interface changes, [regenerate the bindings](docs/development.md#change-a-go-binding)
  and include the generated diff. Don't commit `node_modules`, `frontend/dist`, or `build/bin`.
- Update the affected guide in `docs/`. Give a new user-facing feature its own page under
  `docs/features/`, link it from the [README](README.md#documentation), and link back so readers
  can navigate directly on GitHub.

## Before opening a pull request

Run the [frontend build, Go tests, and production build](docs/development.md#first-build).
For a WSL-backed change, launch the rebuilt app on Windows and try the affected flow. For filesystem
work, run the [WSL service check](docs/development.md#test-against-wsl) with a non-default Linux user. Use disposable data for delete
or elevated operations. Never test [disk reclamation](docs/features/reclaim-disk-space.md) against
a machine with active WSL work.

In the pull request, describe the user-visible change, how you verified it, and any checks you
couldn't run. For docs-only changes, follow the instructions from the README and check relative links
and screenshots. A release tag is not a test step.
