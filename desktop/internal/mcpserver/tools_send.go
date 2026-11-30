package mcpserver

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"omnimail/internal/accounts"
	"omnimail/internal/apperr"
	"omnimail/internal/events"
	"omnimail/internal/outbox"
)

func (m *Manager) toolListDrafts(gctx *GuardContext, _ json.RawMessage) (toolOutcome, error) {
	_, allowedMap, err := resolveAllowedRegularAccounts(gctx)
	if err != nil {
		return toolOutcome{}, err
	}
	all, err := outbox.ListDrafts(gctx.Session.DB)
	if err != nil {
		return toolOutcome{}, err
	}
	type draftSummary struct {
		ID        string   `json:"id"`
		AccountID string   `json:"accountId"`
		Mode      string   `json:"mode"`
		To        []string `json:"to"`
		Subject   string   `json:"subject"`
		SavedAt   string   `json:"savedAt"`
	}
	items := make([]draftSummary, 0, len(all))
	for _, d := range all {
		if _, ok := allowedMap[d.AccountID]; ok {
			items = append(items, draftSummary{
				ID: d.ID, AccountID: d.AccountID, Mode: d.Mode, To: d.To, Subject: d.Subject, SavedAt: d.SavedAt,
			})
		}
	}
	return toolOutcome{
		Data:    map[string]any{"drafts": items},
		Summary: fmt.Sprintf("列出本地草稿（%d 封）", len(items)),
	}, nil
}

func (m *Manager) toolGetDraft(gctx *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	var in struct {
		DraftID string `json:"draftId"`
	}
	_ = json.Unmarshal(raw, &in)
	_, allowedMap, err := resolveAllowedRegularAccounts(gctx)
	if err != nil {
		return toolOutcome{}, err
	}
	d, err := outbox.GetDraft(gctx.Session.DB, in.DraftID)
	if err != nil {
		return toolOutcome{}, err
	}
	if _, ok := allowedMap[d.AccountID]; !ok {
		return toolOutcome{Summary: "越权读取未授权账号草稿"}, apperr.New(apperr.CodeMcpForbidden, "该草稿所属账号不在允许范围内")
	}
	return toolOutcome{Data: d, Summary: "读取草稿详情 · " + truncatePreviewRunes(d.Subject, 60), DraftID: d.ID}, nil
}

func (m *Manager) toolDeleteDraft(gctx *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	var in struct {
		DraftID string `json:"draftId"`
	}
	_ = json.Unmarshal(raw, &in)
	_, allowedMap, err := resolveAllowedRegularAccounts(gctx)
	if err != nil {
		return toolOutcome{}, err
	}
	d, err := outbox.GetDraft(gctx.Session.DB, in.DraftID)
	if err != nil {
		return toolOutcome{}, err
	}
	if _, ok := allowedMap[d.AccountID]; !ok {
		return toolOutcome{Summary: "越权删除未授权账号草稿"}, apperr.New(apperr.CodeMcpForbidden, "该草稿所属账号不在允许范围内")
	}
	if err := outbox.DeleteDraft(gctx.Session.DB, d.ID); err != nil {
		return toolOutcome{}, err
	}
	m.emitDraftMailDelta(gctx, d.AccountID)
	return toolOutcome{
		Data:    map[string]any{"deleted": true, "draftId": d.ID},
		Summary: "删除草稿 · " + truncatePreviewRunes(d.Subject, 60), DraftID: d.ID,
	}, nil
}

func (m *Manager) toolOpenDraftInApp(gctx *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	var in struct {
		DraftID string `json:"draftId"`
	}
	_ = json.Unmarshal(raw, &in)
	_, allowedMap, err := resolveAllowedRegularAccounts(gctx)
	if err != nil {
		return toolOutcome{}, err
	}
	d, err := outbox.GetDraft(gctx.Session.DB, in.DraftID)
	if err != nil {
		return toolOutcome{}, err
	}
	if _, ok := allowedMap[d.AccountID]; !ok {
		return toolOutcome{Summary: "越权唤起未授权账号草稿"}, apperr.New(apperr.CodeMcpForbidden, "该草稿所属账号不在允许范围内")
	}
	m.wakeDesktopWindow()
	if m.bus != nil {
		m.bus.Emit(events.McpOpenDraft, events.McpOpenDraftPayload{DraftID: d.ID})
	}
	return toolOutcome{
		Data:    map[string]any{"opened": true, "draftId": d.ID},
		Summary: "桌面唤起写信窗 · " + truncatePreviewRunes(d.Subject, 60),
		DraftID: d.ID,
	}, nil
}

func (m *Manager) toolSendDraft(gctx *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	var in struct {
		DraftID string `json:"draftId"`
	}
	_ = json.Unmarshal(raw, &in)
	if strings.TrimSpace(in.DraftID) == "" {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "缺少 draftId")
	}
	if gctx.Client.SendPolicy == SendPolicyDisabled {
		return toolOutcome{Summary: "发信策略已禁用对外发信"}, apperr.New(apperr.CodeMcpForbidden, "当前密钥仅允许读写草稿，已禁止发起发信")
	}

	_, allowedMap, err := resolveAllowedRegularAccounts(gctx)
	if err != nil {
		return toolOutcome{}, err
	}
	d, err := outbox.GetDraft(gctx.Session.DB, in.DraftID)
	if err != nil {
		return toolOutcome{}, err
	}
	acc, ok := allowedMap[d.AccountID]
	if !ok {
		return toolOutcome{Summary: "越权使用未授权发件账号"}, apperr.New(apperr.CodeMcpForbidden, "该草稿发件账号不在密钥允许范围内")
	}
	if acc.SendMode == accounts.SendReceiveOnly {
		return toolOutcome{Summary: "只收件账号拒绝发信"}, accounts.ReceiveOnlyError()
	}
	if len(d.To) == 0 && len(d.Cc) == 0 && len(d.Bcc) == 0 {
		return toolOutcome{Summary: "草稿缺少收件人"}, apperr.New(apperr.CodeInvalidInput, "草稿缺少收件人地址")
	}
	for _, att := range d.Attachments {
		if strings.TrimSpace(att.FilePath) != "" {
			return toolOutcome{Summary: "拦截含未审核本地附件的草稿自动发送"}, apperr.New(apperr.CodeMcpAttachmentBlocked, "草稿包含本地路径附件，请调用 open_draft_in_app 由用户在写信窗确认发送")
		}
	}

	rcptPreview := strings.Join(d.To, ", ")
	targetDesc := fmt.Sprintf("%s → %s", truncatePreviewRunes(d.Subject, 56), truncatePreviewRunes(rcptPreview, 48))

	if gctx.Client.SendPolicy == SendPolicyDirectControlled {
		since := time.Now().Add(-1 * time.Hour).UnixMilli()
		sentLastHour := CountClientDirectSendsSince(gctx.Session.DB, gctx.Client.ID, since)
		if sentLastHour >= gctx.Client.HourlySendLimit {
			return toolOutcome{Summary: "触发受控直发每小时配额上限", DraftID: d.ID},
				apperr.New(apperr.CodeMcpRateLimited, fmt.Sprintf("已达该密钥每小时直发上限（%d 封/小时）", gctx.Client.HourlySendLimit))
		}
		job, err := m.scheduler.SendDraft(gctx.Session, outbox.SendDraftRequest{
			DraftID: d.ID, BypassUndoWindow: false, MinUndoSeconds: 10,
		})
		if err != nil {
			return toolOutcome{DraftID: d.ID}, err
		}
		return toolOutcome{
			Data:    map[string]any{"status": "queued", "jobId": job.ID, "undoUntil": job.NotBeforeAt},
			Summary: targetDesc, DraftID: d.ID, AuditState: AuditAllowed,
		}, nil
	}

	effName := firstNonEmpty(gctx.EffectiveClientName, gctx.Client.Name)
	apr, err := InsertSendApproval(gctx.Session.DB, SendApprovalDTO{
		ClientID: gctx.Client.ID, ClientName: effName, DraftID: d.ID,
		AccountID: acc.ID, FromEmail: acc.Email, To: d.To, Cc: d.Cc, Bcc: d.Bcc,
		Subject: d.Subject, BodyPreview: d.Body,
	})
	if err != nil {
		return toolOutcome{DraftID: d.ID}, err
	}
	m.emitApprovalUpdated(apr.ID, d.ID, ApprovalPending, "")
	m.notifyApprovalRequest(effName)
	m.emitStatusChanged()
	return toolOutcome{
		Data: map[string]any{
			"status":     ApprovalPending,
			"approvalId": apr.ID,
			"expiresAt":  apr.ExpiresAt,
			"message":    "已提交至 OmniMail 桌面端等待用户审批（10 分钟内有效）",
		},
		Summary: targetDesc, DraftID: d.ID, ApprovalID: apr.ID, AuditState: AuditPendingApproval,
	}, nil
}
