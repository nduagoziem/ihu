// SPDX-License-Identifier: GPL-3.0-only
//
// This file is part of ihu and is licensed under the GNU General Public License,
// version 3. It is distributed WITHOUT ANY WARRANTY. See COPYING for the full
// license text.

package terminal

import (
	"slices"
	"testing"
)

func TestInteractiveShellArgs(t *testing.T) {
	want := []string{"wsl.exe", "-d", "Test Distro", "-u", "root", "--cd", "/tmp/with spaces", "--", "bash", "--noprofile", "--norc", "-i"}
	if got := buildArgs("Test Distro", "dev", "/tmp/with spaces", true); !slices.Equal(got, want) {
		t.Errorf("terminal argv = %q, want %q", got, want)
	}
}
