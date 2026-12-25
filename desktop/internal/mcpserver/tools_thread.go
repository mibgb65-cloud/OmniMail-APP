package mcpserver

import (
	"encoding/json"
	"fmt"
	"strings"

	"omnimail/internal/ai"
	"omnimail/internal/apperr"
	"omnimail/internal/search"
)

func readableAccountIDs(g *GuardContext) ([]string, error) {
	allowed, _, err := resolveReadableAccounts(g)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(allowed))
	for _, a := range allowed {
		ids = append(ids, a.ID)
	}
	return ids, nil
}

func (m *Manager) toolGetThread(gctx *GuardContext, raw json.RawMessage) (toolOutcome, error) {
	var in struct {
		ID, ThreadID, MailID string
		ThreadIDSnake        string `json:"thread_id"`
		MailIDSnake          string `json:"mail_id"`
	}
	if json.Unmarshal(raw, &in) != nil {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "无效的会话读取参数")
	}
	targetID := firstNonEmpty(in.ID, in.ThreadID, in.MailID, in.ThreadIDSnake, in.MailIDSnake)
	if targetID == "" || !validInputText(targetID, 128) {
		return toolOutcome{}, apperr.New(apperr.CodeInvalidInput, "缺少有效的邮件或会话 ID")
	}
	allowedIDs, err := readableAccountIDs(gctx)
	if err != nil {
		return toolOutcome{}, err
	}
	detail, err := search.GetScopedThreadDetail(gctx.Session.DB, targetID, allowedIDs)
	if err != nil {
		return toolOutcome{}, err
	}
	if internalAgentRead(gctx) && gctx.InternalLease.EngineName == "omni" {
		return omniThreadPageResult(detail, raw)
	}
	hardCount, redactCount := 0, 0
	var hardReason string
	outMsgs := make([]map[string]any, 0, len(detail.Messages))
	subj := detail.Subject

	for _, tm := range detail.Messages {
		cls := classifyReadableMessage(gctx, tm.ID)
		plainBody := strings.Join(tm.BodyParagraphs, "\n\n")
		if cls.Tier == ai.SensitiveHard {
			hardCount++
			hardReason = cls.Reason
			row := map[string]any{
				"id": tm.ID, "senderName": tm.SenderName, "senderEmail": tm.SenderEmail,
				"recipients": tm.Recipients, "cc": tm.Cc, "timeText": tm.TimeText,
				"bodyText": "[SENSITIVE_BLOCKED] " + cls.Reason, "blocked": true,
			}
			if gctx.Client.Transport == TransportMCP {
				row["attachments"] = []mcpAttachmentMeta{}
			}
			outMsgs = append(outMsgs, row)
			continue
		}
		redacted := false
		if cls.Tier == ai.SensitiveSoft && !gctx.Client.AllowOTPPlaintext {
			plainBody, subj = ai.RedactOTPValues(plainBody), ai.RedactOTPValues(subj)
			redacted = true
			redactCount++
		}
		row := map[string]any{
			"id": tm.ID, "senderName": tm.SenderName, "senderEmail": tm.SenderEmail,
			"recipients": tm.Recipients, "cc": tm.Cc, "timeText": tm.TimeText,
			"bodyText": plainBody, "redacted": redacted,
		}
		if gctx.Client.Transport == TransportMCP {
			row["attachments"] = queryAttachmentMimeMeta(gctx.Session.DB, tm.ID)
		}
		outMsgs = append(outMsgs, row)
	}

	if len(outMsgs) > 0 && hardCount == len(outMsgs) {
		summary := firstNonEmpty(hardReason, "命中高危钓鱼、垃圾邮件箱或私钥保护规则")
		return toolOutcome{Summary: summary}, apperr.New(apperr.CodeMcpSensitiveBlocked, hardReason)
	}
	auditState, summary := AuditAllowed, "读取邮件对话"
	if hardCount > 0 {
		subj = "[SENSITIVE_BLOCKED]"
		auditState, summary = AuditBlockedSensitive, fmt.Sprintf("%s · 对话内 %d 封敏感邮件已拦截", summary, hardCount)
	} else if redactCount > 0 {
		auditState, summary = AuditRedacted, summary+" · 已自动隐藏验证码"
	}
	return toolOutcome{
		Data: map[string]any{
			"id": detail.ID, "threadId": detail.ThreadID, "accountId": detail.AccountID,
			"folder": detail.Folder, "subject": subj, "messages": outMsgs,
		},
		Summary: summary, AuditState: auditState,
	}, nil
}
