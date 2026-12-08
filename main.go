// SPDX-License-Identifier: GPL-3.0-only
//
// This file is part of ihu and is licensed under the GNU General Public License,
// version 3. It is distributed WITHOUT ANY WARRANTY. See COPYING for the full
// license text.

//go:build windows

package main

import (
	"embed"
	"fmt"

	"ihu/internal/config"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

func init() {
	if err := config.EnsureWSLConfig(); err != nil {
		fmt.Println(err)
	}
}

func main() {
	// Create application with options
	wailsApp := application.New(application.Options{
		Name: "ihu",
		Assets: application.AssetOptions{
			Handler: application.BundledAssetFileServer(assets),
		},
	})

	wailsApp.RegisterService(application.NewService(NewApp(wailsApp)))

	wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  "ihu",
		Width:  1024,
		Height: 768,
	})

	err := wailsApp.Run()
	if err != nil {
		println("Error:", err.Error())
	}
}
