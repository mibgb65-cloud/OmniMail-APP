package mcpserver

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"omnimail/internal/ai"
	"omnimail/internal/apperr"
	"omnimail/internal/omniagent"
	"omnimail/internal/outbox"
)

type omniDraftGuard struct {
	version, from, replyID string
	checkSend              func(context.Context, *sql.Tx) error
}

func omniOperationDetail(g *GuardContext, call omniagent.WorkspaceCall) (string, error) {
	switch call.Name {
	case "get_draft", "send_draft", "update_draft", "delete_draft", "ui_open_compose_prefill":
	default:
		return omniActionDetail(g, call, "")
	}
	var in struct {
		DraftID string `json:"draftId"`
	}
	if json.Unmarshal(call.Args, &in) != nil {
		return "", omniagent.ErrScope
	}
	if call.Name == "ui_open_compose_prefill" && strings.TrimSpace(in.DraftID) == "" {
		return omniActionDetail(g, call, "")
	}
	d, err := outbox.GetDraft(g.Session.DB, in.DraftID)
	if err != nil {
		return "", err
	}
	_, allowed, err := resolveAllowedRegularAccounts(g)
	if err != nil {
		return "", err
	}
	acc, ok := allowed[d.AccountID]
	if !ok {
		return "", omniagent.ErrScope
	}
	g.omniDraft = &omniDraftGuard{version: outbox.DraftVersion(d), from: acc.Email, replyID: d.ReplyToMailID}
	switch call.Name {
	case "get_draft":
		return omniActionDetail(g, call, fmt.Sprintf("读取 %s 的草稿《%s》？", acc.Email, d.Subject))
	case "delete_draft":
		return fmt.Sprintf("删除 %s 的草稿《%s》？\n收件人：%s\n正文：\n%s", acc.Email, d.Subject, strings.Join(d.To, ", "), d.Body), nil
	case "update_draft", "ui_open_compose_prefill":
		return omniActionDetail(g, call, fmt.Sprintf("修改 %s 的草稿《%s》？", acc.Email, d.Subject))
	}
	if d.ScheduledAtUnixMs != 0 {
		return "", apperr.New(apperr.CodeInvalidInput, "请在写信窗口核对定时发送时间")
	}
	if d.CalendarInvite != nil || len(d.Attachments) != 0 || d.BodyHTML != "" && d.BodyHTML != outbox.AgentBodyHTML(d.Body) {
		return "", apperr.New(apperr.CodeMcpAttachmentBlocked, "请在写信窗口核对富文本、附件或会议邀请后发送")
	}
	g.Client.SendPolicy = SendPolicyDirectControlled
	return fmt.Sprintf("将这封邮件加入发件箱，至少保留 10 秒撤销时间。\n发件人：%s\n收件人：%s\n抄送：%s\n密送：%s\n主题：%s\n正文：\n%s", acc.Email, strings.Join(d.To, ", "), strings.Join(d.Cc, ", "), strings.Join(d.Bcc, ", "), d.Subject, d.Body), nil
}

func (m *Manager) queueControlledDraft(g *GuardContext, id string) (outbox.OutboxJobDTO, error) {
	if m.scheduler == nil {
		return outbox.OutboxJobDTO{}, omniagent.ErrScope
	}
	if guard := g.omniDraft; guard != nil {
		return m.scheduler.SendWorkspaceDraft(g.Session, id, guard.version, guard.from, g.Client.HourlySendLimit, func(tx *sql.Tx) error {
			if guard.replyID != "" && classifyStoredMessage(tx, guard.replyID, false).Tier != ai.SensitiveNone {
				return apperr.New(apperr.CodeInvalidInput, "原邮件已无法共享，请重新核对草稿")
			}
			if guard.checkSend != nil {
				return guard.checkSend(g.context(), tx)
			}
			return g.context().Err()
		})
	}
	since := time.Now().Add(-time.Hour).UnixMilli()
	if CountClientDirectSendsSince(g.Session.DB, g.Client.ID, since) >= g.Client.HourlySendLimit {
		return outbox.OutboxJobDTO{}, apperr.New(apperr.CodeMcpRateLimited, fmt.Sprintf("已达该密钥每小时发送上限（%d 封/小时）", g.Client.HourlySendLimit))
	}
	return m.scheduler.SendDraft(g.Session, outbox.SendDraftRequest{DraftID: id, MinUndoSeconds: 10})
}

func saveCheckedDraft(g *GuardContext, draft outbox.ComposeDraftState) (outbox.ComposeDraftState, error) {
	if guard := g.omniDraft; guard != nil {
		return outbox.UpdateWorkspaceDraft(g.Session.DB, draft, guard.version)
	}
	return outbox.SaveDraft(g.Session.DB, draft)
}
