package main

import (
	"log"
	"os"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"omnimail/internal/ai"
	"omnimail/internal/contacts"
	"omnimail/internal/events"
	"omnimail/internal/mcpbridge"
	"omnimail/internal/mcpserver"
	"omnimail/internal/musemail"
	"omnimail/internal/oauth"
	"omnimail/internal/outbox"
	"omnimail/internal/profilemgr"
	"omnimail/internal/syncer"
	"omnimail/internal/workbuddymail"
	"omnimail/services"
)

func main() {
	args := os.Args[1:]
	if len(args) > 0 && args[0] == mcpbridge.Flag {
		if len(args) != 2 || mcpbridge.Run(args[1]) != nil {
			os.Exit(1)
		}
		return
	}
	args = waitForRestartParent(args)
	if transferForegroundPermission(args) {
		return
	}
	silent := isSilentAutostart(args)
	initialIntent := extractLaunchIntent(args)

	store := newDefaultStateStore()
	webviewDir := store.webviewUserDataDir()

	bus := events.NewBus()
	tokenMgr := oauth.NewTokenManager()
	profMgr := profilemgr.NewManager(store, bus)
	desktopSvc := NewDesktopService(store, initialIntent)
	desktopSvc.companion.profiles = profMgr
	app := newPrimaryDesktopApp(webviewDir, desktopSvc, profMgr)
	// Wails 在 New 中转发第二实例并退出。此前不能创建数据目录、打开空间或启动后台服务。
	allowCrossIntegritySingleInstanceMessages()
	oauth.LoadLocalOAuthEnv()
	_ = ensureDataLayout(store.getDataDir())
	_ = os.MkdirAll(webviewDir, 0o700)
	registerDesktopActivation()
	stopToastActivator := startDesktopToastActivator(func(invokedArgs string) {
		desktopSvc.wakeForActivation()
		if intent := parseToastActivationArg(invokedArgs); intent.OpenMail != nil || intent.WakeOnly {
			desktopSvc.forwardLaunchIntent(app, intent)
		}
	})
	syncMgr := syncer.NewManager(tokenMgr, bus)
	syncMgr.SetDiskFreeProbe(func(dir string) uint64 {
		free, _ := queryVolumeSpace(dir)
		return free
	})
	outboxSched := outbox.NewScheduler(tokenMgr, bus)
	outboxSched.SetSentHook(contacts.ExtractFromSent)

	pipeline := services.NewMailPipelineCoordinator(profMgr, outboxSched)
	pipeline.SetCalendarBus(bus)
	syncMgr.SetPipelineHooks(pipeline)
	calResponder := services.NewCalendarResponder(outboxSched)
	aiGateway := ai.NewGateway(bus)
	musemail.SetEmbeddedAppIconICO(embeddedWindowsICO)
	museMgr := musemail.NewManager()
	wbMgr := workbuddymail.NewManager()
	mcpMgr := mcpserver.NewManager(profMgr, outboxSched, bus)
	mcpMgr.SetMailTokenManager(tokenMgr)
	mcpMgr.SetLinkedMailboxes(museMgr, wbMgr)

	profMgr.RegisterHook(syncMgr)
	profMgr.RegisterHook(aiGateway)
	profMgr.RegisterHook(outboxSched)
	profMgr.RegisterHook(&calendarReminderHook{bus: bus})
	profMgr.RegisterHook(museMgr)
	profMgr.RegisterHook(wbMgr)
	profMgr.RegisterHook(mcpMgr)

	store.SetMigrationHooks(profMgr.PauseForMigration, profMgr.ResumeAfterMigration)
	var closeOnce sync.Once
	closeAllRuntime := func() {
		closeOnce.Do(func() {
			stopToastActivator()
			mcpMgr.Close()
			museMgr.Close()
			wbMgr.Close()
			profMgr.Close()
		})
	}
	defer closeAllRuntime()

	desktopSvc.attachUpdaterHooks(bus, closeAllRuntime)
	bindMcpDesktopRuntime(mcpMgr, desktopSvc, profMgr, syncMgr)
	profileSvc := services.NewProfileService(profMgr)
	accountSvc := services.NewAccountService(profMgr, bus, tokenMgr)
	mailSvc := services.NewMailService(profMgr, bus, tokenMgr)
	services.RegisterMailImportLifecycleHook(profMgr, mailSvc)
	otpSvc := services.NewOtpService(mailSvc, app.Clipboard.SetText)
	services.AttachOtpRuntime(pipeline, bus, app.Clipboard.SetText)
	composeSvc := services.NewComposeService(profMgr, outboxSched, bus)
	contactSvc := services.NewContactService(profMgr)
	services.AttachDirectorySync(contactSvc, accountSvc)
	ruleSvc := services.NewRuleService(profMgr, bus, syncMgr)
	aiSvc := services.NewAiService(profMgr, aiGateway)
	diagSvc := services.NewDiagnosticService(profMgr, tokenMgr)
	museMailSvc := services.NewMuseMailService(profMgr, museMgr)
	wbMailSvc := services.NewWorkBuddyMailService(profMgr, wbMgr)
	mcpSvc := services.NewMcpService(profMgr, mcpMgr, bus)
	agentSvc := services.NewAgentService(profMgr, mcpMgr, bus)
	services.AttachAgentMemory(aiSvc, agentSvc)
	services.AttachAutomationRuntime(pipeline, agentSvc)
	services.AttachAutomationActions(agentSvc, syncMgr, notifyAutomation)
	services.RegisterAgentLifecycleHook(profMgr, agentSvc)

	for _, service := range []application.Service{
		application.NewService(desktopSvc),
		application.NewService(profileSvc),
		application.NewService(accountSvc),
		application.NewService(mailSvc),
		application.NewService(otpSvc),
		application.NewService(composeSvc),
		application.NewService(contactSvc),
		application.NewService(ruleSvc),
		application.NewService(aiSvc),
		application.NewService(diagSvc),
		application.NewService(museMailSvc),
		application.NewService(wbMailSvc),
		application.NewService(mcpSvc),
		application.NewService(agentSvc),
	} {
		app.RegisterService(service)
	}

	prefs := store.readPreferences()
	geom := store.readWindowGeometry()
	quitOnly := isQuitExistingRequest(args)
	hideBoot := quitOnly || shouldHideMainWindowOnBoot(args, prefs)

	if quitOnly {
		go func() {
			time.Sleep(80 * time.Millisecond)
			desktopSvc.requestQuit()
			app.Quit()
		}()
	}

	mainWin := app.Window.NewWithOptions(mainWindowOptions(geom, prefs.ResolvedTheme, silent, hideBoot))
	desktopSvc.bindRuntime(app, mainWin)
	bus.BindWindow(mainWin)
	services.AttachProfileRuntime(profileSvc, app, mainWin)
	services.AttachAccountRuntime(accountSvc, app, syncMgr)
	services.AttachAccountOutbox(accountSvc, outboxSched)
	services.AttachMailRuntime(mailSvc, app, mainWin, syncMgr, calResponder)
	services.AttachContactRuntime(contactSvc, app, mainWin)
	services.AttachDiagnosticRuntime(diagSvc, app, mainWin)
	services.AttachDiagnosticSnapshots(diagSvc, syncMgr)
	services.AttachWorkBuddyRuntime(wbMailSvc, app, mainWin)
	services.AttachAgentRuntime(agentSvc, app, mainWin)
	attachWindowLifecycle(app, mainWin, desktopSvc, geom, hideBoot)
	attachWindowFileDropBridge(mainWin, bus)
	desktopSvc.attachPendingWake(mainWin)

	tray := setupSystemTray(app, desktopSvc, profMgr)
	shell := newNativeShellCoordinator(app, mainWin, tray, profMgr)
	profMgr.RegisterHook(shell)
	shell.AttachEvents(bus, syncMgr)
	setupPlatformRuntime(app, desktopSvc, shell)

	toastQueue := startSystemToastQueue(bus)
	defer toastQueue.Stop()
	services.AttachToastCleaner(mailSvc, toastQueue.ClearPending)
	bus.Subscribe(func(name string, _ any) {
		if name == events.ProfileSwitched {
			toastQueue.ClearPending("")
			rebuildTrayMenu(app, tray, desktopSvc, profMgr)
		}
	})
	pipeline.SetNotifier(toastQueue.NotifyIncoming)
	if !quitOnly {
		_ = profMgr.InitStartup()
		shell.RefreshUnread()
		rebuildTrayMenu(app, tray, desktopSvc, profMgr)
	}

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
