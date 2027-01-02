package accounts

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/security"
)

const (
	ProviderLocalArchive = "local-archive"
	ProtocolLocal        = "local"
	AuthModeLocal        = "local"
)

// IsLocalArchive 判断账户是否为仅用于本地归档导入的离线账户。
func IsLocalArchive(dto EmailAccountDTO) bool {
	return strings.EqualFold(strings.TrimSpace(dto.Protocol), ProtocolLocal) ||
		strings.EqualFold(strings.TrimSpace(dto.Provider), ProviderLocalArchive)
}

// IsLocalArchiveByID 按账户 ID 查询是否为纯本地归档账户。
func IsLocalArchiveByID(db *sql.DB, accountID string) bool {
	if db == nil || strings.TrimSpace(accountID) == "" {
		return false
	}
	var protocol, provider string
	if err := db.QueryRow(`SELECT protocol, provider FROM accounts WHERE id=?`, strings.TrimSpace(accountID)).
		Scan(&protocol, &provider); err != nil {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(protocol), ProtocolLocal) ||
		strings.EqualFold(strings.TrimSpace(provider), ProviderLocalArchive)
}

type CreateLocalArchiveRequest struct {
	Name  string `json:"name"`
	Email string `json:"email,omitempty"`
}

// CreateLocalArchive 创建纯本地离线归档账户，不连接远端服务器、不支持发信。
func CreateLocalArchive(db *sql.DB, vault *security.Vault, req CreateLocalArchiveRequest) (EmailAccountDTO, error) {
	name := truncateRunes(strings.TrimSpace(req.Name), 24)
	if name == "" {
		return EmailAccountDTO{}, apperr.New(apperr.CodeInvalidInput, "请输入本地归档账户名称")
	}
	id := nextAccountID()
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if email == "" {
		email = fmt.Sprintf("%s@archive.local", id)
	} else if !strings.Contains(email, "@") || len(email) > 160 {
		return EmailAccountDTO{}, apperr.New(apperr.CodeInvalidInput, "归档邮箱标识格式无效，请填写邮箱地址或留空自动生成")
	}
	var dupCount int
	if err := db.QueryRow(`SELECT COUNT(1) FROM accounts WHERE LOWER(email) = ?`, email).Scan(&dupCount); err == nil && dupCount > 0 {
		return EmailAccountDTO{}, apperr.New(apperr.CodeInvalidInput, "该邮箱标识已存在于当前工作空间，请更换或留空自动生成")
	}

	if err := insertLocalArchive(db, id, name, email); err != nil {
		return EmailAccountDTO{}, err
	}
	return GetByID(db, vault, id)
}

// EnsureImportArchive 在首次写入可用邮件的事务中创建归档。保留真实地址供日后连接邮箱。
func EnsureImportArchive(tx *sql.Tx, id, name string) error {
	var local bool
	err := tx.QueryRow(`SELECT protocol='local' AND provider='local-archive' FROM accounts WHERE id=?`, id).Scan(&local)
	if err == nil && local {
		return nil
	}
	if err != sql.ErrNoRows || !strings.HasPrefix(id, "acc-import-") || name == "" {
		return apperr.New(apperr.CodeInvalidInput, "归档目标已变化")
	}
	return insertLocalArchive(tx, id, truncateRunes(name, 24), id+"@omnimail.invalid")
}

func insertLocalArchive(db interface {
	Exec(string, ...any) (sql.Result, error)
}, id, name, email string) error {
	shortTag := truncateRunes(name, 10)
	nowMs := time.Now().UnixMilli()
	_, err := db.Exec(`INSERT INTO accounts (
		id, name, short_tag, email, username, provider, provider_label, auth_mode,
		status, last_synced_at, sender_name, imap_host, imap_port, imap_security,
		smtp_host, smtp_port, smtp_security, cert_fingerprint, imap_idle,
		offline_window_days, is_default, created_at, send_mode, protocol
	) VALUES (?, ?, ?, ?, '', ?, '本地归档', ?, 'connected', ?, ?, '', 0, 'NONE', '', 0, 'NONE', '', 0, 0, 0, ?, ?, ?)`,
		id, name, shortTag, email, ProviderLocalArchive, AuthModeLocal,
		nowMs, name, nowMs, SendReceiveOnly, ProtocolLocal)
	return err
}
