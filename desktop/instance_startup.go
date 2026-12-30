package main

import (
	"log/slog"

	"github.com/wailsapp/wails/v3/pkg/application"
	wailevents "github.com/wailsapp/wails/v3/pkg/events"

	"omnimail/internal/profilemgr"
)

const desktopInstanceID = "com.omnimail.desktop.client"

func newPrimaryDesktopApp(webviewDir string, svc *DesktopService, mgr *profilemgr.Manager) *application.App {
	return application.New(application.Options{
		// Wails 的 Debug 会记录绑定参数及返回值，其中可能包含令牌、邮件正文或验证码。
		LogLevel:         slog.LevelInfo,
		Name:             "OmniMail",
		Description:      "OmniMail 多源统一邮件桌面工作台",
		Icon:             appIconForPlatform(),
		FileAssociations: []string{".eml", ".ics"},
		Assets: application.AssetOptions{
			Handler: wrapAssetHandler(application.AssetFileServerFS(assets), mgr),
		},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: desktopInstanceID,
			OnSecondInstanceLaunch: func(data application.SecondInstanceData) {
				app := application.Get()
				if isQuitExistingRequest(data.Args) {
					svc.requestQuit()
					if app != nil {
						app.Quit()
					}
					return
				}
				if !shouldWakeOnSecondInstance(data.Args) {
					return
				}
				svc.wakeForActivation()
				svc.forwardLaunchIntent(app, extractLaunchIntent(data.Args))
			},
		},
		Windows: application.WindowsOptions{
			DisableQuitOnLastWindowClosed: true,
			WebviewUserDataPath:           webviewDir,
		},
		Mac: application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: false},
		Linux: application.LinuxOptions{
			DisableQuitOnLastWindowClosed: true,
			ApplicationID:                 desktopInstanceID,
			ProgramName:                   desktopInstanceID,
		},
	})
}

// 静默自启触发的重复实例只退出，不弹出现有主窗口。
func shouldWakeOnSecondInstance(args []string) bool {
	return !isSilentAutostart(args)
}

func (s *DesktopService) wakeForActivation() {
	s.mu.Lock()
	win := s.win
	if win == nil || win.NativeWindow() == nil {
		s.pendingWake = true
		s.mu.Unlock()
		return
	}
	s.mu.Unlock()
	wakeMainWindow(win)
}

func (s *DesktopService) attachPendingWake(win *application.WebviewWindow) {
	win.OnWindowEvent(wailevents.Common.WindowRuntimeReady, func(_ *application.WindowEvent) {
		s.mu.Lock()
		wake := s.pendingWake
		s.pendingWake = false
		s.mu.Unlock()
		if wake {
			wakeMainWindow(win)
		}
	})
}
