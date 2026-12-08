# Distributions, users, and Super User

[ihu documentation](../../README.md) / Choosing an environment

The top bar answers two separate questions: **Distro** selects the Linux filesystem, and **User**
selects the account for file operations and new terminal sessions.

## Switch distributions

Open **Distro** and choose an installed distribution. The explorer reloads the **same path** with the
current user; it doesn't open a second desktop or move files. If that path doesn't exist in the new
distro, enter `/` in the path bar. The selected account must exist there, too.

To start ihu with this distro next time, choose it, reopen **Distro**, and tick **Set current as default**.
This saves an **ihu preference**. It does not change the default distro used by `wsl.exe` in Windows.
ihu still uses that Windows default for its background shell, initial home lookup, user list, and
[System Stats](system-stats.md).

## Choose an account

Open **User** and choose a name. ihu navigates to `/home/<user>` for a regular account or `/root` for
root. If the account uses a different home path, enter it in the path bar. The menu gets its names
from the background distro at startup, not from each distro as you switch. Choose a user that exists
in the target distro before opening a [terminal](terminal.md).

## Work as root only when needed

The shield button, **Super User**, runs file operations and new terminals as Linux `root`, even if the
**User** label still shows your regular account. It doesn't prompt for a `sudo` password or grant
Windows administrator rights. You can confirm the effective user with `whoami` in a new terminal.

Turn the shield off after the task. If **User** itself is `root`, select a regular account to return
to normal permissions. [Disk reclamation](reclaim-disk-space.md) requests Windows elevation separately.
