package syncer

import (
	"context"
	"database/sql"
	"time"

	"omnimail/internal/mailfolders"
)

type mailboxWriter interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

// 只登记已核对的目录版本，不能覆盖常规收信的进度或复用失效的 UID。
func rememberImportMailbox(ctx context.Context, db mailboxWriter, account string, f pstFolder, validity uint32) (bool, error) {
	box := account + ":" + f.remote
	res, err := db.ExecContext(ctx, `INSERT INTO remote_mailboxes(id,account_id,remote_name,local_folder,uid_validity,updated_at)
 VALUES(?,?,?,?,?,?) ON CONFLICT(id) DO UPDATE SET uid_validity=excluded.uid_validity
 WHERE remote_mailboxes.uid_validity IN (0,excluded.uid_validity) AND remote_mailboxes.account_id=excluded.account_id
 AND remote_mailboxes.remote_name=excluded.remote_name AND remote_mailboxes.local_folder=excluded.local_folder`, box, account, f.remote, f.cloud, validity, time.Now().UnixMilli())
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n == 1, err
}

// Bind 与补齐正文、附件在同一写事务中执行。已经整理到别处的副本只更新内容，保留本机位置。
func (o *ImportOriginal) Bind(tx *sql.Tx, id string) error {
	owner := o.owner
	account := owner.id
	if account == "" || o.validity == 0 || o.uid == 0 {
		return errImportChanged
	}
	var folder, source string
	err := tx.QueryRow(`SELECT m.folder,p.folder_id FROM messages m JOIN accounts a ON a.id=m.account_id
 JOIN pst_messages p ON p.message_id=m.id WHERE m.id=? AND a.id=? AND a.email=? AND a.username=?
 AND a.imap_host=? AND a.imap_port=? AND a.imap_security=? AND a.protocol='imap' AND a.status IN ('connected','syncing')
 AND m.remote_uid=0 AND m.remote_mailbox_id='' AND m.remote_msg_id='' AND p.pending_box=''`,
		id, account, owner.email, owner.username, owner.host, owner.port, owner.security).Scan(&folder, &source)
	if err != nil {
		return errImportChanged
	}
	if source != folder {
		return nil
	}
	if mailfolders.IsCustom(folder) {
		linked, err := mailfolders.LinkRecovered(tx, account, folder, o.box, o.listed)
		if err != nil || !linked {
			return err
		}
	} else if folder != o.box.LocalFolder {
		return nil
	}
	f := pstFolder{id: folder, cloud: folder, remote: o.box.RemoteName}
	ok, err := rememberImportMailbox(context.Background(), tx, account, f, o.validity)
	if err != nil || !ok {
		return errImportChanged
	}
	return bindImportTx(tx, account, id, f, o.uid, o.validity)
}
