package enterprise

import (
	"context"
	"database/sql"
)

// 仅允许 263 预设及手工配置到 263 收件服务器的密码型 IMAP 邮箱。
const eligibleMailbox = `protocol='imap' AND provider IN ('mail263','imap')
 AND auth_mode IN ('app-password','authcode','basic','imap','password')
 AND lower(rtrim(trim(imap_host),'.')) IN ('imap.263.net','imap.263xmail.com')`

type Mailbox struct {
	ID        string
	Email     string
	CreatedAt int64
	Revision  int64
	UpdatedAt int64
}

func LookupMailbox(ctx context.Context, db *sql.DB, id string) (Mailbox, error) {
	var m Mailbox
	err := db.QueryRowContext(ctx, `SELECT a.id,lower(trim(a.email)),a.created_at,coalesce(d.revision,0),coalesce(d.updated_at,0)
 FROM accounts a LEFT JOIN enterprise_directory d ON d.account_id=a.id WHERE a.id=? AND `+eligibleMailbox, id).
		Scan(&m.ID, &m.Email, &m.CreatedAt, &m.Revision, &m.UpdatedAt)
	if err != nil || !validEmail(m.Email) {
		return Mailbox{}, ErrAccount
	}
	return m, nil
}

func MailboxIDs(ctx context.Context, db *sql.DB) ([]string, error) {
	rows, err := db.QueryContext(ctx, `SELECT id FROM accounts WHERE `+eligibleMailbox+` ORDER BY is_default DESC,created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
