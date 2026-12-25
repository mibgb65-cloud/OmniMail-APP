package mcpserver

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"

	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/mailfolders"
)

func (m *Manager) toolConfigureAutoReply(gctx *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	var in struct {
		Enabled                   *bool   `json:"enabled"`
		AccountID                 *string `json:"accountId"`
		StartTime                 *string `json:"startTime"`
		EndTime                   *string `json:"endTime"`
		ContactsAndSameDomainOnly *bool   `json:"contactsAndSameDomainOnly"`
		LimitOncePer4Days         *bool   `json:"limitOncePer4Days"`
		Subject                   *string `json:"subject"`
		Body                      *string `json:"body"`
	}
	if err := decodeStrictJSON(raw, &in, "休假自动回复参数无效"); err != nil {
		return toolOutcome{}, err
	}
	if in.Enabled == nil && in.AccountID == nil && in.StartTime == nil && in.EndTime == nil &&
		in.ContactsAndSameDomainOnly == nil && in.LimitOncePer4Days == nil && in.Subject == nil && in.Body == nil {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "请至少提供一项自动回复设置字段")
	}
	cur := config.LoadProfileSettings(gctx.Session.ProfileDir).AutoReply
	if in.Enabled != nil {
		cur.Enabled = *in.Enabled
	}
	if in.AccountID != nil {
		acc := strings.TrimSpace(*in.AccountID)
		if acc == "" {
			acc = "all"
		}
		if acc != "all" {
			_, allowedMap, err := resolveAllowedRegularAccounts(gctx)
			if err != nil {
				return toolOutcome{}, err
			}
			if _, ok := allowedMap[acc]; !ok {
				return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "accountId 须为 all 或当前工作空间内的有效常规邮箱 ID")
			}
		}
		cur.AccountID = acc
	}
	if in.StartTime != nil {
		if _, err := parseTimeOrUnixMs(0, *in.StartTime); err != nil {
			return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "startTime 格式无效，请使用 YYYY-MM-DD 或 RFC3339")
		}
		cur.StartTime = strings.TrimSpace(*in.StartTime)
	}
	if in.EndTime != nil {
		if _, err := parseTimeOrUnixMs(0, *in.EndTime); err != nil {
			return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "endTime 格式无效，请使用 YYYY-MM-DD 或 RFC3339")
		}
		cur.EndTime = strings.TrimSpace(*in.EndTime)
	}
	if cur.StartTime != "" && cur.EndTime != "" {
		sMs, sErr := parseTimeOrUnixMs(0, cur.StartTime)
		eMs, eErr := parseTimeOrUnixMs(0, cur.EndTime)
		if sErr == nil && eErr == nil && eMs < sMs {
			return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "结束时间不能早于开始时间")
		}
	}
	if in.ContactsAndSameDomainOnly != nil {
		cur.ContactsAndSameDomainOnly = *in.ContactsAndSameDomainOnly
	}
	if in.LimitOncePer4Days != nil {
		cur.LimitOncePer4Days = *in.LimitOncePer4Days
	}
	if in.Subject != nil {
		if !validInputText(*in.Subject, 400) {
			return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "自动回复主题过长或包含无效字符")
		}
		cur.Subject = strings.TrimSpace(*in.Subject)
	}
	if in.Body != nil {
		if !utf8.ValidString(*in.Body) || len(*in.Body) > 20000 {
			return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "自动回复正文过长或编码无效")
		}
		cur.Body = *in.Body
	}
	if cur.Enabled && strings.TrimSpace(cur.Body) == "" {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "开启休假自动回复前必须填写正文内容（body）")
	}
	updated, err := m.profMgr.UpdateSessionSettings(gctx.Session, config.AppSettingsPatch{AutoReply: &cur})
	if err != nil {
		return toolOutcome{}, err
	}
	stateText := "已关闭"
	if updated.AutoReply.Enabled {
		stateText = "已开启"
	}
	return toolOutcome{Data: map[string]any{"autoReply": updated.AutoReply}, Summary: "更新休假自动回复 · " + stateText}, nil
}

func (m *Manager) toolConfigureSmartFiling(gctx *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	var in struct {
		AccountID   string `json:"accountId"`
		Incoming    *bool  `json:"incoming"`
		Outgoing    *bool  `json:"outgoing"`
		PreviewOnly bool   `json:"previewOnly"`
	}
	if err := decodeStrictJSON(raw, &in, "智能归类设置参数无效"); err != nil {
		return toolOutcome{}, err
	}
	accID := strings.TrimSpace(in.AccountID)
	if accID == "" || !validInputText(accID, 128) {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "请提供有效的 IMAP 邮箱 accountId")
	}
	_, allowedMap, err := resolveAllowedRegularAccounts(gctx)
	if err != nil {
		return toolOutcome{}, err
	}
	acc, ok := allowedMap[accID]
	if !ok {
		return toolOutcome{}, apperr.New(apperr.CodeMcpForbidden, "指定邮箱不在授权范围内")
	}
	if strings.ToLower(strings.TrimSpace(acc.Protocol)) != "imap" {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "收发智能归类仅支持 IMAP 协议邮箱")
	}
	if in.PreviewOnly {
		examples, err := mailfolders.Preview(gctx.context(), gctx.Session.DB, accID)
		if err != nil {
			return toolOutcome{}, err
		}
		return toolOutcome{
			Data:    map[string]any{"previewOnly": true, "accountId": accID, "examples": examples, "count": len(examples)},
			Summary: fmt.Sprintf("预览智能归类 · 匹配 %d 封", len(examples)),
		}, nil
	}
	if in.Incoming == nil && in.Outgoing == nil {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "请提供 incoming 或 outgoing 开关，或设置 previewOnly=true")
	}
	var curIn, curOut bool
	_ = gctx.Session.DB.QueryRow(`SELECT incoming, outgoing FROM smart_filing WHERE account_id = ?`, accID).Scan(&curIn, &curOut)
	if in.Incoming != nil {
		curIn = *in.Incoming
	}
	if in.Outgoing != nil {
		curOut = *in.Outgoing
	}
	if err := mailfolders.Configure(gctx.context(), gctx.Session.DB, accID, curIn, curOut); err != nil {
		return toolOutcome{}, err
	}
	return toolOutcome{
		Data:    map[string]any{"previewOnly": false, "accountId": accID, "incoming": curIn, "outgoing": curOut},
		Summary: fmt.Sprintf("更新智能归类 · 收信=%t 发信=%t", curIn, curOut),
	}, nil
}

func (m *Manager) toolUpdateBusinessPreferences(gctx *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	var in struct {
		DefaultSendAccountID       *string `json:"defaultSendAccountId"`
		LockReplyToOriginalAccount *bool   `json:"lockReplyToOriginalAccount"`
		UndoSendSeconds            *int    `json:"undoSendSeconds"`
		AutoAppendSignature        *bool   `json:"autoAppendSignature"`
		SyncIntervalMinutes        *int    `json:"syncIntervalMinutes"`
		OfflineRetentionDays       *int    `json:"offlineRetentionDays"`
		ImapIdle                   *bool   `json:"imapIdle"`
		CalendarReminders          *bool   `json:"calendarReminders"`
		CalendarCountdown          *bool   `json:"calendarCountdown"`
		ShowDesktopNotifications   *bool   `json:"showDesktopNotifications"`
		ThreadOrder                *string `json:"threadOrder"`
		ComposeDisplayMode         *string `json:"composeDisplayMode"`
		SpamTrashPosition          *string `json:"spamTrashPosition"`
		MailListStyle              *string `json:"mailListStyle"`
		AiPersonalMemory           *string `json:"aiPersonalMemory"`
		OmniMemory                 *bool   `json:"omniMemory"`
		AiAutoSummarizeOnOpen      *bool   `json:"aiAutoSummarizeOnOpen"`
	}
	if err := decodeStrictJSON(raw, &in, "常用设置参数无效"); err != nil {
		return toolOutcome{}, err
	}
	patch, changed, err := buildSafePreferencesPatch(gctx, in.DefaultSendAccountID, in.LockReplyToOriginalAccount,
		in.UndoSendSeconds, in.AutoAppendSignature, in.SyncIntervalMinutes, in.OfflineRetentionDays, in.ImapIdle,
		in.CalendarReminders, in.CalendarCountdown, in.ShowDesktopNotifications, in.ThreadOrder,
		in.ComposeDisplayMode, in.SpamTrashPosition, in.MailListStyle, in.AiPersonalMemory, in.OmniMemory, in.AiAutoSummarizeOnOpen)
	if err != nil {
		return toolOutcome{}, err
	}
	if len(changed) == 0 {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "请至少传入一项需要修改的设置")
	}
	updated, err := m.profMgr.UpdateSessionSettings(gctx.Session, patch)
	if err != nil {
		return toolOutcome{}, err
	}
	return toolOutcome{
		Data:    map[string]any{"updatedFields": changed, "preferences": workspacePreferencesSnapshot(updated)},
		Summary: "更新常用设置 · " + strings.Join(changed, ", "),
	}, nil
}
