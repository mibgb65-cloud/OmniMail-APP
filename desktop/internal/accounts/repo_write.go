package accounts

import (
	"database/sql"
	"strings"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/mailproto"
	"omnimail/internal/security"
)

func Create(db *sql.DB, vault *security.Vault, req ConnectRequest) (EmailAccountDTO, error) {
	return createAccount(db, vault, req, SendSMTP)
}

func createAccount(db *sql.DB, vault *security.Vault, req ConnectRequest, sendMode SendMode) (EmailAccountDTO, error) {
	p, err := ResolveDraftProxy(db, vault, "", req.Proxy)
	if err != nil {
		return EmailAccountDTO{}, err
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if !strings.Contains(email, "@") || len(email) > 160 {
		return EmailAccountDTO{}, apperr.New(apperr.CodeInvalidInput, "请输入有效的完整邮箱地址")
	}
	var dupCount int
	if err := db.QueryRow(`SELECT COUNT(1) FROM accounts WHERE LOWER(email) = ?`, email).Scan(&dupCount); err == nil && dupCount > 0 {
		return EmailAccountDTO{}, apperr.New(apperr.CodeInvalidInput, "该邮箱账户已接入当前工作空间，请勿重复添加")
	}
	preset := mailproto.PresetByID(req.Provider)
	if req.Provider == "" {
		preset = mailproto.ResolveProviderForProxy(email, p)
	}
	preset = legacyIMAPPreset(preset)
	defaultSmtpHost := preset.DefaultSmtpHost
	if preset.ID == "outlook" {
		defaultSmtpHost = mailproto.ResolveOutlookSMTPHost(email)
	}
	imapHost := strOrDefault(req.ImapHost, preset.DefaultImapHost)
	imapPort := intOrDefault(req.ImapPort, preset.DefaultImapPort)
	imapSec := strOrDefault(req.ImapSecurity, preset.DefaultImapSecurity)
	smtpHost := strOrDefault(req.SmtpHost, defaultSmtpHost)
	smtpPort := intOrDefault(req.SmtpPort, preset.DefaultSmtpPort)
	smtpSec := strOrDefault(req.SmtpSecurity, preset.DefaultSmtpSecurity)
	authMode := strOrDefault(req.AuthMode, preset.AuthMode)
	id := strOrDefault(req.ID, nextAccountID())
	localPart := email[:strings.IndexByte(email, '@')]
	concise := ConciseProviderName(preset.ID, email)
	name := truncateRunes(strOrDefault(req.Name, concise), 24)
	shortTag := truncateRunes(strOrDefault(req.ShortTag, name), 10)
	senderName := strOrDefault(req.SenderName, localPart)

	var existingCount int
	_ = db.QueryRow(`SELECT COUNT(1) FROM accounts`).Scan(&existingCount)
	isDef := 0
	if existingCount == 0 && sendMode != SendReceiveOnly {
		isDef = 1
	}

	tx, err := db.Begin()
	if err != nil {
		return EmailAccountDTO{}, err
	}
	defer tx.Rollback()
	_, err = tx.Exec(`INSERT INTO accounts (
		id, name, short_tag, email, username, provider, provider_label, auth_mode,
		status, sender_name, imap_host, imap_port, imap_security, smtp_host, smtp_port,
		smtp_security, cert_fingerprint, imap_idle, offline_window_days, is_default, created_at, send_mode
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, 'connected', ?, ?, ?, ?, ?, ?, ?, ?, 1, 90, ?, ?, ?)`,
		id, name, shortTag, email, strings.TrimSpace(req.Username), preset.ID, preset.Name, authMode, senderName,
		imapHost, imapPort, imapSec, smtpHost, smtpPort, smtpSec, strings.TrimSpace(req.CertFingerprint), isDef, time.Now().UnixMilli(), sendMode)
	if err != nil {
		return EmailAccountDTO{}, err
	}
	if p.HasOverride() {
		if err := SaveProxyRow(tx, id, p); err != nil {
			return EmailAccountDTO{}, err
		}
		if err := SyncProxyVault(vault, id, p); err != nil {
			return EmailAccountDTO{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		if vault != nil {
			_ = vault.DeletePrefix("account:" + id + ":")
		}
		return EmailAccountDTO{}, err
	}

	if authMode != "oauth" && strings.TrimSpace(req.Secret) != "" && vault != nil {
		normSecret := mailproto.NormalizeAccountSecret(preset.ID, email, req.Secret)
		if err := vault.Set(VaultImapPassKey(id), normSecret); err != nil {
			_ = vault.DeletePrefix("account:" + id + ":")
			_, _ = db.Exec(`DELETE FROM accounts WHERE id = ?`, id)
			return EmailAccountDTO{}, err
		}
		_ = vault.Set(VaultSmtpPassKey(id), normSecret)
	}
	return GetByID(db, vault, id)
}

func Update(db *sql.DB, vault *security.Vault, req UpdateRequest) (EmailAccountDTO, error) {
	cur, err := GetByID(db, vault, req.ID)
	if err != nil {
		return EmailAccountDTO{}, err
	}
	if req.Name != nil && strings.TrimSpace(*req.Name) != "" {
		cur.Name = truncateRunes(strings.TrimSpace(*req.Name), 24)
		if req.ShortTag == nil || strings.TrimSpace(*req.ShortTag) == "" {
			cur.ShortTag = truncateRunes(cur.Name, 10)
		}
	}
	if req.ShortTag != nil && strings.TrimSpace(*req.ShortTag) != "" {
		cur.ShortTag = truncateRunes(strings.TrimSpace(*req.ShortTag), 10)
	}
	if req.SenderName != nil {
		cur.SenderName = strings.TrimSpace(*req.SenderName)
	}
	if req.ReplyTo != nil {
		cur.ReplyTo = strings.TrimSpace(*req.ReplyTo)
	}
	applySignatureUpdate(&cur, req)
	if req.Imap != nil {
		cur.Imap = *req.Imap
	}
	if req.Smtp != nil {
		cur.Smtp = *req.Smtp
	}
	if req.CertFingerprint != nil {
		cur.CertFingerprint = strings.TrimSpace(*req.CertFingerprint)
	}
	if req.ImapIdle != nil {
		cur.ImapIdle = *req.ImapIdle
	}
	if req.OfflineWindowDays != nil && (*req.OfflineWindowDays == 0 || *req.OfflineWindowDays == 30 || *req.OfflineWindowDays == 90 || *req.OfflineWindowDays == 180 || *req.OfflineWindowDays == 365) {
		cur.OfflineWindowDays = *req.OfflineWindowDays
	}

	idleInt := 0
	if cur.ImapIdle {
		idleInt = 1
	}
	_, err = db.Exec(`UPDATE accounts SET name=?, short_tag=?, sender_name=?, reply_to=?, signature=?, signature_html=?,
		imap_host=?, imap_port=?, imap_security=?, smtp_host=?, smtp_port=?, smtp_security=?,
		cert_fingerprint=?, imap_idle=?, offline_window_days=? WHERE id=?`,
		cur.Name, cur.ShortTag, cur.SenderName, cur.ReplyTo, cur.Signature, cur.SignatureHTML,
		cur.Imap.Host, cur.Imap.Port, cur.Imap.Security, cur.Smtp.Host, cur.Smtp.Port, cur.Smtp.Security,
		cur.CertFingerprint, idleInt, cur.OfflineWindowDays, cur.ID)
	if err != nil {
		return EmailAccountDTO{}, err
	}
	if strings.TrimSpace(req.Secret) != "" && vault != nil {
		norm := mailproto.NormalizeAccountSecret(cur.Provider, cur.Email, req.Secret)
		_ = vault.Set(VaultImapPassKey(cur.ID), norm)
		_ = vault.Set(VaultSmtpPassKey(cur.ID), norm)
	}
	if req.IsDefault != nil && *req.IsDefault {
		_ = SetDefault(db, cur.ID)
	}
	return GetByID(db, vault, cur.ID)
}

func SetDefault(db *sql.DB, accountID string) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE accounts SET is_default = 0`); err != nil {
		_ = tx.Rollback()
		return err
	}
	res, err := tx.Exec(`UPDATE accounts SET is_default = 1 WHERE id = ? AND send_mode <> 'receive-only'`, accountID)
	if err != nil {
		_ = tx.Rollback()
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		_ = tx.Rollback()
		return apperr.New(apperr.CodeNotFound, "未找到指定的邮箱账户")
	}
	return tx.Commit()
}

func Remove(db *sql.DB, vault *security.Vault, accountID string) error {
	if vault != nil {
		_ = vault.DeletePrefix("account:" + accountID + ":")
	}
	_, _ = db.Exec(`DELETE FROM messages_fts WHERE message_id IN (SELECT id FROM messages WHERE account_id = ?)`, accountID)
	_, _ = db.Exec(`DELETE FROM draft_inline_images WHERE draft_id IN (SELECT id FROM drafts WHERE account_id = ?)`, accountID)
	_, _ = db.Exec(`DELETE FROM drafts WHERE account_id = ?`, accountID)
	_, err := db.Exec(`DELETE FROM accounts WHERE id = ?`, accountID)
	return err
}
