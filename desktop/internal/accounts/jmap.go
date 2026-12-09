package accounts

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/jmap"
	"omnimail/internal/mailproto"
	"omnimail/internal/security"
)

func VaultJMAPKey(accountID string) string { return "account:" + accountID + ":jmap" }

func IsJMAPRequest(req ConnectRequest) bool {
	return req.Protocol == "jmap" || req.Provider == "fastmail" || req.Provider == "jmap"
}

func legacyIMAPPreset(preset mailproto.ProviderPreset) mailproto.ProviderPreset {
	if preset.Protocol == "jmap" {
		return mailproto.PresetByID("imap")
	}
	return preset
}

func JMAPConfig(req ConnectRequest) jmap.Config {
	endpoint := strings.TrimSpace(req.JmapSessionURL)
	if req.Provider == "fastmail" && endpoint == "" {
		endpoint = mailproto.FastmailSessionURL
	}
	mode := strOrDefault(req.AuthMode, "token")
	secret := req.Secret
	if mode == "token" {
		secret = strings.TrimSpace(secret)
	}
	return jmap.Config{
		Email: strings.TrimSpace(req.Email), Username: strings.TrimSpace(req.Username), AuthMode: mode,
		SessionURL: endpoint, Secret: secret, CertFingerprint: strings.TrimSpace(req.CertFingerprint),
	}
}

func JMAPConnectRequest(dto EmailAccountDTO) ConnectRequest {
	return ConnectRequest{
		ID: dto.ID, Protocol: dto.Protocol, Provider: dto.Provider, Email: dto.Email, AuthMode: dto.AuthMode,
		Username: dto.Username, JmapSessionURL: dto.JmapSessionURL, CertFingerprint: dto.CertFingerprint,
	}
}

func OpenJMAP(ctx context.Context, db *sql.DB, vault *security.Vault, dto EmailAccountDTO) (*jmap.Client, error) {
	if dto.Protocol != "jmap" {
		return nil, apperr.New(apperr.CodeInvalidInput, "此邮箱未使用 JMAP")
	}
	if vault == nil {
		return nil, apperr.New(apperr.CodeAuthExpired, "本地凭据盒不可用")
	}
	req := JMAPConnectRequest(dto)
	req.Secret, _ = vault.Get(VaultJMAPKey(dto.ID))
	if req.Secret == "" {
		return nil, apperr.New(apperr.CodeAuthExpired, "本地凭据盒未找到 JMAP 凭据，请重新填写")
	}
	ctx, err := ContextWithProxy(ctx, db, dto.ID)
	if err != nil {
		return nil, err
	}
	client, err := jmap.Connect(ctx, JMAPConfig(req))
	if err != nil {
		return nil, err
	}
	if err := CheckJMAPAccount(db, dto.ID, client.AccountID()); err != nil {
		client.Close()
		return nil, err
	}
	return client, nil
}

func CheckJMAPAccount(db *sql.DB, id, remoteID string) error {
	var expected string
	if err := db.QueryRow(`SELECT jmap_account_id FROM accounts WHERE id=?`, id).Scan(&expected); err != nil {
		return err
	}
	if expected != "" && expected != remoteID {
		return apperr.New(apperr.CodeInvalidInput, "JMAP 凭据指向另一邮箱，请将其作为新账户添加")
	}
	return nil
}

func CreateJMAP(db *sql.DB, vault *security.Vault, req ConnectRequest, probe jmap.ProbeResult) (EmailAccountDTO, error) {
	p, err := ResolveDraftProxy(db, vault, "", req.Proxy)
	if err != nil {
		return EmailAccountDTO{}, err
	}
	cfg := JMAPConfig(req)
	if vault == nil || !probe.OK || probe.AccountID == "" {
		return EmailAccountDTO{}, apperr.New(apperr.CodeInvalidInput, "请先完成 JMAP 连接校验")
	}
	if err := jmap.ValidateConfig(cfg); err != nil {
		return EmailAccountDTO{}, err
	}
	email := strings.ToLower(cfg.Email)
	provider := "jmap"
	if req.Provider == "fastmail" {
		provider = "fastmail"
	}
	local, _, _ := strings.Cut(email, "@")
	name := truncateRunes(strOrDefault(req.Name, local), 24)
	shortTag := truncateRunes(strOrDefault(req.ShortTag, name), 10)
	id := strOrDefault(req.ID, nextAccountID())
	mode := SendReceiveOnly
	if probe.CanSend {
		mode = SendJMAP
	}
	tx, err := db.Begin()
	if err != nil {
		return EmailAccountDTO{}, err
	}
	defer tx.Rollback()
	var present bool
	if err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM accounts WHERE LOWER(email)=?)`, email).Scan(&present); err != nil {
		return EmailAccountDTO{}, err
	}
	if present {
		return EmailAccountDTO{}, apperr.New(apperr.CodeInvalidInput, "该邮箱账户已接入当前工作空间，请勿重复添加")
	}
	_, err = tx.Exec(`INSERT INTO accounts (
		id,name,short_tag,email,username,provider,provider_label,auth_mode,sender_name,
		imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,cert_fingerprint,
		is_default,created_at,send_mode,protocol,jmap_session_url,jmap_account_id
	) VALUES (?,?,?,?,?,?,?,?,?,'',0,'','',0,'',?,(?='jmap' AND NOT EXISTS(SELECT 1 FROM accounts WHERE is_default=1)),?,?,'jmap',?,?)`,
		id, name, shortTag, email, cfg.Username, provider, mailproto.PresetByID(provider).Name, cfg.AuthMode,
		strOrDefault(req.SenderName, local), cfg.CertFingerprint, mode, time.Now().UnixMilli(), mode, cfg.SessionURL, probe.AccountID)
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
	if err := vault.Set(VaultJMAPKey(id), cfg.Secret); err != nil {
		_ = vault.DeletePrefix("account:" + id + ":")
		return EmailAccountDTO{}, err
	}
	if err := tx.Commit(); err != nil {
		_ = vault.DeletePrefix("account:" + id + ":")
		return EmailAccountDTO{}, err
	}
	return GetByID(db, vault, id)
}

func SaveJMAPConfig(db *sql.DB, vault *security.Vault, id string, cfg jmap.Config, probe jmap.ProbeResult) error {
	if vault == nil || !probe.OK || probe.AccountID == "" {
		return apperr.New(apperr.CodeInvalidInput, "请先完成 JMAP 连接校验")
	}
	if err := CheckJMAPAccount(db, id, probe.AccountID); err != nil {
		return err
	}
	mode := SendReceiveOnly
	if probe.CanSend {
		mode = SendJMAP
	}
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.Exec(`UPDATE accounts SET auth_mode=?,username=?,cert_fingerprint=?,jmap_session_url=?,
		jmap_account_id=?,jmap_identity_id='',jmap_push_state='idle',send_mode=?,is_default=CASE WHEN ?='receive-only' THEN 0 ELSE is_default END
		WHERE id=? AND protocol='jmap'`,
		cfg.AuthMode, cfg.Username, cfg.CertFingerprint, cfg.SessionURL, probe.AccountID, mode, mode, id)
	if err != nil {
		return err
	}
	key := VaultJMAPKey(id)
	old, _ := vault.Get(key)
	if err := vault.Set(key, cfg.Secret); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		if old != "" {
			_ = vault.Set(key, old)
		}
		return err
	}
	return nil
}
