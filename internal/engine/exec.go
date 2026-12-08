// SPDX-License-Identifier: GPL-3.0-only
//
// This file is part of ihu and is licensed under the GNU General Public License,
// version 3. It is distributed WITHOUT ANY WARRANTY. See COPYING for the full
// license text.

package engine

import (
	"bytes"
	"strings"
)

// SelectionArgs returns the wsl.exe flags for a distro and effective Linux user.
// An empty selection uses the Windows default distro and its default user.
func SelectionArgs(distro, user string, elevated bool) []string {
	var args []string
	if distro != "" && distro != "default" {
		args = append(args, "-d", distro)
	}
	if elevated {
		user = "root"
	}
	if u := strings.TrimSpace(user); u != "" {
		args = append(args, "-u", u)
	}
	return args
}

// RunAs uses the persistent shell for its default context. Explicit selections
// run in a separate wsl.exe process without changing that shell.
func (s *Session) RunAs(command, distro, user string, elevated bool) (string, error) {
	args := SelectionArgs(distro, user, elevated)
	if len(args) == 0 {
		return s.RunCommand(command)
	}
	args = append(args, "--", "sh", "-lc", command)
	out, err := WSLCommand(args...).CombinedOutput()
	return strings.TrimSpace(CleanOutput(out)), err
}

// ShellQuote quotes a literal argument for a Linux shell command.
func ShellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'"
}

// CleanOutput removes byte-order marks and NUL padding from wsl.exe output.
func CleanOutput(out []byte) string {
	out = bytes.TrimPrefix(out, []byte{0xff, 0xfe})
	out = bytes.TrimPrefix(out, []byte{0xfe, 0xff})
	return strings.TrimPrefix(strings.ReplaceAll(string(out), "\x00", ""), "\ufeff")
}
