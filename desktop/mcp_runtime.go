package main

import (
	"context"
	"time"

	"omnimail/internal/config"
	"omnimail/internal/mcpserver"
	"omnimail/internal/profilemgr"
)

func bindMcpDesktopRuntime(mcpMgr *mcpserver.Manager, desktopSvc *DesktopService, profMgr *profilemgr.Manager) {
	if mcpMgr == nil {
		return
	}
	mcpMgr.SetWindowWakeCallback(func() {
		if desktopSvc != nil {
			wakeMainWindow(desktopSvc.mainWindow())
		}
	})
	mcpMgr.SetNotificationCallback(func(title, subtitle string) {
		sess, _, locked := profMgr.InspectActiveState()
		if locked || sess == nil {
			return
		}
		settings := config.LoadProfileSettings(sess.ProfileDir)
		if !settings.ShowDesktopNotifications {
			return
		}
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = showPrivacySystemToast(ctx, title, subtitle)
		}()
	})
}
