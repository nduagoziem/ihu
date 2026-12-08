// SPDX-License-Identifier: GPL-3.0-only
//
// This file is part of ihu and is licensed under the GNU General Public License,
// version 3. It is distributed WITHOUT ANY WARRANTY. See COPYING for the full
// license text.

// Package wsl implements the Linux features exposed by ihu's desktop service.
package wsl

import "ihu/internal/engine"

// RunCommandAs runs a command in the selected distro as the effective Linux user.
func RunCommandAs(cmd, distro, user string, elevated bool) (string, error) {
	return engine.Background.RunAs(cmd, distro, user, elevated)
}
