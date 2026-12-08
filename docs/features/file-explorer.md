# File explorer and pinned folders

[ihu documentation](../../README.md) / Working with files

## Find a folder

Double-click a folder to enter it. To go straight to a known location, type an absolute Linux path
such as `/usr/share` in the path bar and press **Enter**. Enter paths with spaces as they are, without
shell quotes. Click a breadcrumb to jump to any parent folder.

| Control | What it does |
| --- | --- |
| **Back** / **Forward** | Retrace your navigation with the arrows or **Alt+Left** / **Alt+Right**. |
| **Home** | Go to the selected user's home directory. |
| **Refresh** | Reread the directory, for example after creating a file in the terminal. |
| **Show hidden** / **Hide hidden** | Show or hide names starting with a dot, such as `.bashrc`. |

Folders appear first, followed by files, alphabetically within each group. Click once to select an
item. Right-click a file for [**Preview**](file-previews.md) or [**Edit**](text-editor.md).

## Keep a folder in the dock

Right-click the folder and choose **Pin**. It stays in **Pinned** in the bottom dock across app
restarts. Click it to navigate; right-click it in the dock to unpin it. **Root** provides shortcuts
to `/` and home. **Open** holds up to six folders visited during this session; they are shortcuts, not tabs.

Pins store Linux paths, not copies of folders or links to a specific distro. After a
[distro switch](distros-and-users.md), a pin opens the same path in the newly selected distro.

## Delete a file or folder

Right-click the item, choose **Delete**, and check the name in the confirmation. Choose **Cancel** to
leave it alone. Confirming removes the item directly from the filesystem, not to the Windows Recycle Bin.
Deleting a folder removes **everything inside it**. Check the distro and user first, especially if
**Super User** is on.
