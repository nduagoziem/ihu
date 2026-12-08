// SPDX-License-Identifier: GPL-3.0-only
//
// This file is part of ihu and is licensed under the GNU General Public License,
// version 3. It is distributed WITHOUT ANY WARRANTY. See COPYING for the full
// license text.

package main

import (
	"context"
	"fmt"

	"ihu/boot"
	"ihu/internal/appupdate"
	"ihu/internal/config"
	"ihu/wsl"
	"ihu/wsl/janitor"
	"ihu/wsl/terminal"

	"github.com/wailsapp/wails/v3/pkg/application"
)

var currentVersion = "v1.1.0"

// App struct
type App struct {
	app      *application.App
	boot     *boot.BootWSL
	terminal *terminal.Terminal
}

// NewApp creates a new App application struct
func NewApp(app *application.App) *App {
	return &App{
		app:   app,
		boot:  boot.Session,
	}
}

// ServiceStartup is called when the service starts up.
func (a *App) ServiceStartup(ctx context.Context, options application.ServiceOptions) error {
	a.terminal = terminal.New(a.app)
	if a.boot == nil {
		a.boot = &boot.BootWSL{}
	}
	if _, err := a.boot.Boot(); err != nil {
		fmt.Println("boot:", err)
	}
	return nil
}

// ServiceShutdown is called when the service shuts down.
func (a *App) ServiceShutdown() error {
	if a.terminal != nil {
		_ = a.terminal.Stop()
	}
	if a.boot != nil {
		a.boot.Close()
		return nil
	}
	if boot.Session != nil {
		boot.Session.Close()
	}
	return nil
}

// --- App update -----------------------------------------------------------

func (a *App) AppVersion() string {
	return currentVersion
}

func (a *App) CheckForUpdate() (*appupdate.Info, error) {
	return appupdate.Check(currentVersion)
}

func (a *App) InstallUpdate() (*appupdate.Result, error) {
	return appupdate.Install(currentVersion)
}

func (a *App) RestartApp() error {
	if err := appupdate.Restart(); err != nil {
		return err
	}
	if a.app != nil {
		a.app.Quit()
	}
	return nil
}

// --- Config ---------------------------------------------------------------

// GetConfig returns the persisted app configuration.
func (a *App) GetConfig() (*config.WSLConfig, error) {
	return config.LoadWSLConfig()
}

// SetDefaultLinuxDistro persists the chosen default distro.
func (a *App) SetDefaultLinuxDistro(distro string) (*config.WSLConfig, error) {
	if err := config.SetDefaultLinuxDistro(distro); err != nil {
		return nil, err
	}
	return config.LoadWSLConfig()
}

// TogglePinnedFolder adds or removes a folder from the pinned list.
func (a *App) TogglePinnedFolder(path string) (*config.WSLConfig, error) {
	return config.TogglePinnedFolder(path)
}

// SetBackground persists the chosen background image and mode.
func (a *App) SetBackground(image, mode string) (*config.WSLConfig, error) {
	return config.SetBackground(image, mode)
}

// --- Filesystem -----------------------------------------------------------

func (a *App) GetStats() *wsl.SystemStats {
	return wsl.GetStats()
}

// ListDir returns the entries within a WSL directory.
func (a *App) ListDir(dir string) ([]wsl.Entry, error) {
	return wsl.ListDir(dir)
}

func (a *App) ListDirAs(dir, distro, user string, elevated bool) ([]wsl.Entry, error) {
	return wsl.ListDirAs(dir, distro, user, elevated)
}

// HomePath resolves the home directory for a user.
func (a *App) HomePath(user string) (string, error) {
	return wsl.HomePath(user)
}

// DefaultHomePath resolves the active WSL default user's home directory.
func (a *App) DefaultHomePath() (*wsl.DefaultHome, error) {
	return wsl.DefaultHomePath()
}

// ListDistros enumerates installed WSL distributions.
func (a *App) ListDistros() ([]string, error) {
	return wsl.ListDistros()
}

// ListUsers enumerates login users on the system.
func (a *App) ListUsers() ([]string, error) {
	return wsl.ListUsers()
}

// ReadFile returns the contents of a file for the editor/viewer.
func (a *App) ReadFile(path string) (string, error) {
	return wsl.ReadFile(path)
}

func (a *App) ReadFileAs(path, distro, user string, elevated bool) (string, error) {
	return wsl.ReadFileAs(path, distro, user, elevated)
}

// WriteFile persists text editor changes to a WSL file.
func (a *App) WriteFile(path, contents string) error {
	return wsl.WriteFile(path, contents)
}

func (a *App) WriteFileAs(path, contents, distro, user string, elevated bool) error {
	return wsl.WriteFileAs(path, contents, distro, user, elevated)
}

// DeleteFile removes a single file from WSL.
func (a *App) DeleteFile(path string) error {
	return wsl.DeleteFile(path)
}

func (a *App) DeleteFileAs(path, distro, user string, elevated bool) error {
	return wsl.DeleteFileAs(path, distro, user, elevated)
}

// DeleteDir removes a directory tree from WSL.
func (a *App) DeleteDir(path string) error {
	return wsl.DeleteDir(path)
}

func (a *App) DeleteDirAs(path, distro, user string, elevated bool) error {
	return wsl.DeleteDirAs(path, distro, user, elevated)
}

// RunWSLCommand sends a command to the long-lived WSL shell and returns stdout/stderr.
func (a *App) RunWSLCommand(command string) (string, error) {
	session := a.boot
	if session == nil {
		session = boot.Session
	}
	if session == nil {
		return "", fmt.Errorf("wsl session is not initialized")
	}
	out, err := session.RunCommand(command)
	if err != nil && out != "" {
		return out, nil
	}
	return out, err
}

func (a *App) RunWSLCommandAs(command, distro, user string, elevated bool) (string, error) {
	out, err := wsl.RunCommandAs(command, distro, user, elevated)
	if err != nil && out != "" {
		return out, nil
	}
	return out, err
}

// ReadFileBase64 returns a file's bytes as base64 for binary-safe transfer
// to the viewer (images, PDFs, docx).
func (a *App) ReadFileBase64(path string) (string, error) {
	return wsl.ReadFileBase64(path)
}

func (a *App) ReadFileBase64As(path, distro, user string, elevated bool) (string, error) {
	return wsl.ReadFileBase64As(path, distro, user, elevated)
}

// --- Janitor --------------------------------------------------------------

// ReclaimSpace trims and compacts the WSL virtual disk for the given distro
// (empty or "default" targets the default distribution) and returns how much
// space was returned to Windows. Compaction requires elevation, so a UAC
// prompt appears mid-run. Progress messages stream to the frontend via the
// "janitor:progress" event.
func (a *App) ReclaimSpace(distro string) (*janitor.Result, error) {
	return janitor.Clean(distro, func(msg string) {
		if a.app != nil {
			a.app.Event.Emit("janitor:progress", msg)
		}
	})
}

// --- Terminal (ConPTY) -----------------------------------------------------

// TerminalStart launches a live ConPTY-backed WSL shell session. Output streams
// to the frontend via the "terminal:data" event; "terminal:exit" fires on end.
func (a *App) TerminalStart(distro, user, cwd string, elevated bool, cols, rows int) error {
	if a.terminal == nil {
		return fmt.Errorf("terminal is not initialized")
	}
	return a.terminal.Start(distro, user, cwd, elevated, cols, rows)
}

// TerminalWrite forwards raw input bytes (keystrokes, incl. Ctrl-C) to the shell.
func (a *App) TerminalWrite(data string) error {
	if a.terminal == nil {
		return fmt.Errorf("terminal is not initialized")
	}
	return a.terminal.Write(data)
}

// TerminalResize matches the pseudoconsole viewport to the frontend size.
func (a *App) TerminalResize(cols, rows int) error {
	if a.terminal == nil {
		return nil
	}
	return a.terminal.Resize(cols, rows)
}

// TerminalStop terminates the current terminal session, if any.
func (a *App) TerminalStop() error {
	if a.terminal == nil {
		return nil
	}
	return a.terminal.Stop()
}
