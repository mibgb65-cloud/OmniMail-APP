package outbox

import (
	"database/sql"
	"encoding/json"
	"io"
	"strings"
	"time"

	"omnimail/internal/accounts"
	"omnimail/internal/mailproto"
	"omnimail/internal/mailsignal"
	"omnimail/internal/profilemgr"
	"omnimail/internal/storage"
)

// EnqueueDirect 供日程 RSVP 与防循环休假自动回复直接入队投递（无需撤销窗口）。
func (s *Scheduler) EnqueueDirect(sess *profilemgr.Session, accountID string, in mailproto.BuildMessageInput) (OutboxJobDTO, error) {
	return s.EnqueueDirectWithUpdate(sess, accountID, in, nil)
}

// EnqueueDirectWithUpdate 将本地状态更新和入队放在同一笔事务内。
func (s *Scheduler) EnqueueDirectWithUpdate(sess *profilemgr.Session, accountID string, in mailproto.BuildMessageInput, update func(*sql.Tx) error) (OutboxJobDTO, error) {
	return s.persistJob(sess, accountID, nil, in, 0, 0, nil, update, nil, "")
}

func (s *Scheduler) persistJob(
	sess *profilemgr.Session,
	accountID string, draft *ComposeDraftState, in mailproto.BuildMessageInput,
	scheduledAt int64, undoSec int,
	invite *mailproto.ParsedMeetingInvite,
	update func(*sql.Tx) error, guard *approvedDraft, token string,
) (OutboxJobDTO, error) {
	var draftID string
	if draft != nil {
		draftID = draft.ID
	}
	subject, bodyText, bodyHTML := in.Subject, in.BodyText, in.BodyHTML
	mode, err := accounts.GetSendMode(sess.DB, accountID)
	if err != nil {
		return OutboxJobDTO{}, err
	}
	if mode == accounts.SendReceiveOnly {
		return OutboxJobDTO{}, accounts.ReceiveOnlyError()
	}
	unpin := sess.Blobs.ProtectRawWrite()
	defer unpin()
	var built *mailproto.BuiltMessage
	rawSHA, rawSize, err := sess.Blobs.WriteRawEML(func(w io.Writer) error {
		var err error
		built, err = mailproto.WriteRFC5322(w, in)
		return err
	})
	if err != nil {
		return OutboxJobDTO{}, err
	}
	if mode == accounts.SendGraph {
		if _, err := graphBccHeader(rawSize, built.BccAddrs); err != nil {
			return OutboxJobDTO{}, err
		}
	}
	preparedAt := time.Now().UnixMilli()
	state, notBeforeMs := "undo_pending", preparedAt+int64(undoSec)*1000
	if scheduledAt > preparedAt {
		state, notBeforeMs = "scheduled", scheduledAt
	}
	jobID := newRandomJobID("job")
	msgID := "outmsg-" + jobID
	tid, inReplyTo, refsJSON, standalone := resolveReplyThreadAndHeaders(sess.DB, accountID, draftID, "thr-"+msgID)
	cleanSubj := strings.TrimSpace(subject)
	if cleanSubj == "" {
		cleanSubj = "（无主题）"
	}
	snippet := mailproto.MakeSnippet(bodyText, bodyHTML, 120)

	var fromName, fromEmail string
	_ = sess.DB.QueryRow(`SELECT COALESCE(NULLIF(sender_name,''), name), email FROM accounts WHERE id=?`,
		accountID).Scan(&fromName, &fromEmail)
	env := EnvelopeMeta{
		OmniDirect:     guard != nil && guard.workspaceLimit > 0,
		HasAttachments: len(built.Files) > 0, FromName: fromName, FromEmail: built.FromEnvelope, EnvelopeRecipients: built.EnvelopeRecipients,
		Subject: cleanSubj, Snippet: snippet, BodyText: bodyText,
		ToAddrs: built.ToAddrs, CcAddrs: built.CcAddrs, BccAddrs: built.BccAddrs,
	}
	envJ, _ := json.Marshal(env)

	folder, schedVal := "outbox", int64(0)
	if state == "scheduled" {
		folder, schedVal = "scheduled", notBeforeMs
	}
	toJ, _ := json.Marshal(built.ToAddrs)
	ccJ, _ := json.Marshal(built.CcAddrs)
	bccJ, _ := json.Marshal(built.BccAddrs)

	htmlBody := sanitizeJobHTML(bodyText, bodyHTML)
	digest := mailsignal.ComputeDigest(fromEmail, snippet, "", bodyText, htmlBody)
	tx, err := sess.DB.Begin()
	if err != nil {
		return OutboxJobDTO{}, err
	}
	defer tx.Rollback()
	// 等待数据库写锁也需要时间，按取得写锁后的时间计算撤销窗口和配额。
	nowMs := time.Now().UnixMilli()
	if guard != nil && state == "undo_pending" {
		notBeforeMs = max(notBeforeMs, nowMs+omniUndoSeconds*1000)
	}
	if err = checkOutgoing(tx, accountID, msgID, built, in, draft, token); err != nil {
		return OutboxJobDTO{}, err
	}
	if standalone {
		_, err = tx.Exec(`
			INSERT INTO threads(id, account_id, subject, snippet, last_msg_at, msg_count, unread_count, has_star, has_attachment)
			VALUES (?, ?, ?, ?, ?, 1, 0, 0, ?)
		`, tid, accountID, cleanSubj, snippet, nowMs, len(built.Files) > 0)
	} else {
		err = touchReplyThreadStats(tx, tid, snippet, nowMs)
	}
	if err != nil {
		return OutboxJobDTO{}, err
	}
	if _, err = tx.Exec(`
		INSERT INTO messages (
			id, account_id, thread_id, rfc_message_id, in_reply_to, references_json, folder, sender_name, sender_email,
			to_json, cc_json, bcc_json, subject, snippet, body_text, body_html_sanitized,
			raw_blob_sha256, sent_at, received_at, is_unread, scheduled_at, size_bytes, has_attachments
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0, ?, ?, ?)
	`, msgID, accountID, tid, built.RFCMessageID, inReplyTo, refsJSON, folder, fromName, fromEmail,
		string(toJ), string(ccJ), string(bccJ), cleanSubj, snippet, bodyText, htmlBody,
		rawSHA, nowMs, nowMs, schedVal, rawSize, len(built.Files) > 0); err != nil {
		return OutboxJobDTO{}, err
	}
	if len(built.Files) > 0 {
		data, err := json.Marshal(built.Files)
		if err != nil {
			return OutboxJobDTO{}, err
		}
		if _, err = tx.Exec(`INSERT INTO automation_sent_files(message_id,files) VALUES(?,?)`, msgID, string(data)); err != nil {
			return OutboxJobDTO{}, err
		}
		if !standalone {
			if err = mailproto.RefreshThreadStats(tx, tid); err != nil {
				return OutboxJobDTO{}, err
			}
		}
	}
	if err := storage.SaveChatDigest(tx, msgID, digest.IsAutomated, digest.ChatPreview, digest.RichLayout, mailsignal.DigestVersion); err != nil {
		return OutboxJobDTO{}, err
	}
	_, err = tx.Exec(`
		INSERT INTO outbox_jobs (
			id, account_id, draft_id, message_id, rfc_message_id, envelope_json,
			raw_mime_sha256, state, not_before_at, retry_count, max_retries, last_error, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 0, 5, '', ?, ?)
	`, jobID, accountID, draftID, msgID, built.RFCMessageID, string(envJ), rawSHA, state, notBeforeMs, nowMs, nowMs)
	if err != nil {
		return OutboxJobDTO{}, err
	}
	if invite != nil {
		if err := saveQueuedCalendar(tx, accountID, msgID, invite); err != nil {
			return OutboxJobDTO{}, err
		}
	}
	if update != nil {
		if err := update(tx); err != nil {
			return OutboxJobDTO{}, err
		}
	}
	if guard != nil {
		if err = guard.bind(tx, jobID); err != nil {
			return OutboxJobDTO{}, err
		}
	}
	if draftID != "" {
		if err := deleteJobMirrorMessage(tx, DraftMessageID(draftID)); err != nil {
			return OutboxJobDTO{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return OutboxJobDTO{}, err
	}

	dto := OutboxJobDTO{
		ID: jobID, AccountID: accountID, DraftID: draftID, MessageID: msgID,
		RFCMessageID: built.RFCMessageID, Subject: cleanSubj,
		Recipients: strings.Join(built.EnvelopeRecipients, ", "),
		State:      state, NotBeforeAt: notBeforeMs, MaxRetries: 5, CreatedAt: nowMs, UpdatedAt: nowMs,
	}
	s.emitOutboxAndDelta(sess.DB, accountID, jobID, state, notBeforeMs, "")
	if invite != nil {
		s.emitCalendarChanged(sess, accountID, msgID)
	}
	return dto, nil
}
