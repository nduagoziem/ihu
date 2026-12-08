// SPDX-License-Identifier: GPL-3.0-only
//
// This file is part of ihu and is licensed under the GNU General Public License,
// version 3. It is distributed WITHOUT ANY WARRANTY. See COPYING for the full
// license text.

package wsl

import (
	"encoding/base64"
	"fmt"
	"path"
	"sort"
	"strconv"
	"strings"

	"ihu/internal/engine"
)

// Entry represents a single file, directory or symlink inside WSL.
type Entry struct {
	Name      string `json:"name"`
	Path      string `json:"path"`
	IsDir     bool   `json:"isDir"`
	IsSymlink bool   `json:"isSymlink"`
	IsHidden  bool   `json:"isHidden"`
	Size      int64  `json:"size"`
	Modified  string `json:"modified"`
	Perm      string `json:"perm"`
}

// ListDir returns directories first, then files, alphabetically within each group.
func ListDir(dir string) ([]Entry, error) {
	return ListDirAs(dir, "", "", false)
}

func ListDirAs(dir, distro, user string, elevated bool) ([]Entry, error) {
	if dir == "" {
		dir = "/"
	}
	quoted := engine.ShellQuote(dir)
	cmd := "test -d " + quoted + " && find " + quoted + " -mindepth 1 -maxdepth 1 -printf '%f\\t%p\\t%y\\t%s\\t%TY-%Tm-%Td %TH:%TM\\t%M\\n'"
	out, err := RunCommandAs(cmd, distro, user, elevated)
	if err != nil {
		return nil, err
	}
	return parseEntries(out, dir), nil
}

// parseEntries reads the tab-separated name, path, type, size, time and mode from find.
func parseEntries(out, dir string) []Entry {
	lines := strings.Split(strings.TrimSpace(out), "\n")
	entries := make([]Entry, 0, len(lines))
	for _, line := range lines {
		fields := strings.Split(strings.TrimRight(line, "\r"), "\t")
		if len(fields) < 6 {
			continue
		}
		name := fields[0]
		if name == "" || name == "." || name == ".." {
			continue
		}
		size, _ := strconv.ParseInt(fields[3], 10, 64)
		full := fields[1]
		if full == "" {
			full = path.Join(dir, name)
		}
		entries = append(entries, Entry{
			Name:      name,
			Path:      full,
			IsDir:     fields[2] == "d",
			IsSymlink: fields[2] == "l",
			IsHidden:  strings.HasPrefix(name, "."),
			Size:      size,
			Modified:  fields[4],
			Perm:      fields[5],
		})
	}
	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].IsDir != entries[j].IsDir {
			return entries[i].IsDir
		}
		return strings.ToLower(entries[i].Name) < strings.ToLower(entries[j].Name)
	})
	return entries
}

func ReadFile(p string) (string, error) {
	return ReadFileAs(p, "", "", false)
}

func ReadFileAs(p, distro, user string, elevated bool) (string, error) {
	return RunCommandAs("cat -- "+engine.ShellQuote(p)+" 2>/dev/null", distro, user, elevated)
}

// ReadFileBase64 transfers binary content to the viewer without interpreting it as text.
func ReadFileBase64(p string) (string, error) {
	return ReadFileBase64As(p, "", "", false)
}

func ReadFileBase64As(p, distro, user string, elevated bool) (string, error) {
	return RunCommandAs("base64 -w 0 -- "+engine.ShellQuote(p)+" 2>/dev/null", distro, user, elevated)
}

func WriteFile(p, contents string) error {
	return WriteFileAs(p, contents, "", "", false)
}

func WriteFileAs(p, contents, distro, user string, elevated bool) error {
	encoded := base64.StdEncoding.EncodeToString([]byte(contents))
	_, err := RunCommandAs("printf %s "+engine.ShellQuote(encoded)+" | base64 -d > "+engine.ShellQuote(p), distro, user, elevated)
	return err
}

func DeleteFile(p string) error {
	return DeleteFileAs(p, "", "", false)
}

func DeleteFileAs(p, distro, user string, elevated bool) error {
	if err := validateDeletePath(p); err != nil {
		return err
	}
	_, err := RunCommandAs("rm -- "+engine.ShellQuote(p), distro, user, elevated)
	return err
}

func DeleteDir(dir string) error {
	return DeleteDirAs(dir, "", "", false)
}

func DeleteDirAs(dir, distro, user string, elevated bool) error {
	if err := validateDeletePath(dir); err != nil {
		return err
	}
	_, err := RunCommandAs("rm -r -- "+engine.ShellQuote(dir), distro, user, elevated)
	return err
}

func validateDeletePath(p string) error {
	p = strings.TrimSpace(p)
	if p == "" || p == "/" || p == "." || p == ".." {
		return fmt.Errorf("refusing to delete unsafe path %q", p)
	}
	return nil
}
