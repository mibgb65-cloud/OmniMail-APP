package main

import (
	"context"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestAgentCompanionWindow(t *testing.T) {
	opts := companionOptions(application.Rect{X: 300, Y: 100, Width: 64, Height: 64})
	if !opts.AlwaysOnTop || !opts.Frameless || !opts.Hidden || !opts.DisableResize || opts.URL != "/?window=agent-companion" {
		t.Fatal("协作窗应独立、置顶，等视图就绪后显示")
	}
	if !opts.Windows.HiddenOnTaskbar || opts.Mac.WindowClass != application.MacWindowClassPanel || !opts.Mac.PanelPreferences.NonActivating {
		t.Fatal("协作窗应使用辅助窗口样式")
	}
	if opts.BackgroundType != application.BackgroundTypeTransparent || opts.Width != companionIcon || opts.Height != companionIcon {
		t.Fatal("收起后应为透明图标窗口")
	}
	if opts.Mac.Backdrop != application.MacBackdropTransparent || opts.Mac.CornerType != application.MacWindowCornerTypeSquare || !opts.Mac.DisableShadow {
		t.Fatal("macOS 协作窗应使用透明面板并关闭原生圆角窗框和阴影")
	}
}

func TestAgentCompanionBounds(t *testing.T) {
	screen := application.Rect{X: -1600, Y: -220, Width: 1600, Height: 860}
	for _, pos := range []application.Point{{X: -1590, Y: -210}, {X: -90, Y: -210}, {X: -1590, Y: 560}, {X: -90, Y: 560}} {
		box := application.Rect{X: pos.X, Y: pos.Y, Width: companionIcon, Height: companionIcon}
		open := fitCompanion(screen, box, companionWidth, companionHeight)
		if open.X < screen.X || open.Y < screen.Y || open.X+open.Width > screen.X+screen.Width || open.Y+open.Height > screen.Y+screen.Height {
			t.Fatalf("展开越界 %+v", open)
		}
		if closed := fitCompanion(screen, open, companionIcon, companionIcon); closed != box {
			t.Fatalf("收起时锚点漂移 %+v -> %+v", box, closed)
		}
	}
	tiny := application.Rect{X: 200, Y: 50, Width: 320, Height: 420}
	if got := fitCompanion(tiny, screen, companionWidth, companionHeight); got != tiny {
		t.Fatalf("断开副屏后应回到可用区域 %+v", got)
	}
}

func TestAgentCompanionFrame(t *testing.T) {
	f := CompanionFrame{ProfileID: "p", SessionID: "s", TurnID: "t", Theme: "light", Language: "zh-CN", State: "running", Engine: "codex", CanStop: true}
	if !f.valid() || !f.accepts("expand", "") || f.accepts("stop", "") {
		t.Fatal("图标态只提供展开与窗口操作")
	}
	f.Steps = []CompanionStep{{CallID: "a", Tool: "get_thread", Preview: "预览"}, {CallID: "b", Tool: "search_messages"}}
	if f.valid() {
		t.Fatal("图标态不应接收预览")
	}
	f.Expanded, f.CurrentID, f.CanLocate = true, "a", true
	if !f.valid() || !f.accepts("locate", "a") || f.accepts("locate", "b") || !f.accepts("pin", "b") || f.accepts("pin", "unknown") || !f.accepts("stop", "") || f.accepts("send", "") {
		t.Fatal("窗口操作应受本轮可见资料和操作范围约束")
	}
	f.Stopping = true
	f.Steps[1].Preview = "旧资料"
	if f.valid() || f.accepts("stop", "") {
		t.Fatal("只可预览选中项，停止请求期间禁止重复停止")
	}
	f.Steps[1].Preview = ""
	f.Steps[0].Image = "https://example.invalid/image.png"
	if f.valid() {
		t.Fatal("不接受外链图片")
	}
}

func TestAgentCompanionOwner(t *testing.T) {
	owner, cancel := context.WithCancel(context.Background())
	defer cancel()
	win := &application.WebviewWindow{}
	c := agentCompanion{window: win, owner: owner, frame: &CompanionFrame{}}
	ctx := context.WithValue(context.Background(), application.WindowKey, win)
	if !c.current(ctx) || c.current(context.Background()) || c.current(context.WithValue(ctx, application.WindowKey, &application.WebviewWindow{})) {
		t.Fatal("仅允许当前协作窗口回传操作")
	}
	cancel()
	if c.current(ctx) {
		t.Fatal("锁屏或切换空间后旧窗口应失效")
	}
}
