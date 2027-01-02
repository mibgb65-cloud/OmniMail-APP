package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

const (
	companionIcon   = 64
	companionWidth  = 396
	companionHeight = 520
)

func companionOptions(r application.Rect) application.WebviewWindowOptions {
	return application.WebviewWindowOptions{
		Name:            "agent-companion",
		Title:           "OmniMail",
		URL:             "/?window=agent-companion",
		InitialPosition: application.WindowXY,
		X:               r.X, Y: r.Y,
		Width: r.Width, Height: r.Height,
		Hidden:                true,
		AlwaysOnTop:           true,
		Frameless:             true,
		DisableResize:         true,
		MinimiseButtonState:   application.ButtonDisabled,
		MaximiseButtonState:   application.ButtonDisabled,
		FullscreenButtonState: application.ButtonDisabled,
		BackgroundType:        application.BackgroundTypeTransparent,
		BackgroundColour:      application.NewRGBA(0, 0, 0, 0),
		Windows: application.WindowsWindow{
			HiddenOnTaskbar:                   true,
			DisableFramelessWindowDecorations: true,
			WindowDidMoveDebounceMS:           180,
		},
		Mac: application.MacWindow{
			WindowClass: application.MacWindowClassPanel,
			Backdrop:    application.MacBackdropTransparent,
			// 默认圆角会保留 AppKit 窗框。使用无装饰透明面板，由页面绘制圆形按钮。
			CornerType:         application.MacWindowCornerTypeSquare,
			DisableShadow:      true,
			CollectionBehavior: application.MacWindowCollectionBehaviorCanJoinAllSpaces | application.MacWindowCollectionBehaviorFullScreenAuxiliary,
			PanelPreferences:   application.MacPanelPreferences{FloatingPanel: true, NonActivating: true, BecomesKeyOnlyIfNeeded: true},
		},
	}
}

func workArea(bounds application.Rect) application.Rect {
	screen := application.ScreenNearestDipRect(bounds)
	if screen == nil {
		return application.Rect{Width: defaultWindowWidth, Height: defaultWindowHeight}
	}
	if screen.WorkArea.Width <= 0 || screen.WorkArea.Height <= 0 {
		return screen.Bounds
	}
	return screen.WorkArea
}

// 以小窗靠近的屏幕边缘为锚点，右下角展开向左上方生长。坐标与尺寸均为逻辑像素。
func fitCompanion(area, box application.Rect, width, height int) application.Rect {
	width = min(width, area.Width)
	height = min(height, area.Height)
	if box.X+box.Width/2 > area.X+area.Width/2 {
		box.X += box.Width - width
	}
	if box.Y+box.Height/2 > area.Y+area.Height/2 {
		box.Y += box.Height - height
	}
	box.Width, box.Height = width, height
	box.X = max(area.X, min(area.X+area.Width-width, box.X))
	box.Y = max(area.Y, min(area.Y+area.Height-height, box.Y))
	return box
}

func (s *DesktopService) initialCompanionBounds() application.Rect {
	area := workArea(s.win.Bounds())
	point := application.Point{X: area.X + area.Width - companionIcon - 16, Y: area.Y + area.Height - companionIcon - 16}
	path := filepath.Join(s.store.getDataDir(), "agent-companion.json")
	if data, err := os.ReadFile(path); err == nil {
		var saved application.Point
		if json.Unmarshal(data, &saved) == nil && saved.X > -100000 && saved.X < 100000 && saved.Y > -100000 && saved.Y < 100000 {
			point = saved
		}
	}
	box := application.Rect{X: point.X, Y: point.Y, Width: companionIcon, Height: companionIcon}
	return fitCompanion(workArea(box), box, companionIcon, companionIcon)
}

func (s *DesktopService) trackCompanionPosition(win *application.WebviewWindow) {
	var timer *time.Timer
	win.OnWindowEvent(events.Common.WindowDidMove, func(*application.WindowEvent) {
		application.InvokeAsync(func() {
			if s.companion.window != win || !s.companion.visible {
				return
			}
			if timer != nil {
				timer.Stop()
			}
			timer = time.AfterFunc(200*time.Millisecond, func() {
				application.InvokeAsync(func() {
					if s.companion.window != win || !s.companion.visible {
						return
					}
					box := win.Bounds()
					area := workArea(box)
					if fixed := fitCompanion(area, box, box.Width, box.Height); fixed != box {
						win.SetBounds(fixed)
					}
					icon := fitCompanion(area, box, companionIcon, companionIcon)
					path := filepath.Join(s.store.getDataDir(), "agent-companion.json")
					data, _ := json.Marshal(application.Point{X: icon.X, Y: icon.Y})
					_ = os.WriteFile(path, data, 0o600)
				})
			})
		})
	})
}

func moveCompanion(w *application.WebviewWindow, direction string) {
	box := w.Bounds()
	switch direction {
	case "ArrowLeft":
		box.X -= 16
	case "ArrowRight":
		box.X += 16
	case "ArrowUp":
		box.Y -= 16
	case "ArrowDown":
		box.Y += 16
	}
	w.SetBounds(fitCompanion(workArea(box), box, box.Width, box.Height))
}

// 等内容完成布局再显示，收起时原生点击区域也一同缩小。
func (s *DesktopService) FitAgentCompanion(ctx context.Context, revision int64, height int) {
	application.InvokeSync(func() {
		c := &s.companion
		if !c.current(ctx) || !c.ready || c.revision != revision || height <= 0 {
			return
		}
		box := c.window.Bounds()
		width := companionWidth
		height = max(96, min(height, companionHeight))
		if !c.frame.Expanded {
			width, height = companionIcon, companionIcon
		}
		if next := fitCompanion(workArea(box), box, width, height); next != box {
			c.window.SetBounds(next)
		}
		if !c.visible {
			c.startup.Stop()
			c.visible = true
			showAgentCompanion(c.window)
		}
	})
}
