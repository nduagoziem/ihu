# ihu

[![License: GPL v3](https://img.shields.io/badge/License-GPLv3-blue.svg)](COPYING)

**A visual desktop for WSL2.** Browse Linux files, edit a script, check disk usage, or open a Bash
terminal in the folder you're viewing. ihu runs on Windows 10 or 11 and uses your installed WSL2
distribution. It doesn't install a separate Linux environment.

**[Install and open ihu](docs/getting-started.md)** · [Download the latest release](https://github.com/nduagoziem/ihu/releases/latest) · [Build from source](docs/development.md)

![The ihu file explorer showing a Linux home directory, path bar, and folder dock](docs/images/file-explorer.png)

## Documentation

| What do you want to do? | Guides |
| --- | --- |
| Find and work with files | [File explorer and pinned folders](docs/features/file-explorer.md) · [File previews](docs/features/file-previews.md) · [Text editor](docs/features/text-editor.md) |
| Choose where commands run | [Distributions, users, and Super User](docs/features/distros-and-users.md) |
| Work in a shell | [Terminal](docs/features/terminal.md) · [Command Help](docs/features/command-help.md) |
| Check resources or free space on Windows | [System Stats](docs/features/system-stats.md) · [Reclaim Disk Space](docs/features/reclaim-disk-space.md) |
| Customize or update ihu | [Backgrounds](docs/features/backgrounds.md) · [App updates](docs/features/updates.md) |

Reading this in a release ZIP? [Browse the documentation on GitHub](https://github.com/nduagoziem/ihu#documentation).

## Project and contributions

ihu uses Go, [Wails v3](https://v3.wails.io/), and Vue 3. Start with the [development guide](docs/development.md)
to run it locally. The [architecture guide](docs/architecture.md) follows a file request from Vue through
the [WSL feature code](wsl/) to the [execution engine](internal/engine/).
The [roadmap](docs/roadmap.md) lists planned features. See [Contributing](CONTRIBUTING.md) to pick one up or improve a guide.

Licensed under the [GNU General Public License, version 3 only](COPYING) (`GPL-3.0-only`).
