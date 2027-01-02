package syncer

import (
	"context"
	"database/sql"
	"errors"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"omnimail/internal/mailproto"
)

var errImportConflict = errors.New("无法确认这封邮件是否已同步，已保留本机副本")
var errMissingImport = errors.New("无法读取本机邮件")

type pstMessage struct {
	id, rfc, sha, pending                 string
	received                              int64
	unread, starred, textOnly, incomplete bool
}

func importedRFC(sha string) string { return "local." + sha + "@omnimail.invalid" }

func (t *pstTransfer) clearPending(ctx context.Context, id string) error {
	_, err := t.db.ExecContext(ctx, `UPDATE pst_messages SET pending_box='' WHERE message_id=? AND EXISTS(SELECT 1 FROM messages WHERE id=? AND account_id=?)`, id, id, t.account)
	return err
}

func searchImportUID(ctx context.Context, cli *imapclient.Client, rfc string) (imap.UID, error) {
	return runIMAPWithTimeout(ctx, cli, imapControlCmdTimeout, "UID SEARCH", func() (imap.UID, error) {
		if rfc == "" {
			return 0, errPSTStore
		}
		data, err := cli.UIDSearch(&imap.SearchCriteria{Header: []imap.SearchCriteriaHeaderField{{Key: "Message-ID", Value: "<" + rfc + ">"}}}, nil).Wait()
		if err != nil {
			return 0, err
		}
		if data.Count == 0 && (data.All == nil || data.All.String() == "") {
			return 0, nil
		}
		ids := boundedUIDs(data.All, 1)
		if len(ids) != 1 {
			return 0, errImportConflict
		}
		return ids[0], nil
	})
}

// APPEND 的结果可能因断线丢失，普通收信也可根据待确认的邮箱和 Message-ID 认领该条记录。
func (t *pstTransfer) markPending(ctx context.Context, f pstFolder, m pstMessage) error {
	tx, err := t.db.BeginTx(ctx, nil)
	if err != nil {
		return errPSTStore
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `UPDATE pst_messages SET pending_box=?,folder_id=? WHERE message_id=? AND (?='' OR job_id=?) AND pending_box=?
 AND EXISTS(SELECT 1 FROM messages m WHERE id=? AND account_id=? AND folder=? AND raw_blob_sha256=? AND is_unread=? AND is_starred=? AND `+pendingImport+`)`,
		t.account+":"+f.remote, f.id, m.id, t.job, t.job, m.pending, m.id, t.account, f.id, m.sha, m.unread, m.starred)
	if err != nil {
		return errPSTStore
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return errImportChanged
	}
	if _, err = tx.ExecContext(ctx, `UPDATE messages SET rfc_message_id=? WHERE id=? AND rfc_message_id=''`, m.rfc, m.id); err != nil {
		return errPSTStore
	}
	return tx.Commit()
}

func (t *pstTransfer) bind(ctx context.Context, m pstMessage, f pstFolder, uid imap.UID, validity uint32, existing bool) error {
	var body *receivedBody
	if existing {
		var err error
		body, err = t.existingOriginal(ctx, m, uid)
		if err != nil {
			return err
		}
	}
	tx, err := t.db.BeginTx(ctx, nil)
	if err != nil {
		return errPSTStore
	}
	defer tx.Rollback()
	if body != nil {
		in := IngestInput{AccountID: t.account, AccountEmail: t.email, Folder: f.id, RemoteMailboxID: t.account + ":" + f.remote, profileDir: t.profileDir}
		ok, err := body.matchOriginal(tx, in, m.id)
		if err != nil {
			return errPSTStore
		}
		if !ok {
			// 普通收信可能已核对正文和附件并绑定同一 UID，完整副本沿用本机原件指纹。
			var bound bool
			if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM messages WHERE id=? AND account_id=?
 AND folder=? AND remote_mailbox_id=? AND remote_uid=? AND rfc_message_id=? AND raw_blob_sha256 IN (?,?))`,
				m.id, t.account, f.cloud, t.account+":"+f.remote, uid, m.rfc, m.sha, body.SHA).Scan(&bound); err != nil {
				return errPSTStore
			}
			if !bound {
				return errImportConflict
			}
		}
	}
	if err = bindImportTx(tx, t.account, m.id, f, uid, validity); err != nil {
		return err
	}
	if err = m.queueChangedFlags(tx); err != nil {
		return errPSTStore
	}
	if err = tx.Commit(); err != nil {
		return errPSTStore
	}
	return nil
}

func bindImportTx(tx *sql.Tx, account, id string, f pstFolder, uid imap.UID, validity uint32) error {
	box := account + ":" + f.remote
	res, err := tx.Exec(`UPDATE messages SET folder=?,remote_mailbox_id=?,remote_uid=?
 WHERE id=? AND account_id=? AND ((folder=? AND remote_uid=0 AND remote_mailbox_id='' AND remote_msg_id='') OR (folder=? AND remote_mailbox_id=? AND remote_uid=?))
 AND EXISTS(SELECT 1 FROM remote_mailboxes WHERE id=? AND uid_validity=? AND local_folder=?)
 AND NOT EXISTS(SELECT 1 FROM messages WHERE id<>? AND account_id=? AND remote_mailbox_id=? AND remote_uid=?)`,
		f.cloud, box, uid, id, account, f.id, f.cloud, box, uid, box, validity, f.cloud, id, account, box, uid)
	if err != nil {
		return errPSTStore
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return errImportConflict
	}
	if _, err = tx.Exec(`UPDATE pst_messages SET pending_box='',folder_id=? WHERE message_id=?`, f.cloud, id); err != nil {
		return errPSTStore
	}
	if f.id != f.cloud && (f.id == "spam" || f.id == "trash" || f.cloud == "spam" || f.cloud == "trash") {
		var thread string
		if err = tx.QueryRow("SELECT thread_id FROM messages WHERE id=?", id).Scan(&thread); err != nil || mailproto.RefreshThreadStats(tx, thread) != nil {
			return errPSTStore
		}
	}
	return nil
}

// APPEND 等待响应期间允许继续阅读和标星。拿到 UID 后补写这段时间产生的变化。
func (m pstMessage) queueChangedFlags(tx *sql.Tx) error {
	var unread, starred bool
	if err := tx.QueryRow(`SELECT is_unread,is_starred FROM messages WHERE id=?`, m.id).Scan(&unread, &starred); err != nil {
		return err
	}
	if unread != m.unread {
		op := "mark_read"
		if unread {
			op = "mark_unread"
		}
		if err := enqueueMessageOps(tx, []string{m.id}, op, ""); err != nil {
			return err
		}
	}
	if starred != m.starred {
		op := "unstar"
		if starred {
			op = "star"
		}
		return enqueueMessageOps(tx, []string{m.id}, op, "")
	}
	return nil
}
