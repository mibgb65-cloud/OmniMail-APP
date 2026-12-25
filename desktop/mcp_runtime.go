package main

import (
	"context"
	"time"

	"omnimail/internal/config"
	"omnimail/internal/mcpserver"
	"omnimail/internal/profilemgr"
	"omnimail/internal/syncer"
)

func bindMcpDesktopRuntime(mcpMgr *mcpserver.Manager, desktopSvc *DesktopService, profMgr *profilemgr.Manager, syncMgr *syncer.Manager) {
	if mcpMgr == nil {
		return
	}
	mcpMgr.SetWindowWakeCallback(func() {
		if desktopSvc != nil {
			wakeMainWindow(desktopSvc.mainWindow())
		}
	})
	if syncMgr != nil {
		mcpMgr.SetSyncTrigger(func(accountID string) {
			syncMgr.RefreshUnreadCount()
			_ = syncMgr.TriggerSync(accountID)
		})
	}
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
