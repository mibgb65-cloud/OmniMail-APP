package syncer

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"strings"
	"sync/atomic"
	"time"

	"omnimail/internal/mailproto"
	"omnimail/internal/security"
	"omnimail/internal/storage"
)

var messageIDSeq atomic.Uint64

type preparedAttachmentRow struct {
	id, partID, fn, ext, mime, cid, kind, status, sha, path, prev string
	remoteBlobID                                                  string
	inlineInt                                                     int
	size                                                          int64
}

func findExistingIngestedMessage(db *sql.DB, in IngestInput, rfcClean string) (string, error) {
	if in.RemoteMsgID != "" {
		var id string
		err := db.QueryRow(`SELECT id FROM messages WHERE account_id=? AND remote_msg_id=?`, in.AccountID, in.RemoteMsgID).Scan(&id)
		if err == sql.ErrNoRows {
			return "", nil
		}
		return id, err
	}
	if in.RemoteUID > 0 {
		var existID string
		if err := db.QueryRow(`SELECT id FROM messages WHERE account_id=? AND remote_mailbox_id=? AND remote_uid=?`,
			in.AccountID, in.RemoteMailboxID, in.RemoteUID).Scan(&existID); err != sql.ErrNoRows {
			return existID, err
		}
	}
	// 本地已发送记录和服务器未返回 COPYUID 的移动记录在首次发现目标 UID 时复用原邮件。
	if in.RemoteUID > 0 && in.RemoteMailboxID != "" {
		if rfcClean != "" {
			if id, err := bindPendingPST(db, in, rfcClean); err != nil || id != "" {
				return id, err
			}
		}
		boundID, err := pendingIMAPMessage(db, in, rfcClean)
		if err != nil {
			return "", err
		}
		if boundID != "" {
			query := `UPDATE messages SET remote_mailbox_id=?, remote_uid=? WHERE id=? AND remote_uid=0`
			args := []any{in.RemoteMailboxID, in.RemoteUID, boundID}
			if in.expectedUIDValidity != nil {
				query += ` AND EXISTS(SELECT 1 FROM remote_mailboxes WHERE id=? AND uid_validity=?)`
				args = append(args, in.RemoteMailboxID, *in.expectedUIDValidity)
			}
			tx, err := db.Begin()
			if err != nil {
				return "", err
			}
			defer tx.Rollback()
			res, err := tx.Exec(query, args...)
			if err != nil {
				return "", err
			}
			n, err := res.RowsAffected()
			if err != nil {
				return "", err
			}
			if n != 1 {
				return "", errBackfillMailboxChanged
			}
			if _, err = tx.Exec(`UPDATE imap_op_queue SET remote_uid=? WHERE message_id=? AND remote_uid=0`, in.RemoteUID, boundID); err != nil {
				return "", err
			}
			if err = fileSentMirror(tx, in, boundID); err != nil {
				return "", err
			}
			if err = tx.Commit(); err != nil {
				return "", err
			}
			if in.onUpdated != nil {
				in.onUpdated(boundID)
			}
			return boundID, nil
		}
	}
	return "", nil
}

func prepareAttachmentRows(blobs *storage.BlobStore, msgID, bodyHTML string, items []mailproto.ParsedAttachment) ([]preparedAttachmentRow, []string, map[string]string) {
	cidMap := make(map[string]string)
	referencedCIDs := security.ExtractHTMLReferencedCIDs(bodyHTML)
	var rows []preparedAttachmentRow
	var attNames []string
	for idx, a := range items {
		aid := fmt.Sprintf("%s-att-%d", msgID, idx+1)
		st := "remote"
		var sha, dstPath string
		sz := int64(len(a.Data))
		if a.RemoteBlobID != "" && sz == 0 {
			sz = a.RemoteSize
		}
		if sz > 50*1024*1024 {
			st = "oversized"
		} else if blobs != nil && len(a.Data) > 0 {
			if s, n, p, putErr := blobs.PutAttachment(bytes.NewReader(a.Data)); putErr == nil {
				st, sha, sz, dstPath = "ready", s, n, p
			}
		}
		normCID := security.NormalizeContentID(a.ContentID)
		if normCID != "" {
			cidMap[normCID] = aid
		}
		isInline := a.IsInline || (normCID != "" && referencedCIDs[normCID])
		inl := 0
		if isInline {
			inl = 1
		} else {
			attNames = append(attNames, a.Filename)
		}
		rows = append(rows, preparedAttachmentRow{
			id: aid, partID: a.PartID, fn: a.Filename, ext: a.Ext, mime: a.MimeType,
			cid: normCID, kind: a.Kind, status: st, sha: sha, path: dstPath,
			prev: a.PreviewText, inlineInt: inl, size: sz,
			remoteBlobID: a.RemoteBlobID,
		})
	}
	return rows, attNames, cidMap
}

func resolveIngestThread(tx *sql.Tx, in IngestInput, rfcClean string, recvMs int64, snippet string) (string, error) {
	if in.RemoteThreadID != "" {
		var id string
		if err := tx.QueryRow(`SELECT thread_id FROM messages WHERE account_id=? AND remote_thread_id=? LIMIT 1`,
			in.AccountID, in.RemoteThreadID).Scan(&id); err == nil {
			return id, nil
		} else if err != sql.ErrNoRows {
			return "", err
		}
	}
	var participants []string
	for _, addr := range append(append([]mailproto.EmailAddress{}, in.Parsed.To...), in.Parsed.Cc...) {
		participants = append(participants, addr.Email)
	}
	return mailproto.ResolveOrCreateThread(tx, mailproto.ThreadMatchInput{
		AccountID: in.AccountID, RFCMessageID: rfcClean, InReplyTo: in.Parsed.InReplyTo,
		References: in.Parsed.References, Subject: in.Parsed.Subject,
		SenderEmail: in.Parsed.Sender.Email, Participants: participants, ReceivedAtMs: recvMs,
	}, snippet)
}

func insertIngestedAuxRows(tx *sql.Tx, msgID string, parsed *mailproto.ParsedEmail, attRows []preparedAttachmentRow, attNames, labelIDs []string, nowMs int64) error {
	for _, ar := range attRows {
		if _, err := tx.Exec(`
			INSERT INTO attachments(id, message_id, part_id, filename, ext, mime_type, content_id, is_inline, size_bytes, kind, status, blob_sha256, local_path, preview_text, last_access_at, remote_blob_id)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`, ar.id, msgID, ar.partID, ar.fn, ar.ext, ar.mime, ar.cid, ar.inlineInt, ar.size, ar.kind, ar.status, ar.sha, ar.path, ar.prev, nowMs, ar.remoteBlobID); err != nil {
			return err
		}
	}
	for _, lid := range labelIDs {
		if _, err := tx.Exec(`INSERT OR IGNORE INTO message_labels(message_id, label_id) VALUES (?, ?)`, msgID, lid); err != nil {
			return err
		}
	}
	_, err := tx.Exec(`INSERT INTO messages_fts(message_id, subject, sender_name, sender_email, body_text, attachment_names) VALUES (?, ?, ?, ?, ?, ?)`,
		msgID, parsed.Subject, parsed.Sender.Name, parsed.Sender.Email, parsed.BodyText, strings.Join(attNames, " "))
	return err
}

func normalizeMessageTimes(receivedAt, sentAt time.Time) (int64, int64) {
	recvMs := receivedAt.UnixMilli()
	if recvMs <= 0 {
		recvMs = sentAt.UnixMilli()
	}
	sentMs := sentAt.UnixMilli()
	if sentMs <= 0 {
		sentMs = recvMs
	}
	return recvMs, sentMs
}

func deriveMessageID(accID, mbID string, uid uint32, rfcID string) string {
	seed := fmt.Sprintf("%s|%s|%d|%s|%d|%d", accID, mbID, uid, rfcID, time.Now().UnixNano(), messageIDSeq.Add(1))
	sum := sha256.Sum256([]byte(seed))
	return "msg-" + hex.EncodeToString(sum[:10])
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
