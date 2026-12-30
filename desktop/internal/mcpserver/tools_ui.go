package mcpserver

import (
	"encoding/json"
	"fmt"
	"strings"

	"omnimail/internal/ai"
	"omnimail/internal/apperr"
	"omnimail/internal/events"
)

func resolveTraceEngine(gctx *GuardContext) string {
	if gctx != nil && gctx.InternalLease != nil && gctx.InternalLease.EngineName != "" {
		return gctx.InternalLease.EngineName
	}
	if gctx != nil && gctx.Client.Preset != "" {
		return gctx.Client.Preset
	}
	return "agent"
}

func (m *Manager) toolGetWorkspaceContext(gctx *GuardContext, _ json.RawMessage) (toolOutcome, error) {
	snap := m.GetWorkspaceContext(gctx.Session.Meta.ID)
	if lease := gctx.InternalLease; lease != nil && lease.PinnedWorkspace != nil {
		snap = *lease.PinnedWorkspace
	}
	res := map[string]any{
		"screen":               snap.Screen,
		"activeFolder":         snap.ActiveFolder,
		"selectedMailId":       snap.SelectedMailID,
		"selectedPeerEmail":    snap.SelectedPeerEmail,
		"selectedCalendarDate": snap.SelectedCalendarDate,
	}
	if internalAgentRead(gctx) && len(snap.References) > 0 {
		res["references"] = snap.References
	}
	if selID := strings.TrimSpace(snap.SelectedMailID); selID != "" {
		_, allowedMap, err := resolveReadableAccounts(gctx)
		if err != nil {
			return toolOutcome{}, err
		}
		var accID, subj, senderName, senderEmail string
		qErr := gctx.Session.DB.QueryRow(`SELECT account_id, subject, sender_name, sender_email FROM messages WHERE id = ?`, selID).
			Scan(&accID, &subj, &senderName, &senderEmail)
		if qErr != nil {
			res["selectedMailId"] = ""
		} else if _, ok := allowedMap[accID]; !ok {
			res["selectedMailId"] = ""
		} else {
			cls := classifyReadableMessage(gctx, selID)
			if cls.Tier == ai.SensitiveHard || cls.Tier == ai.SensitiveSoft {
				return toolOutcome{
					Data: map[string]any{
						"sensitiveBlocked": true,
						"reason":           firstNonEmpty(cls.Reason, "命中验证码或敏感邮件保护规则"),
					},
					Summary:    "读取工作空间上下文（选中邮件已按敏感保护规则隔离）",
					AuditState: AuditBlockedSensitive,
				}, nil
			}
			res["selectedMailSubject"] = subj
			res["selectedMailSender"] = firstNonEmpty(senderName, senderEmail)
		}
	}
	return toolOutcome{Data: res, Summary: "读取当前工作空间视图 · " + snap.Screen}, nil
}

func (m *Manager) toolUINavigate(gctx *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	var in struct {
		Route        string `json:"route"`
		Folder       string `json:"folder"`
		MailID       string `json:"mailId"`
		PeerEmail    string `json:"peerEmail"`
		CalendarDate string `json:"calendarDate"`
		CalendarView string `json:"calendarView"`
		SearchQuery  string `json:"searchQuery"`
	}
	if len(raw) > 0 && json.Unmarshal(raw, &in) != nil {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "无效的界面导航参数")
	}
	route := strings.ToLower(strings.TrimSpace(in.Route))
	switch route {
	case "mail", "chat", "calendar", "contacts":
	default:
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "route 必须为 mail | chat | calendar | contacts")
	}
	for _, f := range []struct {
		v   string
		max int
	}{{in.Folder, 64}, {in.MailID, 128}, {in.PeerEmail, 256}, {in.CalendarDate, 32}, {in.CalendarView, 16}, {in.SearchQuery, 512}} {
		if !validInputText(f.v, f.max) {
			return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "导航参数超出长度或包含无效字符")
		}
	}
	calView := strings.ToLower(strings.TrimSpace(in.CalendarView))
	if calView != "" && calView != "month" && calView != "week" && calView != "agenda" {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "calendarView 仅支持 month | week | agenda")
	}
	folder := strings.ToLower(strings.TrimSpace(in.Folder))
	if !allowAllMailFolders(gctx) && (folder == "spam" || folder == "trash") {
		return toolOutcome{Summary: "拒绝跳转至垃圾邮件箱或回收站"}, apperr.New(apperr.CodeMcpSensitiveBlocked, "禁止跳转至垃圾邮件箱或回收站")
	}
	payload := events.AgentUINavigatePayload{
		ProfileID:    gctx.Session.Meta.ID,
		Engine:       resolveTraceEngine(gctx),
		Route:        route,
		Folder:       folder,
		MailID:       strings.TrimSpace(in.MailID),
		PeerEmail:    strings.TrimSpace(in.PeerEmail),
		CalendarDate: strings.TrimSpace(in.CalendarDate),
		CalendarView: calView,
		SearchQuery:  strings.TrimSpace(in.SearchQuery),
	}
	if m.bus == nil {
		return toolOutcome{}, apperr.New(apperr.CodeInternal, "桌面窗口不可用")
	}
	if in.MailID != "" {
		if route != "mail" || payload.MailID == "" {
			return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "打开指定邮件需使用 mail 视图和有效的 mailId")
		}
		return m.navigateMail(gctx, payload)
	}
	m.wakeDesktopWindow()
	m.bus.Emit(events.AgentUINavigate, payload)
	return toolOutcome{
		Data:    map[string]any{"navigated": true, "route": route, "calendarDate": payload.CalendarDate, "mailId": payload.MailID},
		Summary: "切换主界面视图 · " + route,
	}, nil
}

func (m *Manager) toolUIHighlightMessages(gctx *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	var in struct {
		MailIDs []string `json:"mailIds"`
		Reason  string   `json:"reason"`
	}
	if json.Unmarshal(raw, &in) != nil {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "无效的高亮邮件参数")
	}
	reason := strings.TrimSpace(in.Reason)
	if reason == "" || !validInputText(reason, 256) {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "请提供 1 至 256 个字符的高亮原因")
	}
	if len(in.MailIDs) == 0 || len(in.MailIDs) > 50 {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "mailIds 数量须在 1 至 50 之间")
	}
	_, allowedMap, err := resolveReadableAccounts(gctx)
	if err != nil {
		return toolOutcome{}, err
	}
	filtered := make([]string, 0, len(in.MailIDs))
	seen := make(map[string]bool, len(in.MailIDs))
	for _, rawID := range in.MailIDs {
		id := strings.TrimSpace(rawID)
		if id == "" || seen[id] || !validInputText(id, 128) {
			continue
		}
		var accID, folder string
		if gctx.Session.DB.QueryRow(`SELECT account_id, folder FROM messages WHERE id = ?`, id).Scan(&accID, &folder) != nil {
			continue
		}
		if _, ok := allowedMap[accID]; !ok || (!allowAllMailFolders(gctx) && (folder == "spam" || folder == "trash")) {
			continue
		}
		seen[id] = true
		filtered = append(filtered, id)
	}
	if m.bus != nil {
		m.bus.Emit(events.AgentUIHighlight, events.AgentUIHighlightPayload{
			ProfileID: gctx.Session.Meta.ID, Engine: resolveTraceEngine(gctx), MailIDs: filtered, Reason: reason,
		})
	}
	return toolOutcome{
		Data:    map[string]any{"highlightedCount": len(filtered), "mailIds": filtered, "reason": reason},
		Summary: fmt.Sprintf("聚焦高亮 %d 封邮件 · %s", len(filtered), truncatePreviewRunes(reason, 48)),
	}, nil
}
