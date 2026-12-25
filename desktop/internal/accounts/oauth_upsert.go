package accounts

import (
	"database/sql"
	"errors"
	"strings"

	"omnimail/internal/apperr"
	"omnimail/internal/mailproto"
	"omnimail/internal/security"
)

// FindByEmail 按不区分大小写的邮箱地址查询本地已接入账户。
func FindByEmail(db *sql.DB, vault *security.Vault, rawEmail string) (EmailAccountDTO, bool, error) {
	norm := strings.ToLower(strings.TrimSpace(rawEmail))
	if norm == "" {
		return EmailAccountDTO{}, false, nil
	}
	var id string
	err := db.QueryRow(`SELECT id FROM accounts WHERE LOWER(email) = ? LIMIT 1`, norm).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return EmailAccountDTO{}, false, nil
	}
	if err != nil {
		return EmailAccountDTO{}, false, err
	}
	if vault == nil {
		return EmailAccountDTO{ID: id, Email: norm}, true, nil
	}
	dto, getErr := GetByID(db, vault, id)
	if getErr != nil {
		return EmailAccountDTO{}, false, getErr
	}
	return dto, true, nil
}

// UpsertOAuthAccount 在 OAuth 浏览器授权通过后新建账户，或原地刷新已存在（如 auth-expired）账户的协议端点与状态。
func UpsertOAuthAccount(db *sql.DB, vault *security.Vault, req ConnectRequest, sendMode SendMode) (EmailAccountDTO, bool, error) {
	allowed := sendMode == SendSMTP ||
		(req.Provider == "outlook" && (sendMode == SendGraph || sendMode == SendReceiveOnly)) ||
		(req.Provider == "gmail" && sendMode == SendGmailAPI)
	if !allowed {
		return EmailAccountDTO{}, false, apperr.New(apperr.CodeInvalidInput, "该邮箱不支持此发件模式")
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if !strings.Contains(email, "@") || len(email) > 160 {
		return EmailAccountDTO{}, false, apperr.New(apperr.CodeInvalidInput, "请输入有效的完整邮箱地址")
	}
	existing, exists, err := FindByEmail(db, vault, email)
	if err != nil {
		return EmailAccountDTO{}, false, err
	}
	if !exists {
		req.AuthMode = "oauth"
		created, createErr := createAccount(db, vault, req, sendMode)
		return created, false, createErr
	}

	p, err := ResolveDraftProxy(db, vault, existing.ID, req.Proxy)
	if err != nil {
		return EmailAccountDTO{}, true, err
	}
	preset := mailproto.PresetByID(req.Provider)
	if req.Provider == "" {
		preset = mailproto.ResolveProviderForProxy(email, p)
	}
	if existing.Provider != "" && existing.Provider != preset.ID {
		return EmailAccountDTO{}, true, apperr.New(
			apperr.CodeInvalidInput,
			"邮箱地址 "+email+" 已作为“"+existing.ProviderLabel+"”添加；若你登录的是绑定第三方邮箱的微软个人账号，请前往 account.live.com/names/manage 添加 @outlook.com 别名并设为主要别名后重试",
		)
	}
	defaultSmtp := preset.DefaultSmtpHost
	if preset.ID == "outlook" {
		defaultSmtp = mailproto.ResolveOutlookSMTPHost(email)
	}
	imapHost := strOrDefault(req.ImapHost, preset.DefaultImapHost)
	imapPort := intOrDefault(req.ImapPort, preset.DefaultImapPort)
	imapSec := strOrDefault(req.ImapSecurity, preset.DefaultImapSecurity)
	smtpHost := strOrDefault(req.SmtpHost, defaultSmtp)
	smtpPort := intOrDefault(req.SmtpPort, preset.DefaultSmtpPort)
	smtpSec := strOrDefault(req.SmtpSecurity, preset.DefaultSmtpSecurity)

	senderName := existing.SenderName
	if strings.TrimSpace(senderName) == "" {
		localPart := email[:strings.IndexByte(email, '@')]
		senderName = strOrDefault(req.SenderName, localPart)
	}

	_, updErr := db.Exec(`
		UPDATE accounts SET
			provider = ?, provider_label = ?, auth_mode = 'oauth',
			status = 'connected', last_error = '', sender_name = ?,
			imap_host = ?, imap_port = ?, imap_security = ?,
			smtp_host = ?, smtp_port = ?, smtp_security = ?, send_mode = ?
		WHERE id = ?
	`,
		preset.ID, preset.Name, senderName,
		imapHost, imapPort, imapSec,
		smtpHost, smtpPort, smtpSec, sendMode,
		existing.ID,
	)
	if updErr != nil {
		return EmailAccountDTO{}, true, updErr
	}
	if req.Proxy != nil {
		if err := UpdateProxyWithVault(db, vault, existing.ID, p); err != nil {
			return EmailAccountDTO{}, true, err
		}
	}
	updated, getErr := GetByID(db, vault, existing.ID)
	return updated, true, getErr
}
