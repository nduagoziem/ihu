// SPDX-License-Identifier: GPL-3.0-only
//
// This file is part of ihu and is licensed under the GNU General Public License,
// version 3. It is distributed WITHOUT ANY WARRANTY. See COPYING for the full
// license text.

package config

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestExistingV1Preferences(t *testing.T) {
	root := t.TempDir()
	t.Setenv("APPDATA", root)
	dir := filepath.Join(root, "ihu")
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	const saved = `{"defaultLinuxDistro":"Test Distro","pinnedFolders":["/home/dev/My Notes"],"backgroundImage":"../assets/images/app-bg-img-2.jpg","backgroundMode":"cover"}`
	path := filepath.Join(dir, "config.json")
	if err := os.WriteFile(path, []byte(saved), 0600); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadWSLConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DefaultLinuxDistro != "Test Distro" || !slices.Equal(cfg.PinnedFolders, []string{"/home/dev/My Notes"}) ||
		cfg.BackgroundImage != "../assets/images/app-bg-img-2.jpg" || cfg.BackgroundMode != "cover" {
		t.Fatalf("existing preferences changed: %+v", cfg)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != saved {
		t.Fatal("loading existing preferences must not rewrite them")
	}
}
