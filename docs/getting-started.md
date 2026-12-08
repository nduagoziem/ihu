# Install and open ihu

[ihu documentation](../README.md) / Getting started

## Check that WSL2 is ready

ihu is a Windows app. You need Windows 10 or 11, the [WebView2 Runtime](https://developer.microsoft.com/en-us/microsoft-edge/webview2/)
for the window, and a WSL2 distribution with Bash. You don't need Go, Node.js, or the Wails CLI to use a release.
If you haven't set up Linux yet, follow [Microsoft's WSL installation guide](https://learn.microsoft.com/en-us/windows/wsl/install)
and launch the distribution once to finish setting up its Linux user.

In **Windows PowerShell**, run:

```powershell
wsl.exe --list --verbose
wsl.exe -- bash --version
```

The `*` marks the Windows default distribution. Look for `2` in its `VERSION` column and a Bash version
from the second command. A `Stopped` state is fine: ihu starts its background shell when you open it.

## Choose a download

Open the **Assets** on the [latest release](https://github.com/nduagoziem/ihu/releases/latest).
Choose by your **Windows** processor type (see **Settings > System > About > System type**), not the distro name.

| Windows system | Installer | Portable ZIP |
| --- | --- | --- |
| x64 (Intel or AMD) | `windows_x64.msi` | `windows_amd64.zip` |
| ARM64 | `windows_arm64.msi` | `windows_arm64.zip` |

These are filename endings. Run the MSI and open **ihu** from Start, or extract the ZIP to a folder you
can write to and run `ihu.exe` there. The **Source code** archives are for developers, not installers.

## Try it without changing a file

1. Open ihu and wait for the path bar to show the default WSL user's home directory. The window can
   appear before WSL finishes starting.
2. Enter `/etc` in the path bar and press **Enter**. Right-click `os-release` and choose **Preview** to read the distro's name and version.
3. Close the preview. Press **Ctrl+T**, type `pwd`, and press **Enter**. The terminal starts in `/etc`.
4. Close the terminal and click **Home** to return to your files.

If a folder won't open, try `/` and check the [distro and user selections](features/distros-and-users.md).
On a minimal distro, folder listings need a `find` that supports `-printf` (GNU findutils), and binary
previews need a `base64` that supports `-w 0` (GNU coreutils).
If Windows can't start the app window, check that the WebView2 Runtime is installed.

**Next:** [Navigate the file explorer](features/file-explorer.md) or [build ihu from source](development.md).
