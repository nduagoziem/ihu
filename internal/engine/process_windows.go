// SPDX-License-Identifier: GPL-3.0-only
//
// This file is part of ihu and is licensed under the GNU General Public License,
// version 3. It is distributed WITHOUT ANY WARRANTY. See COPYING for the full
// license text.

package engine

import (
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"
)

// WSLCommand prepares a pipe-backed wsl.exe command without a console window.
func WSLCommand(args ...string) *exec.Cmd {
	cmd := exec.Command("wsl.exe", args...)
	HideConsole(cmd)
	return cmd
}

// HideConsole hides a Windows helper's console without discarding other creation flags.
func HideConsole(cmd *exec.Cmd) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.HideWindow = true
	// Pipe-backed helpers do not need a console. The interactive terminal uses ConPTY instead.
	cmd.SysProcAttr.CreationFlags |= windows.CREATE_NO_WINDOW
}
