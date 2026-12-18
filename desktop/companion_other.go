//go:build !windows

package main

import "github.com/wailsapp/wails/v3/pkg/application"

func showAgentCompanion(w *application.WebviewWindow) { w.Show() }

func createCompanion(app *application.App, opts application.WebviewWindowOptions) *application.WebviewWindow {
	return app.Window.NewWithOptions(opts)
}
