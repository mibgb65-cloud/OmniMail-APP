package syncer

import (
	"database/sql"
	"errors"

	"omnimail/internal/mailproto"
	"omnimail/internal/mailsignal"
	"omnimail/internal/storage"
)

const jmapSentMirrorFilter = ` FROM messages WHERE account_id=? AND folder='sent' AND rfc_message_id=?
	AND remote_msg_id='' AND EXISTS(SELECT 1 FROM outbox_jobs WHERE message_id=messages.id AND state='sent')`

var errJMAPMirrorChanged = errors.New("发件镜像已变更，需要重新准备摘要")

type jmapMirrorDigest struct {
	id, sender, snippet, headers, text string
	digest                             mailsignal.Digest
}

func prepareJMAPMirrorDigest(db *sql.DB, in IngestInput, rfcClean, bodyHTML string) (*jmapMirrorDigest, error) {
	if in.RemoteMsgID == "" || in.Folder != "sent" || rfcClean == "" {
		return nil, nil
	}
	var m jmapMirrorDigest
	err := db.QueryRow(`SELECT id,sender_email,snippet,raw_headers,body_text FROM (
		SELECT id,sender_email,snippet,raw_headers,body_text`+jmapSentMirrorFilter+` ORDER BY id LIMIT 1
	) mirror WHERE NOT EXISTS(SELECT 1 FROM messages_fts WHERE message_id=mirror.id)`,
		in.AccountID, rfcClean).Scan(&m.id, &m.sender, &m.snippet, &m.headers, &m.text)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	// JMAP 仅替换 HTML，其余摘要输入取本地镜像，且在获取写锁前计算。
	m.digest = mailsignal.ComputeDigest(m.sender, m.snippet, m.headers, m.text, bodyHTML)
	return &m, nil
}

func beginIngestTx(db *sql.DB, in IngestInput, rfcClean, bodyHTML string, attachments []preparedAttachmentRow,
	names []string, now int64) (*sql.Tx, string, error) {
	for range 3 {
		mirror, err := prepareJMAPMirrorDigest(db, in, rfcClean, bodyHTML)
		if err != nil {
			return nil, "", err
		}
		tx, err := db.Begin()
		if err != nil {
			return nil, "", err
		}
		if in.RemoteMsgID == "" {
			return tx, "", nil
		}
		id, bound, err := matchJMAPIngestedMessage(tx, in, rfcClean)
		if err == nil && id == "" {
			return tx, "", nil
		}
		if err == nil && bound {
			err = fillJMAPSentMirror(tx, id, in, attachments, bodyHTML, names, now, mirror)
		}
		if err != nil {
			_ = tx.Rollback()
			if errors.Is(err, errJMAPMirrorChanged) {
				continue
			}
			return nil, "", err
		}
		err = tx.Commit()
		if err == nil && bound && in.onUpdated != nil {
			in.onUpdated(id)
		}
		return nil, id, err
	}
	return nil, "", errJMAPMirrorChanged
}

func matchJMAPIngestedMessage(tx *sql.Tx, in IngestInput, rfcClean string) (string, bool, error) {
	var id string
	err := tx.QueryRow(`SELECT id FROM messages WHERE account_id=? AND remote_msg_id=?`, in.AccountID, in.RemoteMsgID).Scan(&id)
	if err != sql.ErrNoRows {
		return id, false, err
	}
	if in.Folder != "sent" || rfcClean == "" {
		return "", false, nil
	}
	err = tx.QueryRow(`SELECT id`+jmapSentMirrorFilter+` ORDER BY id LIMIT 1`, in.AccountID, rfcClean).Scan(&id)
	if err == sql.ErrNoRows {
		return "", false, nil
	}
	if err == nil {
		_, err = tx.Exec(`UPDATE messages SET remote_msg_id=?,remote_blob_id=?,remote_thread_id=?,remote_mailbox_id=? WHERE id=?`,
			in.RemoteMsgID, in.RemoteBlobID, in.RemoteThreadID, in.RemoteMailboxID, id)
	}
	return id, err == nil, err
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

func fillJMAPSentMirror(tx *sql.Tx, id string, in IngestInput, attachments []preparedAttachmentRow,
	bodyHTML string, names []string, now int64, mirror *jmapMirrorDigest) error {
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
	if mirror == nil || mirror.id != id {
		return errJMAPMirrorChanged
	}
	var threadID string
	err := tx.QueryRow(`UPDATE messages SET body_html_sanitized=?,has_attachments=?
		WHERE id=? AND sender_email=? AND snippet=? AND raw_headers=? AND body_text=? RETURNING thread_id`,
		bodyHTML, len(names) > 0, id, mirror.sender, mirror.snippet, mirror.headers, mirror.text).Scan(&threadID)
	if err == sql.ErrNoRows {
		return errJMAPMirrorChanged
	}
	if err != nil {
		return err
	}
	if err := insertIngestedAuxRows(tx, id, in.Parsed, attachments, names, nil, now); err != nil {
		return err
	}
	digest := mirror.digest
	if err := storage.SaveChatDigest(tx, id, digest.IsAutomated, digest.ChatPreview, digest.RichLayout, mailsignal.DigestVersion); err != nil {
		return err
	}
	return mailproto.RefreshThreadStats(tx, threadID)
}
