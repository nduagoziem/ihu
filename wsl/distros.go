// SPDX-License-Identifier: GPL-3.0-only
//
// This file is part of ihu and is licensed under the GNU General Public License,
// version 3. It is distributed WITHOUT ANY WARRANTY. See COPYING for the full
// license text.

package wsl

import (
	"strings"

	"ihu/internal/engine"
)

// ListDistros enumerates installed WSL distributions on Windows.
func ListDistros() ([]string, error) {
	out, err := engine.WSLCommand("-l", "-q").Output()
	if err != nil {
		return []string{"default"}, err
	}
	lines := splitNonEmpty(engine.CleanOutput(out))
	if len(lines) == 0 {
		return []string{"default"}, nil
	}
	return lines, nil
}

func splitNonEmpty(s string) []string {
	parts := strings.Split(s, "\n")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
