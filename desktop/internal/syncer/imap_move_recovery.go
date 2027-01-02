package syncer

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"slices"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"

	"omnimail/internal/mailproto"
)

func queuedUIDs(batch []queuedOp) imap.UIDSet {
	uids := make([]imap.UID, len(batch))
	for i, op := range batch {
		uids[i] = op.uid
	}
	return buildCompactUIDSet(uids)
}

// MOVE 的完成响应可能丢失。重连后只重发仍在源目录中的 UID。
func checkMoveRetry(ctx context.Context, db *sql.DB, cli *imapclient.Client, account string, batch []queuedOp) ([]queuedOp, []string, error) {
	fetched, err := runIMAPWithTimeout(ctx, cli, imapFlagsCmdTimeout, "核对移动源 UID", func() ([]*imapclient.FetchMessageBuffer, error) {
		return cli.Fetch(queuedUIDs(batch), &imap.FetchOptions{UID: true, Flags: true}).Collect()
	})
	if err != nil {
		return nil, nil, err
	}
	present := make(map[imap.UID]bool, len(fetched))
	for _, msg := range fetched {
		present[msg.UID] = !slices.Contains(msg.Flags, imap.FlagDeleted)
	}
	var pending []queuedOp
	var missing []imap.UID
	for _, op := range batch {
		if present[op.uid] {
			pending = append(pending, op)
		} else {
			missing = append(missing, op.uid)
		}
	}
	if len(missing) == 0 {
		return batch, nil, nil
	}
	tx, err := db.Begin()
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback()
	var removed []string
	if err = recoverMissingMoves(tx, account, account+":"+batch[0].mb, missing, &removed); err != nil {
		return nil, nil, err
	}
	return pending, removed, tx.Commit()
}

// 旧版本可能已将本地位置改为目标，但仍绑定已经消失的源 UID。
// 只有目标目录中存在唯一、同账户、原件完全相同的已同步记录时，才允许移除旧缓存。
const staleMovedCopy = `(messages.rfc_message_id<>'' AND messages.raw_blob_sha256<>''
 AND (messages.folder IN ('inbox','archive','spam','trash') OR messages.folder LIKE 'imap:%')
 AND NOT EXISTS(SELECT 1 FROM message_labels WHERE message_id=messages.id)
 AND NOT EXISTS(SELECT 1 FROM reply_reminders WHERE message_id=messages.id)
 AND NOT EXISTS(SELECT 1 FROM pst_messages WHERE message_id=messages.id)
 AND 1=(SELECT COUNT(*) FROM messages d JOIN remote_mailboxes b ON b.id=d.remote_mailbox_id
 WHERE d.account_id=messages.account_id AND b.account_id=d.account_id AND d.remote_uid>0
 AND d.remote_mailbox_id<>messages.remote_mailbox_id AND d.folder=messages.folder AND b.local_folder=d.folder
 AND d.rfc_message_id=messages.rfc_message_id AND d.raw_blob_sha256=messages.raw_blob_sha256))`

const removableMissingMessage = ` AND remote_uid>0 AND NOT EXISTS(SELECT 1 FROM imap_op_queue WHERE message_id=messages.id)
 AND (folder=(SELECT local_folder FROM remote_mailboxes WHERE id=messages.remote_mailbox_id) OR ` + staleMovedCopy + `)`

// 只在同一 UIDVALIDITY 下确认源 UID 消失后调用。空目录传 nil，其余情况限定到刚核对的 UID。
func recoverMissingMoves(tx *sql.Tx, account, source string, missing []imap.UID, removed *[]string) error {
	raw, err := json.Marshal(missing)
	if err != nil {
		return err
	}
	rows, err := tx.Query(`SELECT q.id,q.remote_mailbox,q.remote_uid,b.remote_name
 FROM imap_op_queue q JOIN messages m ON m.id=q.message_id AND m.account_id=q.account_id
 JOIN remote_mailboxes b ON b.account_id=q.account_id AND b.local_folder=q.target_folder
 WHERE q.account_id=? AND q.op_type='move' AND q.remote_uid>0 AND m.remote_uid=q.remote_uid
 AND m.remote_mailbox_id=? AND m.remote_mailbox_id=q.account_id||':'||q.remote_mailbox
 AND b.id<>m.remote_mailbox_id AND (m.rfc_message_id<>'' OR m.raw_blob_sha256<>'')
 AND 1=(SELECT COUNT(*) FROM remote_mailboxes WHERE account_id=q.account_id AND local_folder=q.target_folder)
 AND (? OR q.remote_uid IN (SELECT value FROM json_each(?)))
 AND NOT EXISTS (SELECT 1 FROM imap_op_queue p WHERE p.account_id=q.account_id AND p.message_id=q.message_id AND p.id<q.id)`,
		account, source, missing == nil, string(raw))
	if err != nil {
		return err
	}
	var moves []queuedOp
	for rows.Next() {
		var op queuedOp
		if err = rows.Scan(&op.id, &op.mb, &op.uid, &op.target); err != nil {
			rows.Close()
			return err
		}
		moves = append(moves, op)
	}
	rows.Close()
	if err = rows.Err(); err != nil || len(moves) == 0 {
		return err
	}
	// 与服务器省略 COPYUID 的成功移动走同一条认领路径，后续操作等待目标 UID。
	for _, op := range moves {
		uid, err := recoverSyncedCopy(tx, account, op, removed)
		if err != nil {
			return err
		}
		if err = rebindMovedMessage(tx, account, op.target, op, uid); err != nil {
			return err
		}
	}
	_, err = tx.Exec(`DELETE FROM imap_op_queue WHERE id IN (SELECT value FROM json_each(?))`, queueIDs(moves))
	return err
}

// 目标目录先同步时，保留原邮件 ID 及其标签、提醒等关联。只合并唯一的、尚未被编辑的新副本。
func recoverSyncedCopy(tx *sql.Tx, account string, op queuedOp, removed *[]string) (imap.UID, error) {
	var id, thread string
	var uid imap.UID
	err := tx.QueryRow(`SELECT MIN(d.id),d.thread_id,d.remote_uid
 FROM imap_op_queue q JOIN messages m ON m.id=q.message_id
 JOIN messages d ON d.account_id=m.account_id AND d.remote_mailbox_id=? AND d.remote_uid>0
 AND d.folder=q.target_folder AND d.rfc_message_id=m.rfc_message_id
 AND d.raw_blob_sha256=m.raw_blob_sha256 AND m.raw_blob_sha256<>''
 WHERE q.id=? AND NOT EXISTS (SELECT 1 FROM imap_op_queue WHERE message_id=d.id)
 AND NOT EXISTS (SELECT 1 FROM message_labels WHERE message_id=d.id)
 AND NOT EXISTS (SELECT 1 FROM reply_reminders WHERE message_id=d.id)
 AND NOT EXISTS (SELECT 1 FROM pst_messages WHERE message_id=d.id)
 HAVING COUNT(*)=1`, account+":"+op.target, op.id).Scan(&id, &thread, &uid)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	if _, err = tx.Exec(`DELETE FROM messages_fts WHERE message_id=?`, id); err != nil {
		return 0, err
	}
	if _, err = tx.Exec(`DELETE FROM messages WHERE id=?`, id); err != nil {
		return 0, err
	}
	if err = mailproto.RefreshThreadStats(tx, thread); err != nil {
		return 0, err
	}
	*removed = append(*removed, id)
	return uid, nil
}

func pendingIMAPMessage(db *sql.DB, in IngestInput, rfc string) (string, error) {
	rows, err := db.Query(`SELECT id,raw_blob_sha256,remote_mailbox_id FROM messages
 WHERE account_id=? AND rfc_message_id=? AND remote_uid=0 AND (remote_mailbox_id=?
 OR (folder='sent' AND ?='sent' AND remote_mailbox_id='' AND rfc_message_id<>''
 AND NOT EXISTS(SELECT 1 FROM pst_messages WHERE message_id=messages.id)))`,
		in.AccountID, rfc, in.RemoteMailboxID, in.Folder)
	if err != nil {
		return "", err
	}
	defer rows.Close()
	// 垃圾邮件可能省略或重复使用 Message-ID。仅在命中待绑定记录时计算原件指纹。
	var digest, fallback string
	var count int
	for rows.Next() {
		var id, sha, mailbox string
		if err = rows.Scan(&id, &sha, &mailbox); err != nil {
			return "", err
		}
		if mailbox != "" && sha != "" && len(in.RawBytes) > 0 {
			if digest == "" {
				sum := sha256.Sum256(in.RawBytes)
				digest = hex.EncodeToString(sum[:])
			}
			if digest == sha {
				return id, nil
			}
		} else if rfc != "" {
			fallback = id
			count++
		}
	}
	if count != 1 {
		fallback = ""
	}
	return fallback, rows.Err()
}
