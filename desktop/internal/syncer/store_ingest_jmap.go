package syncer

import (
	"database/sql"

	"omnimail/internal/mailproto"
)

func matchJMAPIngestedMessage(tx *sql.Tx, in IngestInput, rfcClean string) (string, error) {
	var id string
	err := tx.QueryRow(`SELECT id FROM messages WHERE account_id=? AND remote_msg_id=?`, in.AccountID, in.RemoteMsgID).Scan(&id)
	if err != sql.ErrNoRows {
		return id, err
	}
	if in.Folder != "sent" || rfcClean == "" {
		return "", nil
	}
	err = tx.QueryRow(`SELECT id FROM messages WHERE account_id=? AND folder='sent' AND rfc_message_id=?
		AND remote_msg_id='' AND EXISTS(SELECT 1 FROM outbox_jobs WHERE message_id=messages.id AND state='sent')
		LIMIT 1`, in.AccountID, rfcClean).Scan(&id)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err == nil {
		_, err = tx.Exec(`UPDATE messages SET remote_msg_id=?,remote_blob_id=?,remote_thread_id=?,remote_mailbox_id=? WHERE id=?`,
			in.RemoteMsgID, in.RemoteBlobID, in.RemoteThreadID, in.RemoteMailboxID, id)
	}
	return id, err
}

func enqueueJMAPIngestDecisions(tx *sql.Tx, in IngestInput, msgID, folder string, unread, starred int) error {
	ids := []string{msgID}
	if in.IsUnread != (unread != 0) {
		if err := enqueueMessageOps(tx, ids, "mark_read", ""); err != nil {
			return err
		}
	}
	if in.IsStarred != (starred != 0) {
		if err := enqueueMessageOps(tx, ids, "star", ""); err != nil {
			return err
		}
	}
	if folder != in.Folder {
		return enqueueMessageOps(tx, ids, "move", folder)
	}
	return nil
}

func fillJMAPSentMirror(tx *sql.Tx, id string, in IngestInput, attachments []preparedAttachmentRow, bodyHTML string, names []string, now int64) error {
	// 仅补充刚绑定的本地镜像；不重复建索或改写已完整同步的邮件。
	var indexed bool
	if err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM messages_fts WHERE message_id=?)`, id).Scan(&indexed); err != nil || indexed {
		return err
	}
	for i := range attachments {
		// 附件 ID 在 HTML 净化时已确定。镜像本身可以安全引用这些新生成的附件 ID。
		if attachments[i].remoteBlobID == "" {
			return nil
		}
	}
	insertIngestedAuxRows(tx, id, in.Parsed, attachments, names, nil, now)
	var threadID string
	if err := tx.QueryRow(`UPDATE messages SET body_html_sanitized=?,has_attachments=?
		WHERE id=? RETURNING thread_id`, bodyHTML, len(names) > 0, id).Scan(&threadID); err != nil {
		return err
	}
	return mailproto.RefreshThreadStats(tx, threadID)
}
