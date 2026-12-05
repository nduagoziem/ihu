// SPDX-License-Identifier: GPL-3.0-only
//
// This file is part of ihu and is licensed under the GNU General Public License,
// version 3. It is distributed WITHOUT ANY WARRANTY. See COPYING for the full
// license text.

package boot

import (
	"os"
	"os/exec"
	"syscall"
	"testing"

	"golang.org/x/sys/windows"
)

func TestHideTerminalApps(t *testing.T) {
	const probe = "IHU_TEST_CONSOLE_PROBE"
	if os.Getenv(probe) == "1" {
		getConsoleWindow := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetConsoleWindow")
		if window, _, _ := getConsoleWindow.Call(); window != 0 {
			t.Fatal("helper process has a console window")
		}
		return
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestHideTerminalApps$")
	cmd.Env = append(os.Environ(), probe+"=1")
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NEW_PROCESS_GROUP}
	HideTerminalApps(cmd)
	if cmd.SysProcAttr.CreationFlags&windows.CREATE_NEW_PROCESS_GROUP == 0 {
		t.Fatal("existing process creation flags were lost")
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("console probe failed: %v\n%s", err, out)
	}
}
