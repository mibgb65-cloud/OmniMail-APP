package accounts

import (
	"database/sql"
	"math"

	"omnimail/internal/apperr"
	"omnimail/internal/oauth"
	"omnimail/internal/security"
)

const accountBaseSelectSQL = `
	SELECT a.id, a.name, a.short_tag, a.email, a.username, a.provider, a.provider_label,
	       a.auth_mode, a.status, a.last_error, a.last_synced_at, a.sender_name, a.reply_to,
	       a.signature, a.signature_html, a.imap_host, a.imap_port, a.imap_security, a.smtp_host, a.smtp_port,
	       a.smtp_security, a.cert_fingerprint, a.imap_idle, a.offline_window_days, a.is_default, a.send_mode,
	       a.protocol, COALESCE(p.mode, 'inherit'), COALESCE(p.protocol, ''), COALESCE(p.address, ''),
	       a.jmap_session_url, a.jmap_push_state, a.jmap_email_state
	FROM accounts a
	LEFT JOIN account_proxies p ON p.account_id = a.id`

type accountRowScanner interface {
	Scan(dest ...any) error
}

type accountStorageStats struct {
	unreadCount   int
	indexedEmails int
	msgBytes      int64
	attBytes      int64
}

func scanAccountBaseRow(scanner accountRowScanner, vault *security.Vault) (EmailAccountDTO, error) {
	var item EmailAccountDTO
	var idleInt, defInt int
	if err := scanner.Scan(
		&item.ID, &item.Name, &item.ShortTag, &item.Email, &item.Username,
		&item.Provider, &item.ProviderLabel, &item.AuthMode, &item.Status, &item.LastError,
		&item.LastSyncedUnixMs, &item.SenderName, &item.ReplyTo, &item.Signature, &item.SignatureHTML,
		&item.Imap.Host, &item.Imap.Port, &item.Imap.Security,
		&item.Smtp.Host, &item.Smtp.Port, &item.Smtp.Security,
		&item.CertFingerprint, &idleInt, &item.OfflineWindowDays, &defInt, &item.SendMode,
		&item.Protocol, &item.ProxyMode, &item.ProxyProtocol, &item.ProxyAddress,
		&item.JmapSessionURL, &item.JmapPushState, &item.JmapEmailState,
	); err != nil {
		return EmailAccountDTO{}, err
	}
	item.ImapIdle = idleInt != 0
	item.IsDefault = defInt != 0
	if item.Status == "connected" {
		item.LastError = ""
	}
	if IsLocalArchive(item) {
		item.LastSyncedAt = "本地归档"
		item.HasCredential = true
		return item, nil
	}
	item.LastSyncedAt = FormatRelativeSyncTime(item.LastSyncedUnixMs)
	if vault != nil {
		if item.Protocol == "jmap" {
			_, item.HasCredential = vault.Get(VaultJMAPKey(item.ID))
		} else if item.AuthMode == "oauth" {
			_, item.HasCredential = vault.Get(oauth.VaultOAuthKey(item.ID))
		} else {
			_, item.HasCredential = vault.Get(VaultImapPassKey(item.ID))
		}
	}
	return item, nil
}

func applyAccountStats(item *EmailAccountDTO, st accountStorageStats) {
	item.UnreadCount = st.unreadCount
	item.IndexedEmails = st.indexedEmails
	item.StorageMb = math.Round((float64(st.msgBytes)/(1024*1024))*10) / 10
	item.AttachmentCacheMb = math.Round((float64(st.attBytes)/(1024*1024))*10) / 10
}

// loadAccountStatsMap 通过覆盖索引 idx_msg_acc_size_cover 与 idx_att_msg_ready_size 一次性聚合各账户邮件数与占用，零正文溢出页穿透。
func loadAccountStatsMap(db *sql.DB, accountID string) (map[string]accountStorageStats, error) {
	stats := make(map[string]accountStorageStats)
	msgSQL := `
		SELECT m.account_id,
		       COALESCE(SUM(CASE WHEN m.folder = 'inbox' AND m.is_unread = 1 THEN 1 ELSE 0 END), 0),
		       COUNT(1),
		       COALESCE(SUM(m.size_bytes), 0)
		FROM messages m`
	var args []any
	if accountID != "" {
		msgSQL += ` WHERE m.account_id = ?`
		args = append(args, accountID)
	}
	msgSQL += ` GROUP BY m.account_id`

	rows, err := db.Query(msgSQL, args...)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id string
		var st accountStorageStats
		if err := rows.Scan(&id, &st.unreadCount, &st.indexedEmails, &st.msgBytes); err != nil {
			rows.Close()
			return nil, err
		}
		stats[id] = st
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	attSQL := `
		SELECT m.account_id, COALESCE(SUM(att.size_bytes), 0)
		FROM attachments att
		JOIN messages m ON m.id = att.message_id
		WHERE att.status = 'ready'`
	if accountID != "" {
		attSQL += ` AND m.account_id = ?`
	}
	attSQL += ` GROUP BY m.account_id`

	attRows, err := db.Query(attSQL, args...)
	if err != nil {
		return nil, err
	}
	defer attRows.Close()
	for attRows.Next() {
		var id string
		var attBytes int64
		if err := attRows.Scan(&id, &attBytes); err != nil {
			return nil, err
		}
		st := stats[id]
		st.attBytes = attBytes
		stats[id] = st
	}
	return stats, attRows.Err()
}

func querySingleAccount(db *sql.DB, vault *security.Vault, accountID string) (EmailAccountDTO, error) {
	row := db.QueryRow(accountBaseSelectSQL+` WHERE a.id = ? LIMIT 1`, accountID)
	item, err := scanAccountBaseRow(row, vault)
	if err == sql.ErrNoRows {
		return EmailAccountDTO{}, apperr.New(apperr.CodeNotFound, "未找到指定的邮箱账户")
	}
	if err != nil {
		return EmailAccountDTO{}, err
	}
	return item, nil
}
