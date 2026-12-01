//go:build !bindings

package main

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"omnimail/internal/events"
	"omnimail/internal/profilemgr"
)

func TestNativeBadgeFormatting(t *testing.T) {
	for _, tc := range []struct {
		unread int
		want   string
	}{
		{-5, ""}, {0, ""}, {1, "1"}, {42, "42"}, {99, "99"}, {100, "100"}, {1280, "1280"},
	} {
		if got := formatMacDockBadge(tc.unread); got != tc.want {
			t.Fatalf("formatMacDockBadge(%d) = %q, want %q", tc.unread, got, tc.want)
		}
	}
	for _, tc := range []struct {
		unread int
		want   string
	}{
		{-1, ""}, {0, ""}, {1, "1"}, {99, "99"}, {100, "99+"}, {1280, "99+"},
	} {
		if got := formatWindowsTaskbarBadge(tc.unread); got != tc.want {
			t.Fatalf("formatWindowsTaskbarBadge(%d) = %q, want %q", tc.unread, got, tc.want)
		}
	}
	if desc := formatWindowsOverlayDesc(0); desc != "" {
		t.Fatalf("0 未读不应生成无障碍角标描述，实际=%q", desc)
	}
	if desc := formatWindowsOverlayDesc(128); desc != "128 封未读邮件" {
		t.Fatalf("无障碍角标描述不符：%q", desc)
	}
}

func TestBadgeOverlayAndTrayDotRendering(t *testing.T) {
	if _, err := renderBadgeOverlayPNG(""); err == nil {
		t.Fatal("空标签应拒绝渲染")
	}
	if _, err := renderBadgeOverlayPNG("99?"); err == nil {
		t.Fatal("非法字符应拒绝渲染")
	}
	previewDir := os.Getenv("OMNIMAIL_BADGE_PREVIEW_DIR")
	for _, label := range []string{"1", "8", "42", "99", "99+"} {
		raw, err := renderBadgeOverlayPNG(label)
		if err != nil {
			t.Fatalf("渲染角标 %q 失败: %v", label, err)
		}
		if previewDir != "" {
			_ = os.WriteFile(filepath.Join(previewDir, "badge-"+label+".png"), raw, 0o600)
		}
		img, err := png.Decode(bytes.NewReader(raw))
		if err != nil || img.Bounds().Dx() != 48 || img.Bounds().Dy() != 48 {
			t.Fatalf("解码 48x48 角标 PNG %q 失败: %v", label, err)
		}
		if _, _, _, a := img.At(0, 0).RGBA(); a != 0 {
			t.Fatalf("角标四角应保持全透明，实际 alpha=%d", a)
		}
		hasWhiteText, hasRedFill := false, false
		for y := 10; y < 38; y++ {
			for x := 10; x < 38; x++ {
				r, g, b, a := img.At(x, y).RGBA()
				if a > 60000 && r > 60000 && g > 60000 && b > 60000 {
					hasWhiteText = true
				}
				if a > 60000 && r > 50000 && g < 22000 && b < 20000 {
					hasRedFill = true
				}
			}
		}
		if !hasWhiteText || !hasRedFill {
			t.Fatalf("角标 %q 缺少白字或红底像素 (white=%v, red=%v)", label, hasWhiteText, hasRedFill)
		}
	}

	lightIcon, darkIcon := appIconForTheme(false), appIconForTheme(true)
	if len(lightIcon) == 0 || len(darkIcon) == 0 || bytes.Equal(lightIcon, darkIcon) {
		t.Fatal("浅色与深色自适应品牌图标必须同时存在且图稿不同")
	}
	for _, dark := range []bool{false, true} {
		clean, dotted := cachedTrayIconPNG(dark, false), cachedTrayIconPNG(dark, true)
		if previewDir != "" {
			suffix := "light"
			if dark {
				suffix = "dark"
			}
			_ = os.WriteFile(filepath.Join(previewDir, "tray-"+suffix+"-dot.png"), dotted, 0o600)
		}
		if bytes.Equal(clean, dotted) {
			t.Fatalf("dark=%v 托盘未读红点图应与无未读图区分", dark)
		}
		dotImg, err := png.Decode(bytes.NewReader(dotted))
		if err != nil || dotImg.Bounds().Dx() != 64 || dotImg.Bounds().Dy() != 64 {
			t.Fatalf("解码 64x64 托盘图标失败: %v", err)
		}
		r, g, b, a := dotImg.At(50, 14).RGBA()
		if a < 60000 || r < 55000 || g > 25000 || b > 25000 {
			t.Fatalf("dark=%v 托盘右上角应绘制醒目红点，实际 RGBA=(%d,%d,%d,%d)", dark, r, g, b, a)
		}
	}
}

func TestNativeShellStateAndPinLockGuard(t *testing.T) {
	var st nativeShellState
	if c, uChg, dChg, _, ready := st.setUnread(5); c != 5 || !uChg || !dChg || ready {
		t.Fatalf("首次未读写入状态异常: c=%d uChg=%v dChg=%v ready=%v", c, uChg, dChg, ready)
	}
	if _, uChg, dChg, _, _ := st.setUnread(5); uChg || dChg {
		t.Fatal("相同未读数不应重复触发原生刷新")
	}
	if _, uChg, dChg, _, _ := st.setUnread(9); !uChg || dChg {
		t.Fatal("5 -> 9 应仅更新数字而不重建托盘红点图标")
	}
	if _, uChg, dChg, _, _ := st.setUnread(0); !uChg || !dChg {
		t.Fatal("9 -> 0 应同时清除数字角标与托盘红点")
	}

	root := t.TempDir()
	store := &DesktopStateStore{
		configRoot: filepath.Join(root, "cfg"), localRoot: filepath.Join(root, "local"), installDir: filepath.Join(root, "app"),
	}
	svc := NewDesktopService(store, LaunchIntent{})
	if _, err := svc.CompleteInitialSetup(InitialSetupInput{
		DataDir:     filepath.Join(root, "data"),
		Preferences: DesktopPreferences{ThemePreference: "system", ResolvedTheme: "light", Language: "zh-CN"},
	}); err != nil {
		t.Fatalf("初始化数据目录失败: %v", err)
	}
	mgr := profilemgr.NewManager(store, events.NewBus())
	defer mgr.Close()
	if err := mgr.InitStartup(); err != nil {
		t.Fatalf("启动默认空间失败: %v", err)
	}
	sess, err := mgr.ActiveSession()
	if err != nil {
		t.Fatalf("获取活跃会话失败: %v", err)
	}
	now := time.Now().UnixMilli()
	if _, err := sess.DB.Exec(`INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at,send_mode,protocol,jmap_session_url,jmap_account_id,jmap_push_state) VALUES ('a1','测试邮箱','测','u@example.com','gmail','Gmail','oauth','imap.gmail.com',993,'SSL/TLS','smtp.gmail.com',465,'SSL/TLS',?,'smtp','imap','','','idle')`, now); err != nil {
		t.Fatalf("写入测试账户失败: %v", err)
	}
	for _, m := range []struct {
		id, folder string
		unread     int
	}{{"m1", "inbox", 1}, {"m2", "inbox", 1}, {"m3", "inbox", 0}, {"m4", "trash", 1}} {
		_, _ = sess.DB.Exec(`INSERT INTO threads(id,account_id,subject,last_msg_at) VALUES(?,'a1','subj',?)`, "t-"+m.id, now)
		if _, err := sess.DB.Exec(`INSERT INTO messages(id,account_id,thread_id,folder,subject,sent_at,received_at,is_unread) VALUES(?,?,?,?,'subj',?,?,?)`,
			m.id, "a1", "t-"+m.id, m.folder, now, now, m.unread); err != nil {
			t.Fatalf("写入测试邮件失败: %v", err)
		}
	}
	if got := resolveActiveInboxUnread(mgr); got != 2 {
		t.Fatalf("收件箱未读数应为 2，实际=%d", got)
	}
	if got := resolveUnreadFromMailDelta(mgr, events.MailDeltaPayload{FolderCounts: map[string]int{"inbox": 14}}); got != 14 {
		t.Fatalf("MailDelta 快照未读提取错误，实际=%d", got)
	}
	pin := "246810"
	if _, err := mgr.UpdateProfile(profilemgr.UpdateProfileRequest{ID: sess.Meta.ID, NewPIN: &pin}); err != nil {
		t.Fatalf("设置空间 PIN 失败: %v", err)
	}
	if err := mgr.LockProfile(sess.Meta.ID); err != nil {
		t.Fatalf("锁定空间失败: %v", err)
	}
	if resolveActiveInboxUnread(mgr) != 0 || resolveUnreadFromMailDelta(mgr, events.MailDeltaPayload{FolderCounts: map[string]int{"inbox": 99}}) != 0 {
		t.Fatal("PIN 锁屏状态下未读数与迟到 MailDelta 均必须返回 0")
	}
	if _, err := mgr.SwitchProfile(sess.Meta.ID, "246810"); err != nil {
		t.Fatalf("解锁空间失败: %v", err)
	}
	if got := resolveActiveInboxUnread(mgr); got != 2 {
		t.Fatalf("解锁空间后未读数应恢复为 2，实际=%d", got)
	}
}
