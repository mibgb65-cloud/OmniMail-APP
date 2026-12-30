package mcpserver

import (
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/events"
)

type pendingMailNavigation struct {
	target events.OpenMailIntent
	result chan bool
}

// 只接收对应请求的首个回执。普通选中项同步、旧窗口和晚到的回执不能确认另一次跳转。
func (m *Manager) ConfirmMailNavigation(requestID string, target events.OpenMailIntent, opened bool) {
	value, ok := m.mailNav.Load(requestID)
	if !ok {
		return
	}
	pending := value.(*pendingMailNavigation)
	if pending.target == target && m.mailNav.CompareAndDelete(requestID, pending) {
		pending.result <- opened
	}
}

func (m *Manager) navigateMail(g *GuardContext, payload events.AgentUINavigatePayload) (toolOutcome, error) {
	_, allowed, err := resolveReadableAccounts(g)
	if err != nil {
		return toolOutcome{}, err
	}
	ctx := g.context()
	err = g.Session.DB.QueryRowContext(ctx, "SELECT account_id,folder FROM messages WHERE id=?", payload.MailID).Scan(&payload.AccountID, &payload.Folder)
	target := events.OpenMailIntent{ProfileID: payload.ProfileID, AccountID: payload.AccountID, MailID: payload.MailID}
	_, authorized := allowed[target.AccountID]
	restricted := !allowAllMailFolders(g) && (payload.Folder == "spam" || payload.Folder == "trash")
	if err != nil || !authorized || restricted || !target.Valid() {
		return toolOutcome{}, apperr.New(apperr.CodeNotFound, "找不到可打开的邮件")
	}
	if err := ctx.Err(); err != nil {
		return toolOutcome{}, err
	}
	payload.SearchQuery = ""
	payload.RequestID = newSessionID()
	deadline := time.Now().Add(8 * time.Second)
	if end, ok := ctx.Deadline(); ok && end.Before(deadline) {
		deadline = end
	}
	payload.ExpiresAt = deadline.UnixMilli()
	pending := &pendingMailNavigation{target: target, result: make(chan bool, 1)}
	m.mailNav.Store(payload.RequestID, pending)
	defer m.mailNav.Delete(payload.RequestID)
	m.wakeDesktopWindow()
	m.bus.Emit(events.AgentUINavigate, payload)
	timer := time.NewTimer(time.Until(deadline))
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return toolOutcome{}, ctx.Err()
	case <-timer.C:
		return toolOutcome{}, apperr.New(apperr.CodeInternal, "未收到阅读区的邮件打开确认")
	case opened := <-pending.result:
		if !opened || ctx.Err() != nil || time.Now().After(deadline) {
			return toolOutcome{}, apperr.New(apperr.CodeNotFound, "阅读区未能打开指定邮件")
		}
		return toolOutcome{Data: map[string]any{"navigated": true, "route": "mail", "mailId": target.MailID}, Summary: "已打开指定邮件"}, nil
	}
}
