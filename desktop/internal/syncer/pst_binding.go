package syncer

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/emersion/go-imap/v2"
)

type pstMessage struct {
	id, rfc, sha    string
	received        int64
	unread, pending bool
}

func (t *pstTransfer) batch(ctx context.Context, folder, after string) ([]pstMessage, error) {
	rows, err := t.db.QueryContext(ctx, `SELECT m.id,m.rfc_message_id,m.raw_blob_sha256,m.received_at,m.is_unread,p.pending_box<>''
 FROM pst_messages p JOIN messages m ON m.id=p.message_id
 WHERE p.job_id=? AND p.folder_id=? AND m.folder=p.folder_id AND m.account_id=? AND m.remote_uid=0 AND p.message_id>?
 ORDER BY p.message_id LIMIT 100`, t.job, folder, t.account, after)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var batch []pstMessage
	for rows.Next() {
		var m pstMessage
		if err = rows.Scan(&m.id, &m.rfc, &m.sha, &m.received, &m.unread, &m.pending); err != nil {
			return nil, err
		}
		batch = append(batch, m)
	}
	return batch, rows.Err()
}

func (t *pstTransfer) search(ctx context.Context, rfc string) (imap.UID, error) {
	return runIMAPWithTimeout(ctx, t.cli, imapControlCmdTimeout, "UID SEARCH", func() (imap.UID, error) {
		if rfc == "" {
			return 0, errPSTStore
		}
		data, err := t.cli.UIDSearch(&imap.SearchCriteria{Header: []imap.SearchCriteriaHeaderField{{Key: "Message-ID", Value: "<" + rfc + ">"}}}, nil).Wait()
		if err != nil {
			return 0, err
		}
		if data.Count == 0 && (data.All == nil || data.All.String() == "") {
			return 0, nil
		}
		ids := boundedUIDs(data.All, 1)
		if len(ids) != 1 {
			return 0, errors.New("无法唯一定位远端邮件")
		}
		return ids[0], nil
	})
}

// APPEND 的结果可能因断线丢失，普通收信也可根据待确认的邮箱和 Message-ID 认领该条记录。
func (t *pstTransfer) markPending(ctx context.Context, f pstFolder, m pstMessage) error {
	res, err := t.db.ExecContext(ctx, `UPDATE pst_messages SET pending_box=? WHERE message_id=? AND folder_id=? AND job_id=?
 AND EXISTS(SELECT 1 FROM messages WHERE id=? AND account_id=? AND folder=? AND remote_uid=0 AND raw_blob_sha256=?)`,
		t.account+":"+f.remote, m.id, f.id, t.job, m.id, t.account, f.id, m.sha)
	if err != nil {
		return errPSTStore
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return errors.New("待上传邮件已被移动或删除")
	}
	return nil
}

func (t *pstTransfer) bind(ctx context.Context, m pstMessage, f pstFolder, uid imap.UID, validity uint32) error {
	tx, err := t.db.BeginTx(ctx, nil)
	if err != nil {
		return errPSTStore
	}
	defer tx.Rollback()
	box := t.account + ":" + f.remote
	res, err := tx.ExecContext(ctx, `UPDATE messages SET folder=?,remote_mailbox_id=?,remote_uid=?
 WHERE id=? AND account_id=? AND ((folder=? AND remote_uid=0) OR (remote_mailbox_id=? AND remote_uid=?))
 AND EXISTS(SELECT 1 FROM remote_mailboxes WHERE id=? AND uid_validity=? AND local_folder=?)
 AND NOT EXISTS(SELECT 1 FROM messages WHERE id<>? AND account_id=? AND remote_mailbox_id=? AND remote_uid=?)`,
		f.cloud, box, uid, m.id, t.account, f.id, box, uid, box, validity, f.cloud, m.id, t.account, box, uid)
	if err != nil {
		return errPSTStore
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return errors.New("远端邮件已关联其他记录或目录已变更")
	}
	if _, err = tx.ExecContext(ctx, `UPDATE pst_messages SET pending_box='' WHERE message_id=?`, m.id); err != nil {
		return errPSTStore
	}
	if err = tx.Commit(); err != nil {
		return errPSTStore
	}
	return nil
}

func bindPendingPST(db *sql.DB, in IngestInput, rfc string) (string, error) {
	if in.RemoteMailboxID == "" || !strings.HasPrefix(in.Folder, "imap:") {
		return "", nil
	}
	var id string
	var validity uint32
	var folder pstFolder
	err := db.QueryRow(`SELECT m.id,b.uid_validity,p.folder_id FROM pst_messages p JOIN messages m ON m.id=p.message_id
 JOIN remote_mailboxes b ON b.id=p.pending_box AND b.account_id=m.account_id
 WHERE p.pending_box<>'' AND p.pending_box=? AND m.account_id=? AND m.rfc_message_id=? AND m.folder=p.folder_id AND m.remote_uid=0 AND b.local_folder=? LIMIT 1`,
		in.RemoteMailboxID, in.AccountID, rfc, in.Folder).Scan(&id, &validity, &folder.id)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if in.expectedUIDValidity != nil && validity != *in.expectedUIDValidity {
		return "", errBackfillMailboxChanged
	}
	folder.cloud = in.Folder
	folder.remote = strings.TrimPrefix(in.RemoteMailboxID, in.AccountID+":")
	transfer := pstTransfer{db: db, account: in.AccountID}
	if err = transfer.bind(context.Background(), pstMessage{id: id}, folder, imap.UID(in.RemoteUID), validity); err != nil {
		return "", err
	}
	if in.onUpdated != nil {
		in.onUpdated(id)
	}
	return id, nil
}
