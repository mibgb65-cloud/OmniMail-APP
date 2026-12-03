package outbox

import (
	"encoding/json"
	"strings"
	"time"

	"omnimail/internal/accounts"
	"omnimail/internal/mailproto"
	"omnimail/internal/mailsignal"
	"omnimail/internal/profilemgr"
	"omnimail/internal/storage"
)

func (s *Scheduler) persistJob(
	sess *profilemgr.Session,
	accountID, draftID, subject, bodyText, bodyHTML string,
	built *mailproto.BuiltMessage,
	state string,
	notBeforeMs int64,
) (OutboxJobDTO, error) {
	mode, err := accounts.GetSendMode(sess.DB, accountID)
	if err != nil {
		return OutboxJobDTO{}, err
	}
	switch mode {
	case accounts.SendReceiveOnly:
		return OutboxJobDTO{}, accounts.ReceiveOnlyError()
	case accounts.SendGraph:
		if _, err := graphBccHeader(built.RawBytes, built.BccAddrs); err != nil {
			return OutboxJobDTO{}, err
		}
	}
	rawSHA, err := sess.Blobs.PutRawEML(built.RawBytes)
	if err != nil {
		return OutboxJobDTO{}, err
	}
	nowMs := time.Now().UnixMilli()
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
		FromName: fromName, FromEmail: built.FromEnvelope, EnvelopeRecipients: built.EnvelopeRecipients,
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
	if standalone {
		_, err = tx.Exec(`
			INSERT INTO threads(id, account_id, subject, snippet, last_msg_at, msg_count, unread_count, has_star, has_attachment)
			VALUES (?, ?, ?, ?, ?, 1, 0, 0, 0)
		`, tid, accountID, cleanSubj, snippet, nowMs)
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
			raw_blob_sha256, sent_at, received_at, is_unread, scheduled_at, size_bytes
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0, ?, ?)
	`, msgID, accountID, tid, built.RFCMessageID, inReplyTo, refsJSON, folder, fromName, fromEmail,
		string(toJ), string(ccJ), string(bccJ), cleanSubj, snippet, bodyText, htmlBody,
		rawSHA, nowMs, nowMs, schedVal, int64(len(built.RawBytes))); err != nil {
		return OutboxJobDTO{}, err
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
	if err := tx.Commit(); err != nil {
		return OutboxJobDTO{}, err
	}
	if draftID != "" {
		deleteJobMirrorMessage(sess.DB, DraftMessageID(draftID))
	}

	dto := OutboxJobDTO{
		ID: jobID, AccountID: accountID, DraftID: draftID, MessageID: msgID,
		RFCMessageID: built.RFCMessageID, Subject: cleanSubj,
		Recipients: strings.Join(built.EnvelopeRecipients, ", "),
		State:      state, NotBeforeAt: notBeforeMs, MaxRetries: 5, CreatedAt: nowMs, UpdatedAt: nowMs,
	}
	s.emitOutboxAndDelta(sess.DB, accountID, jobID, state, notBeforeMs, "")
	if notBeforeMs <= nowMs {
		go s.processDueJobs(sess.Ctx, sess)
	}
	return dto, nil
}
