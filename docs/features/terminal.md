# Terminal

[ihu documentation](../../README.md) / Working in a shell

Click **Terminal** in the top bar or press **Ctrl+T**. The drawer starts an interactive Bash shell in
the folder you're browsing, using the [selected distro and effective user](distros-and-users.md).
Try `pwd` to check the folder and `whoami` to check the account.

## Run and interrupt a command

Run `sleep 30`, then press **Ctrl+C**. The prompt returns without waiting for the timer. The terminal
uses a Windows pseudoconsole (ConPTY), so keystrokes go to the running command and progress output
updates in place. Use [Command Help](command-help.md) to look up commands.

## Clear, exit, or close

| Action | Result |
| --- | --- |
| Click **Clear** | Clears scrollback without starting a new shell. |
| Type `exit` | Ends the shell. Click **Restart session** to get a fresh prompt in the drawer. |
| Click **Close** or press **Ctrl+T** | Stops the terminal session. Reopening the drawer starts a new one; it doesn't reconnect to a running command. |

There's one terminal session at a time. Changing directory with `cd` doesn't move the file explorer.
The shell starts without profile or `.bashrc` files, so your usual aliases or prompt may be missing.
For full-screen terminal programs such as `vim` or `htop`, use your usual WSL terminal instead.
