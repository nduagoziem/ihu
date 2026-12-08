# App updates

[ihu documentation](../../README.md) / Maintaining ihu

Click **Check for Updates** (the download icon in the top bar). This checks ihu's
[latest GitHub release](https://github.com/nduagoziem/ihu/releases/latest), not the packages installed inside Linux.
The check needs an internet connection.

- **Already up to date:** a notification shows your current version. Nothing is installed.
- **Update available:** the dialog shows the installed version, the offered version, and the download
  filename. Choose **Later** to keep using the current version.
- **Ready to install:** save open edits and finish terminal work first. **Install** downloads the update,
  replaces the Windows executable, and restarts ihu. A notification confirms the update after restart.

If the download fails, check your connection to GitHub. If the executable can't be replaced (for
example, an MSI installation under **Program Files**), close ihu and use the matching MSI from the
release page. For a portable installation, extract the matching ZIP. The
[installation guide](../getting-started.md) explains which asset to choose.
