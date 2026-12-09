package main

import (
	"fmt"
	"strconv"
	"sync"

	"omnimail/internal/events"
	"omnimail/internal/profilemgr"
	"omnimail/internal/search"
)

// formatMacDockBadge 按 macOS 原生「邮件（Mail.app）」习惯格式化未读数：
// 有未读时展示精确数字（不做 999+ 截断），0 或负数返回空串以移除角标。
func formatMacDockBadge(unread int) string {
	if unread <= 0 {
		return ""
	}
	return strconv.Itoa(unread)
}

// formatWindowsTaskbarBadge 按 Windows 任务栏小尺寸 Overlay 规范格式化未读数：
// 1~99 显示精确数字，超过 99 显示 "99+"，0 或负数返回空串以清除覆盖图标。
func formatWindowsTaskbarBadge(unread int) string {
	if unread <= 0 {
		return ""
	}
	if unread > 99 {
		return "99+"
	}
	return strconv.Itoa(unread)
}

// formatWindowsOverlayDesc 返回 Windows 任务栏覆盖角标的无障碍描述文本。
func formatWindowsOverlayDesc(unread int) string {
	if unread <= 0 {
		return ""
	}
	return fmt.Sprintf("%d 封未读邮件", unread)
}

// resolveActiveInboxUnread 只读查询当前活跃且已解锁空间的统一收件箱未读数；
// 若当前空间处于 PIN 锁定态、未打开或查询失败，一律返回 0，防止泄露锁屏空间信息。
func resolveActiveInboxUnread(mgr *profilemgr.Manager) int {
	if mgr == nil {
		return 0
	}
	sess, _, locked := mgr.InspectActiveState()
	if locked || sess == nil || sess.DB == nil {
		return 0
	}
	counts, err := search.GetFolderCounts(sess.DB, "")
	if err != nil || counts.Counts == nil {
		return 0
	}
	if n := counts.Counts["inbox"]; n > 0 {
		return n
	}
	return 0
}

// resolveUnreadFromMailDelta 从 MailDelta 事件载荷提取当前已解锁空间的收件箱未读数；
// 若事件未携带聚合目录计数，则回退查询活跃会话数据库。
func resolveUnreadFromMailDelta(mgr *profilemgr.Manager, payload any) int {
	if mgr == nil {
		return 0
	}
	sess, _, locked := mgr.InspectActiveState()
	if locked || sess == nil || sess.DB == nil {
		return 0
	}
	if delta, ok := payload.(events.MailDeltaPayload); ok && delta.FolderCounts != nil {
		if n := delta.FolderCounts["inbox"]; n > 0 {
			return n
		}
		return 0
	}
	return resolveActiveInboxUnread(mgr)
}

type nativeShellState struct {
	mu         sync.Mutex
	unread     int
	unreadInit bool
	hasDot     bool
	dotInit    bool
	dark       bool
	themeInit  bool
	ready      bool
}

func (s *nativeShellState) markReady(dark bool) (unread int, curDark bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ready = true
	s.dark = dark
	s.themeInit = true
	return s.unread, s.dark
}

func (s *nativeShellState) setUnread(unread int) (clamped int, unreadChanged bool, dotChanged bool, dark bool, ready bool) {
	if unread < 0 {
		unread = 0
	}
	wantDot := unread > 0

	s.mu.Lock()
	defer s.mu.Unlock()
	unreadChanged = !s.unreadInit || s.unread != unread
	dotChanged = !s.dotInit || s.hasDot != wantDot
	s.unread = unread
	s.unreadInit = true
	s.hasDot = wantDot
	s.dotInit = true
	return unread, unreadChanged, dotChanged, s.dark, s.ready
}

func (s *nativeShellState) setTheme(dark bool) (changed bool, unread int, hasDot bool, ready bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	changed = !s.themeInit || s.dark != dark
	s.dark = dark
	s.themeInit = true
	return changed, s.unread, s.hasDot, s.ready
}

func (s *nativeShellState) snapshot() (unread int, dark bool, ready bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.unread, s.dark, s.ready
}
