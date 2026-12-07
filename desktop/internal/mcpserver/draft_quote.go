package mcpserver

import (
	"database/sql"

	"omnimail/internal/accounts"
	"omnimail/internal/ai"
	"omnimail/internal/apperr"
)

func checkDraftQuote(gctx *GuardContext, allowed map[string]accounts.EmailAccountDTO, replyID string) error {
	// 草稿接口会返回并保存原文引用，不能绕过邮件正文权限或敏感守卫。
	if !clientHasScope(gctx.Client, ScopeReadBody) {
		return apperr.New(apperr.CodeMcpForbidden, "引用原邮件需要正文读取权限")
	}
	if replyID == "" || !validInputText(replyID, 128) {
		return apperr.New(apperr.CodeInvalidInput, "缺少有效的原邮件 ID")
	}
	var accountID string
	err := gctx.Session.DB.QueryRow(`SELECT account_id FROM messages WHERE id=?`, replyID).Scan(&accountID)
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	if _, ok := allowed[accountID]; !ok {
		return apperr.New(apperr.CodeNotFound, "未找到可访问的原邮件")
	}
	cls := classifyMessageByID(gctx.Session.DB, replyID)
	if cls.Tier == ai.SensitiveHard || (cls.Tier == ai.SensitiveSoft && !gctx.Client.AllowOTPPlaintext) {
		return apperr.New(apperr.CodeMcpSensitiveBlocked, "敏感邮件不能通过草稿引用原文")
	}
	return nil
}
