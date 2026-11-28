//go:build darwin

package main

import (
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

func setupPlatformRuntime(app *application.App, svc *DesktopService) {
	if app == nil {
		return
	}
	menu := application.NewMenuFromItems(
		application.NewAppMenu(),
		application.NewEditMenu(),
		application.NewWindowMenu(),
	)
	app.Menu.SetApplicationMenu(menu)

	app.Event.OnApplicationEvent(events.Mac.ApplicationShouldHandleReopen, func(_ *application.ApplicationEvent) {
		if svc != nil {
			wakeMainWindow(svc.mainWindow())
		}
	})
	app.Event.OnApplicationEvent(events.Mac.ApplicationWillTerminate, func(_ *application.ApplicationEvent) {
		if svc != nil {
			svc.requestQuit()
		}
	})
}
