# ihu frontend

[ihu documentation](../README.md) / Development

The Vue 3 desktop starts in [src/App.vue](src/App.vue). Feature views are in
[src/components/](src/components/) and call the Go service through the generated
[Wails v3 bindings](bindings/ihu/app.js).

Follow the [development guide](../docs/development.md) to install dependencies, run Vite with the
desktop bridge, or rebuild the embedded assets. For how a Vue request reaches WSL, see
[Architecture](../docs/architecture.md).
