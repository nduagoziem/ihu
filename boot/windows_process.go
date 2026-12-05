// SPDX-License-Identifier: GPL-3.0-only
//
// This file is part of ihu and is licensed under the GNU General Public License,
// version 3. It is distributed WITHOUT ANY WARRANTY. See COPYING for the full
// license text.

package boot

import (
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"
)

// HideTerminalApps disables a terminal window from popping up when the app is launched or used.
//
// Terminal apps usually pop up a window when the app is launched, which is not desirable for GUI apps. If they are exited, the app stops functioning because it uses the shell session under the hood.
//
// Better to keep them hidden and let the app manage them in the background.
func HideTerminalApps(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.HideWindow = true
	// Pipe-backed helpers do not need a console. The interactive terminal uses ConPTY instead.
	cmd.SysProcAttr.CreationFlags |= windows.CREATE_NO_WINDOW
}
