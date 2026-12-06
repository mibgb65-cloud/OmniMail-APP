package mcpserver

import (
	"encoding/json"
	"strings"

	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/events"
	"omnimail/internal/mailproto"
	"omnimail/internal/outbox"
)

func (m *Manager) toolUIOpenComposePrefill(gctx *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	if !canCallTool(gctx.Client, ScopeWriteDraft) {
		return toolOutcome{Summary: "缺少草稿写入权限"}, apperr.New(apperr.CodeMcpForbidden, "ui_open_compose_prefill 需要同时具备 write_draft 与 ui_control 权限")
	}
	if err := rejectAnyAttachmentArgument(raw); err != nil {
		return toolOutcome{Summary: "拒绝挂载任意本地路径附件"}, err
	}
	var in struct {
		DraftID, Mode, AccountID, ReplyToMailID, Subject, Body string
		To, Cc, Bcc                                            []string
		CalendarInvite                                         *mailproto.ComposeCalendarInput `json:"calendarInvite"`
	}
	if json.Unmarshal(raw, &in) != nil {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "解析写信预填参数失败")
	}
	allowedList, allowedMap, err := resolveAllowedRegularAccounts(gctx)
	if err != nil {
		return toolOutcome{}, err
	}
	if len(allowedList) == 0 {
		return toolOutcome{Summary: "无可用授权邮箱"}, apperr.New(apperr.CodeMcpForbidden, "当前密钥没有可用的发件邮箱权限")
	}

	var draft outbox.ComposeDraftState
	isUpdate := strings.TrimSpace(in.DraftID) != ""
	if isUpdate {
		draft, err = outbox.GetDraft(gctx.Session.DB, in.DraftID)
		if err != nil {
			return toolOutcome{}, err
		}
		if _, ok := allowedMap[draft.AccountID]; !ok {
			return toolOutcome{Summary: "越权修改未授权账号草稿"}, apperr.New(apperr.CodeMcpForbidden, "草稿所属账号不在允许范围内")
		}
	} else {
		mode := strings.ToLower(strings.TrimSpace(in.Mode))
		if mode == "" {
			if strings.TrimSpace(in.ReplyToMailID) != "" {
				mode = "reply"
			} else {
				mode = "new"
			}
		}
		accID := strings.TrimSpace(in.AccountID)
		if accID != "" {
			if _, ok := allowedMap[accID]; !ok {
				return toolOutcome{Summary: "越权使用未授权发件账号"}, apperr.New(apperr.CodeMcpForbidden, "指定的发件账号不在允许范围内")
			}
		} else if mode == "new" {
			accID = allowedList[0].ID
		}
		switch mode {
		case "new":
		case "reply", "reply-all", "forward":
			if err := checkDraftQuote(gctx, allowedMap, strings.TrimSpace(in.ReplyToMailID)); err != nil {
				return toolOutcome{}, err
			}
		default:
			return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "无效的草稿类型")
		}
		settings := config.LoadProfileSettings(gctx.Session.ProfileDir)
		draft, err = outbox.CreateDraft(gctx.Session.DB, settings, outbox.CreateDraftRequest{
			Mode: mode, AccountID: accID, ReplyToMailID: strings.TrimSpace(in.ReplyToMailID),
			PrefillTo: in.To, Subject: in.Subject, Body: in.Body,
		})
		if err != nil {
			return toolOutcome{}, err
		}
		if _, ok := allowedMap[draft.AccountID]; !ok {
			_ = outbox.DeleteDraft(gctx.Session.DB, draft.ID)
			return toolOutcome{Summary: "原邮件账号不在密钥白名单内"}, apperr.New(apperr.CodeMcpForbidden, "原邮件所属账号不在允许范围内")
		}
	}

	if len(in.To) > 0 {
		draft.To = in.To
	}
	if len(in.Cc) > 0 {
		draft.Cc = in.Cc
		draft.ShowCcBcc = true
	}
	if len(in.Bcc) > 0 {
		draft.Bcc = in.Bcc
		draft.ShowCcBcc = true
	}
	if strings.TrimSpace(in.Subject) != "" {
		draft.Subject = in.Subject
	}
	if strings.TrimSpace(in.Body) != "" {
		if !isUpdate && (draft.Mode == "reply" || draft.Mode == "reply-all") && !strings.Contains(draft.Body, in.Body) {
			draft.Body = in.Body + draft.Body
		} else if isUpdate {
			draft.Body = in.Body
		}
	}
	if in.CalendarInvite != nil {
		inv := *in.CalendarInvite
		if inv.Title != "" || inv.StartAtMs > 0 {
			inv.Enabled = true
		}
		draft.CalendarInvite = &inv
	}
	draft.Minimized = false
	draft.BodyHTML = plainTextToSafeHTML(draft.Body)
	saved, err := outbox.SaveDraft(gctx.Session.DB, draft)
	if err != nil {
		return toolOutcome{DraftID: draft.ID}, err
	}
	m.emitDraftMailDelta(gctx, saved.AccountID)
	m.wakeDesktopWindow()
	if m.bus != nil {
		m.bus.Emit(events.McpOpenDraft, events.McpOpenDraftPayload{DraftID: saved.ID})
	}
	return toolOutcome{
		Data:    map[string]any{"opened": true, "draftId": saved.ID, "draft": saved},
		Summary: "预填并展开写信窗 · " + firstNonEmpty(truncatePreviewRunes(saved.Subject, 48), saved.ID),
		DraftID: saved.ID,
	}, nil
}
