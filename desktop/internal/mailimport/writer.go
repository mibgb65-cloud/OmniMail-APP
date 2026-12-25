package mailimport

import (
	"database/sql"
	"strings"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/mailproto"
	"omnimail/internal/mailsignal"
	"omnimail/internal/storage"
)

type batchCommitResult struct {
	importedIDs []string
	skipped     int
	failures    []FailedItem
}

func commitPreparedBatch(
	db *sql.DB,
	accountID string,
	folder string,
	markAsRead bool,
	batch []preparedMessage,
	dedup *dedupIndex,
	labels *labelResolver,
) (batchCommitResult, error) {
	var out batchCommitResult
	if len(batch) == 0 {
		return out, nil
	}
	tx, err := db.Begin()
	if err != nil {
		return out, err
	}
	defer tx.Rollback()

	nowMs := time.Now().UnixMilli()
	unreadInt := 1
	if markAsRead {
		unreadInt = 0
	}
	touchedThreads := make(map[string]struct{})

	for _, item := range batch {
		if item.err != nil {
			out.failures = append(out.failures, FailedItem{Source: item.sourceLabel, Reason: apperr.MessageOf(item.err, "解析或保存邮件失败")})
			continue
		}
		target, unread := folder, unreadInt
		if p := item.pst; p != nil {
			target = p.id(accountID)
			if err := p.recordFolder(tx, accountID); err != nil {
				return out, err
			}
			if p.folder {
				continue
			}
			if p.read {
				unread = 0
			}
		}
		if item.isDuplicate || dedup.CheckAndMark(item.rfcClean, item.rawSHA) {
			if p := item.pst; p != nil {
				if err := p.retry(tx, target); err != nil {
					return out, err
				}
			}
			out.skipped++
			continue
		}
		tid, err := resolveImportedThread(tx, accountID, item)
		if err != nil {
			out.failures = append(out.failures, FailedItem{Source: item.sourceLabel, Reason: "整理邮件对话失败"})
			continue
		}
		if err := insertImportedRow(tx, accountID, tid, target, unread, item); err != nil {
			out.failures = append(out.failures, FailedItem{Source: item.sourceLabel, Reason: "保存邮件失败"})
			continue
		}
		if p := item.pst; p != nil {
			if _, err = tx.Exec(`INSERT INTO pst_messages(message_id,folder_id,fingerprint,job_id) VALUES(?,?,?,?)`, item.msgID, target, p.key, p.job); err != nil {
				return out, err
			}
		}
		labelIDs := labels.ResolveIDsInTx(tx, item.labelNames)
		insertImportedAux(tx, item, labelIDs, nowMs)
		if err := storage.SaveChatDigest(tx, item.msgID, item.digest.IsAutomated, item.digest.ChatPreview, item.digest.RichLayout, mailsignal.DigestVersion); err != nil {
			return out, err
		}
		touchedThreads[tid] = struct{}{}
		out.importedIDs = append(out.importedIDs, item.msgID)
	}

	for tid := range touchedThreads {
		_ = mailproto.RefreshThreadStats(tx, tid)
	}
	if err := tx.Commit(); err != nil {
		return out, err
	}
	return out, nil
}

func resolveImportedThread(tx *sql.Tx, accountID string, item preparedMessage) (string, error) {
	participants := make([]string, 0, len(item.parsed.To)+len(item.parsed.Cc))
	for _, a := range item.parsed.To {
		participants = append(participants, a.Email)
	}
	for _, a := range item.parsed.Cc {
		participants = append(participants, a.Email)
	}
	return mailproto.ResolveOrCreateThread(tx, mailproto.ThreadMatchInput{
		AccountID:    accountID,
		RFCMessageID: item.rfcClean,
		InReplyTo:    item.inReplyTo,
		References:   item.parsed.References,
		Subject:      item.parsed.Subject,
		SenderEmail:  item.parsed.Sender.Email,
		Participants: participants,
		ReceivedAtMs: item.recvMs,
	}, item.snippet)
}

func insertImportedRow(tx *sql.Tx, accountID, threadID, folder string, unreadInt int, item preparedMessage) error {
	hasAtt := 0
	if len(item.attNames) > 0 {
		hasAtt = 1
	}
	hasRemote := 0
	if item.hasRemoteImg {
		hasRemote = 1
	}
	_, err := tx.Exec(`
		INSERT INTO messages (
			id, account_id, thread_id, remote_mailbox_id, remote_uid, rfc_message_id, in_reply_to, references_json,
			folder, sender_name, sender_email, to_json, cc_json, bcc_json, subject, snippet, body_text, body_html_sanitized,
			raw_blob_sha256, raw_headers, sent_at, received_at, is_unread, is_starred, has_attachments,
			has_remote_images, security_json, meeting_invite_json, size_bytes, remote_msg_id, remote_blob_id, remote_thread_id
		) VALUES (?, ?, ?, '', 0, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0, ?, ?, ?, ?, ?, '', '', '')
	`,
		item.msgID, accountID, threadID, item.rfcClean, item.inReplyTo, item.refsJSON,
		folder, item.parsed.Sender.Name, item.parsed.Sender.Email, item.toJSON, item.ccJSON, item.bccJSON,
		item.parsed.Subject, item.snippet, item.parsed.BodyText, item.sanitized,
		item.rawSHA, item.parsed.RawHeaders, item.sentMs, item.recvMs, unreadInt, hasAtt,
		hasRemote, item.securityJSON, item.meetingJSON, item.sizeBytes,
	)
	return err
}

func insertImportedAux(tx *sql.Tx, item preparedMessage, labelIDs []string, nowMs int64) {
	for _, ar := range item.attachments {
		_, _ = tx.Exec(`
			INSERT INTO attachments(id, message_id, part_id, filename, ext, mime_type, content_id, is_inline, size_bytes, kind, status, blob_sha256, local_path, preview_text, last_access_at, remote_blob_id)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, '')
		`, ar.id, item.msgID, ar.partID, ar.fn, ar.ext, ar.mime, ar.cid, ar.inlineInt, ar.size, ar.kind, ar.status, ar.sha, ar.path, ar.prev, nowMs)
	}
	for _, lid := range labelIDs {
		_, _ = tx.Exec(`INSERT OR IGNORE INTO message_labels(message_id, label_id) VALUES (?, ?)`, item.msgID, lid)
	}
	_, _ = tx.Exec(`INSERT INTO messages_fts(message_id, subject, sender_name, sender_email, body_text, attachment_names) VALUES (?, ?, ?, ?, ?, ?)`,
		item.msgID, item.parsed.Subject, item.parsed.Sender.Name, item.parsed.Sender.Email, item.parsed.BodyText, strings.Join(item.attNames, " "))
}
