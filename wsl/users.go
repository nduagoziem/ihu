// SPDX-License-Identifier: GPL-3.0-only
//
// This file is part of ihu and is licensed under the GNU General Public License,
// version 3. It is distributed WITHOUT ANY WARRANTY. See COPYING for the full
// license text.

package wsl

import (
	"fmt"
	"strings"

	"ihu/internal/engine"
)

type DefaultHome struct {
	User string `json:"user"`
	Home string `json:"home"`
}

// DefaultHomePath resolves the login user and home in the default WSL distro.
func DefaultHomePath() (*DefaultHome, error) {
	out, err := engine.Background.RunCommand("sh -lc 'printf \"%s\\t%s\\n\" \"$(whoami)\" \"$HOME\"'")
	if err != nil {
		return nil, err
	}
	fields := strings.SplitN(strings.TrimSpace(out), "\t", 2)
	if len(fields) != 2 || strings.TrimSpace(fields[0]) == "" || strings.TrimSpace(fields[1]) == "" {
		return nil, fmt.Errorf("could not resolve default WSL home directory")
	}
	return &DefaultHome{User: strings.TrimSpace(fields[0]), Home: strings.TrimSpace(fields[1])}, nil
}

// HomePath returns the home shortcut for a selected user.
func HomePath(user string) (string, error) {
	user = strings.TrimSpace(user)
	if user == "" {
		home, err := DefaultHomePath()
		if err != nil {
			return "", err
		}
		return home.Home, nil
	}
	if user == "root" {
		return "/root", nil
	}
	return "/home/" + user, nil
}

// ListUsers enumerates login users in the background distro, including root.
func ListUsers() ([]string, error) {
	out, err := engine.Background.RunCommand("getent passwd 2>/dev/null | awk -F: '$3 >= 1000 && $3 < 65534 {print $1} END {print \"root\"}'")
	if err != nil {
		return []string{"root"}, nil
	}
	lines := splitNonEmpty(out)
	if len(lines) == 0 {
		return []string{"root"}, nil
	}
	return lines, nil
}
