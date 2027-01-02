package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

const (
	minWindowWidth      = 960
	minWindowHeight     = 640
	defaultWindowWidth  = 1440
	defaultWindowHeight = 900
)

type WindowGeometryState struct {
	X         int  `json:"x"`
	Y         int  `json:"y"`
	Width     int  `json:"width"`
	Height    int  `json:"height"`
	HasPos    bool `json:"hasPos"`
	Maximised bool `json:"maximised"`
}

func normalizeWindowGeometry(in WindowGeometryState) WindowGeometryState {
	out := in
	if out.Width < minWindowWidth || out.Width > 7680 {
		out.Width = defaultWindowWidth
	}
	if out.Height < minWindowHeight || out.Height > 4320 {
		out.Height = defaultWindowHeight
	}
	// 屏蔽 Windows 最小化时的 -32000 伪坐标与异常离屏位置
	if out.HasPos && (out.X < -4000 || out.Y < -4000 || out.X > 16000 || out.Y > 16000) {
		out.HasPos, out.X, out.Y = false, 0, 0
	}
	return out
}

func (s *DesktopStateStore) windowStateFilePath() string {
	return filepath.Join(s.getDataDir(), "window-state.json")
}

func (s *DesktopStateStore) readWindowGeometry() WindowGeometryState {
	def := WindowGeometryState{Width: defaultWindowWidth, Height: defaultWindowHeight}
	raw, err := os.ReadFile(s.windowStateFilePath())
	if err != nil {
		return def
	}
	var loaded WindowGeometryState
	if err := json.Unmarshal(raw, &loaded); err != nil {
		return def
	}
	return normalizeWindowGeometry(loaded)
}

func (s *DesktopStateStore) saveWindowGeometry(state WindowGeometryState) {
	norm := normalizeWindowGeometry(state)
	dataDir := s.getDataDir()
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return
	}
	raw, err := json.MarshalIndent(norm, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(filepath.Join(dataDir, "window-state.json"), raw, 0o600)
}

func mainWindowOptions(geom WindowGeometryState, theme string, autostart, hidden bool) application.WebviewWindowOptions {
	return mainWindowOptionsForOS(runtime.GOOS, geom, theme, autostart, hidden)
}

func mainWindowOptionsForOS(goos string, geom WindowGeometryState, theme string, autostart, hidden bool) application.WebviewWindowOptions {
	startURL := "/"
	if hidden {
		startURL = "/?silent=1"
	} else if autostart {
		startURL = "/?autostart=1"
	}
	isMac := goos == "darwin"
	isLinux := goos == "linux"
	opts := application.WebviewWindowOptions{
		Name:             "main",
		Title:            "OmniMail",
		Width:            geom.Width,
		Height:           geom.Height,
		MinWidth:         minWindowWidth,
		MinHeight:        minWindowHeight,
		Frameless:        !isMac && !isLinux,
		Hidden:           hidden,
		EnableFileDrop:   true,
		BackgroundColour: splashWindowBackground(theme),
		URL:              startURL,
		DevToolsEnabled:  !isProductionBuild,
		InitialPosition:  application.WindowCentered,
		StartState:       application.WindowStateNormal,
	}
	if isMac {
		applyMacWindowChrome(&opts)
	} else if isLinux {
		applyLinuxWindowChrome(&opts)
	} else if goos == "windows" {
		if !isProductionBuild {
			opts.Title = "OmniMail · 开发版"
		}
		applyWindowsWindowChrome(&opts, theme, hasWindowsTouchscreen())
	}

	if geom.HasPos {
		opts.InitialPosition = application.WindowXY
		opts.X, opts.Y = geom.X, geom.Y
	}
	return opts
}

func attachWindowLifecycle(app *application.App, win *application.WebviewWindow, svc *DesktopService, cur WindowGeometryState, hidden bool) {
	var mu sync.Mutex
	restore := newWindowMaximiseRestore(cur.Maximised, hidden)
	applyRestore := func() {
		if restore.claim() {
			// 等初始几何、WebView 和可见性均就绪，避免静默启动时提前显示窗口。
			win.Maximise()
			restore.finished()
		}
	}
	win.OnWindowEvent(events.Common.WindowRuntimeReady, func(_ *application.WindowEvent) {
		restore.ready.Store(true)
		applyRestore()
	})
	win.OnWindowEvent(events.Common.WindowShow, func(_ *application.WindowEvent) {
		restore.visible.Store(true)
		applyRestore()
	})

	snapshotNormal := func() {
		if restore.pending.Load() || win.IsMaximised() || win.IsMinimised() {
			return
		}
		b := win.Bounds()
		if b.Width < minWindowWidth || b.Height < minWindowHeight {
			return
		}
		mu.Lock()
		cur.X, cur.Y = b.X, b.Y
		cur.Width, cur.Height = b.Width, b.Height
		cur.HasPos = true
		cur.Maximised = false
		svc.store.saveWindowGeometry(cur)
		mu.Unlock()
	}

	setMaxState := func(maximised bool) {
		if !maximised && restore.pending.Load() {
			return
		}
		mu.Lock()
		cur.Maximised = maximised
		svc.store.saveWindowGeometry(cur)
		mu.Unlock()
	}

	win.OnWindowEvent(events.Common.WindowDidMove, func(_ *application.WindowEvent) {
		snapshotNormal()
	})
	win.OnWindowEvent(events.Common.WindowDidResize, func(_ *application.WindowEvent) {
		snapshotNormal()
	})
	win.OnWindowEvent(events.Common.WindowMaximise, func(_ *application.WindowEvent) {
		setMaxState(true)
	})
	win.OnWindowEvent(events.Common.WindowUnMaximise, func(_ *application.WindowEvent) {
		setMaxState(false)
		snapshotNormal()
	})
	win.OnWindowEvent(events.Common.WindowRestore, func(_ *application.WindowEvent) {
		setMaxState(win.IsMaximised())
		snapshotNormal()
	})

	win.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		snapshotNormal()
		if !win.IsMinimised() && !restore.pending.Load() {
			setMaxState(win.IsMaximised())
		}
		if !svc.isQuitting() && svc.store.readPreferences().CloseToTray {
			event.Cancel()
			win.Hide()
			return
		}
		svc.requestQuit()
		app.Quit()
	})
}
