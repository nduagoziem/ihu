// SPDX-License-Identifier: GPL-3.0-only
//
// This file is part of ihu and is licensed under the GNU General Public License,
// version 3. It is distributed WITHOUT ANY WARRANTY. See COPYING for the full
// license text.

package engine

import (
	"slices"
	"testing"
)

func TestSelectionArgs(t *testing.T) {
	for _, tc := range []struct {
		distro, user string
		elevated     bool
		want         []string
	}{
		{"", "", false, nil},
		{"default", "", false, nil},
		{"Distro With Spaces", "", false, []string{"-d", "Distro With Spaces"}},
		{"default", " dev ", false, []string{"-u", "dev"}},
		{"Example", "dev", false, []string{"-d", "Example", "-u", "dev"}},
		{"Example", "dev", true, []string{"-d", "Example", "-u", "root"}},
		{"", "root", false, []string{"-u", "root"}},
	} {
		if got := SelectionArgs(tc.distro, tc.user, tc.elevated); !slices.Equal(got, tc.want) {
			t.Errorf("SelectionArgs(%q, %q, %t) = %q, want %q", tc.distro, tc.user, tc.elevated, got, tc.want)
		}
	}
}

func TestClosedSession(t *testing.T) {
	var s Session
	if s.Close() {
		t.Error("an unopened shell must not be marked for restart")
	}
	if _, err := s.RunAs("pwd", "default", "", false); err == nil {
		t.Error("a default-context command must use the background session")
	}
}
