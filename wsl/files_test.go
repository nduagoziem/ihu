// SPDX-License-Identifier: GPL-3.0-only
//
// This file is part of ihu and is licensed under the GNU General Public License,
// version 3. It is distributed WITHOUT ANY WARRANTY. See COPYING for the full
// license text.

package wsl

import "testing"

func TestDirectoryEntries(t *testing.T) {
	out := "notes File\t/base/notes File\tf\t14\t2026-01-10 07:15\t-rw-r--r--\n" +
		".link\t/base/.link\tl\t4\t2026-01-10 07:15\tlrwxrwxrwx\n" +
		"Work tree\t/base/Work tree\td\t4096\t2026-01-10 07:15\tdrwxr-xr-x\n"
	entries := parseEntries(out, "/base")
	if len(entries) != 3 {
		t.Fatalf("got %d entries, want 3", len(entries))
	}
	if !entries[0].IsDir || entries[0].Name != "Work tree" ||
		!entries[1].IsHidden || !entries[1].IsSymlink ||
		entries[2].Path != "/base/notes File" || entries[2].Size != 14 {
		t.Errorf("unexpected sorted directory entries: %+v", entries)
	}
}

func TestDeletePathGuard(t *testing.T) {
	for _, path := range []string{"", " / ", ".", ".."} {
		if validateDeletePath(path) == nil {
			t.Errorf("accepted unsafe path %q", path)
		}
	}
}
