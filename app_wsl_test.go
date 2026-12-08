// SPDX-License-Identifier: GPL-3.0-only
//
// This file is part of ihu and is licensed under the GNU General Public License,
// version 3. It is distributed WITHOUT ANY WARRANTY. See COPYING for the full
// license text.

//go:build windows && wsl_integration

package main

import (
	"encoding/base64"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"

	"ihu/internal/engine"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestWSLService(t *testing.T) {
	user := os.Getenv("IHU_TEST_WSL_USER")
	if user == "" {
		t.Skip("set IHU_TEST_WSL_USER to a non-default, unprivileged Linux user")
	}
	a := NewApp(nil)
	start := func() {
		t.Helper()
		if err := a.ServiceStartup(t.Context(), application.ServiceOptions{}); err != nil {
			t.Fatal(err)
		}
	}
	start()
	t.Cleanup(func() { _ = a.ServiceShutdown() })
	home, err := a.DefaultHomePath()
	if err != nil || home == nil || !path.IsAbs(home.Home) {
		t.Fatalf("default home lookup: %v", err)
	}
	if home.User == user || home.User == "root" || user == "root" {
		t.Fatal("use distinct, unprivileged default and test accounts")
	}
	// The command bridge returns combined output, including WSL startup notices.
	got, err := a.RunWSLCommandAs("id -un", "default", user, false)
	lines := strings.Split(got, "\n")
	if err != nil || lines[len(lines)-1] != user {
		t.Fatalf("WSL did not select the test login: %q, %v", got, err)
	}

	// Use a Windows-owned temporary directory so cleanup needs no Linux privileges.
	dir := t.TempDir()
	linuxDir, err := a.RunWSLCommand("wslpath -u " + engine.ShellQuote(dir))
	if err != nil || !path.IsAbs(linuxDir) {
		t.Fatalf("resolve Windows test directory in WSL: %v", err)
	}
	const name, contents = "reader's notes.txt", "hello from the service\n"
	p := path.Join(linuxDir, name)
	if err := a.WriteFileAs(p, contents, "default", home.User, false); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(filepath.Join(dir, name)); err != nil || string(b) != contents {
		t.Fatalf("unexpected contents on disk: %q, %v", b, err)
	}
	if entries, err := a.ListDirAs(linuxDir, "default", user, false); err != nil || len(entries) != 1 || entries[0].Path != p {
		t.Fatalf("could not list the test file as the selected user: %v", err)
	}
	if got, err := a.ReadFileAs(p, "default", user, false); err != nil || got != strings.TrimSpace(contents) {
		t.Fatalf("text read: %q, %v", got, err)
	}
	if got, err := a.ReadFileBase64As(p, "default", user, false); err != nil || got != base64.StdEncoding.EncodeToString([]byte(contents)) {
		t.Fatalf("binary read: %q, %v", got, err)
	}

	// The default context must keep shell state; closing it must not shut down WSL.
	if _, err := a.RunWSLCommand("export IHU_SESSION_CHECK=present"); err != nil {
		t.Fatal(err)
	}
	const readVar = `printf '%s' "${IHU_SESSION_CHECK:-absent}"`
	if got, err := a.RunWSLCommandAs(readVar, "default", "", false); err != nil || got != "present" {
		t.Fatalf("default session was not reused: %q, %v", got, err)
	}
	if err := a.ServiceShutdown(); err != nil {
		t.Fatal(err)
	}
	if _, err := a.RunWSLCommand(readVar); err == nil {
		t.Fatal("command succeeded on a closed shell")
	}
	start()
	if got, err := a.RunWSLCommand(readVar); err != nil || got != "absent" {
		t.Fatalf("expected a fresh shell after restart: %q, %v", got, err)
	}
}
