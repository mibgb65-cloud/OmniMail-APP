package syncer

import (
	"database/sql"
	"encoding/json"
	"strings"
	"time"

	"omnimail/internal/followup"
	"omnimail/internal/mailproto"
	"omnimail/internal/mailsignal"
	"omnimail/internal/security"
	"omnimail/internal/storage"
)

type IngestInput struct {
	Source              IngestSource
	AccountID           string
	AccountEmail        string
	RemoteMailboxID     string
	RemoteUID           uint32
	RemoteMsgID         string
	RemoteBlobID        string
	RemoteThreadID      string
	Folder              string
	IsUnread            bool
	IsStarred           bool
	ReceivedAt          time.Time
	RawBytes            []byte
	SizeBytes           int64
	Parsed              *mailproto.ParsedEmail
	onUpdated           func(string)
	onCreated           func(string)
	expectedUIDValidity *uint32
}

// IngestMessage 幂等入库单封邮件，完成 CAS 归档、HTML 净化、会话归并与 FTS5 全文建索。
func IngestMessage(db *sql.DB, blobs *storage.BlobStore, hooks PipelineHooks, in IngestInput) (msgID string, created bool, err error) {
	if in.Parsed == nil && len(in.RawBytes) > 0 {
		in.Parsed, err = mailproto.ParseRawMessage(in.RawBytes)
		if err != nil {
			return "", false, err
		}
	}
	if in.Parsed == nil {
		return "", false, nil
	}

	rfcClean := strings.Trim(strings.TrimSpace(in.Parsed.RFCMessageID), "<>")
	if existingID, lookupErr := findExistingIngestedMessage(db, in, rfcClean); lookupErr != nil || existingID != "" {
		return existingID, false, lookupErr
	}

	var rawSHA string
	if blobs != nil && len(in.RawBytes) > 0 {
		rawSHA, _ = blobs.PutRawEML(in.RawBytes)
	}
	if in.SizeBytes <= 0 {
		in.SizeBytes = int64(len(in.RawBytes))
	}

	msgID = deriveMessageID(in.AccountID, in.RemoteMailboxID, in.RemoteUID, rfcClean)
	attRows, attNames, cidMap := prepareAttachmentRows(blobs, msgID, in.Parsed.BodyHTML, in.Parsed.Attachments)
	nowMs := time.Now().UnixMilli()

	sanitizedHTML, hasRemoteImg := security.SanitizeMailHTML(in.Parsed.BodyHTML, cidMap)
	if sanitizedHTML == "" && in.Parsed.BodyText != "" {
		sanitizedHTML = security.PlainTextToHTML(in.Parsed.BodyText)
	}
	snippet := mailproto.MakeSnippet(in.Parsed.BodyText, in.Parsed.BodyHTML, 140)
	recvMs, sentMs := normalizeMessageTimes(in.ReceivedAt, in.Parsed.SentAt)
	digest := mailsignal.ComputeDigest(in.Parsed.Sender.Email, snippet, in.Parsed.RawHeaders, in.Parsed.BodyText, sanitizedHTML)

	tx, existingID, err := beginIngestTx(db, in, rfcClean, sanitizedHTML, attRows, attNames, nowMs)
	if err != nil || existingID != "" {
		return existingID, false, err
	}
	defer tx.Rollback()
	if in.expectedUIDValidity != nil {
		var validity uint32
		if err := tx.QueryRow(`SELECT uid_validity FROM remote_mailboxes WHERE id=?`, in.RemoteMailboxID).Scan(&validity); err != nil {
			return "", false, err
		}
		if validity != *in.expectedUIDValidity {
			return "", false, errBackfillMailboxChanged
		}
	}
	tid, err := resolveIngestThread(tx, in, rfcClean, recvMs, snippet)
	if err != nil {
		_ = tx.Rollback()
		return "", false, err
	}

	finalFolder := in.Folder
	unreadInt := boolToInt(in.IsUnread)
	starInt := boolToInt(in.IsStarred)
	explicitIncrement := in.Source == IngestSourceIncremental
	if in.Source == "" {
		in.Source = IngestSourceIncremental
	}
	var decision PreIngestDecision
	if hooks != nil {
		decision = hooks.BeforeMessageInsert(tx, in.AccountID, in.AccountEmail, in.Parsed, finalFolder, in.Source)
		if decision.OverrideFolder != "" {
			finalFolder = decision.OverrideFolder
		}
		if decision.MarkRead {
			unreadInt = 0
		}
		if decision.MarkStarred {
			starInt = 1
		}
	}

	// 智能归类改变存放位置。已通过规则检查的来信仍参加通知和发件人任务。
	workflowFolder := finalFolder
	if explicitIncrement {
		if target := smartFolder(tx, in, decision, recvMs); target != "" {
			finalFolder, decision.OverrideFolder = target, target
		}
	}
	toJ, _ := json.Marshal(in.Parsed.To)
	ccJ, _ := json.Marshal(in.Parsed.Cc)
	bccJ, _ := json.Marshal(in.Parsed.Bcc)
	refsJ, _ := json.Marshal(in.Parsed.References)
	_, err = tx.Exec(`
		INSERT INTO messages (
			id, account_id, thread_id, remote_mailbox_id, remote_uid, rfc_message_id, in_reply_to, references_json,
			folder, sender_name, sender_email, to_json, cc_json, bcc_json, subject, snippet, body_text, body_html_sanitized,
			raw_blob_sha256, raw_headers, sent_at, received_at, is_unread, is_starred, has_attachments,
			has_remote_images, security_json, meeting_invite_json, size_bytes, remote_msg_id, remote_blob_id, remote_thread_id
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		msgID, in.AccountID, tid, in.RemoteMailboxID, in.RemoteUID, rfcClean,
		strings.Trim(in.Parsed.InReplyTo, "<>"), string(refsJ), finalFolder,
		in.Parsed.Sender.Name, in.Parsed.Sender.Email, string(toJ), string(ccJ), string(bccJ),
		in.Parsed.Subject, snippet, in.Parsed.BodyText, sanitizedHTML,
		rawSHA, in.Parsed.RawHeaders, sentMs, recvMs, unreadInt, starInt, boolToInt(len(attNames) > 0),
		boolToInt(hasRemoteImg), decision.SecurityJSON, decision.MeetingJSON, in.SizeBytes,
		in.RemoteMsgID, in.RemoteBlobID, in.RemoteThreadID,
	)
	if err != nil {
		_ = tx.Rollback()
		return "", false, err
	}

	if err := applyIngestRules(tx, in, msgID, decision, nowMs); err != nil {
		return "", false, err
	}
	if in.Folder == "sent" {
		if err := followup.ClearSyncedReply(tx, in.AccountID, in.Parsed.InReplyTo, in.Parsed.Subject); err != nil {
			return "", false, err
		}
	}
	insertIngestedAuxRows(tx, msgID, in.Parsed, attRows, attNames, decision.AddLabelIDs, nowMs)
	if err := storage.SaveChatDigest(tx, msgID, digest.IsAutomated, digest.ChatPreview, digest.RichLayout, mailsignal.DigestVersion); err != nil {
		return "", false, err
	}
	if in.RemoteMsgID != "" {
		if err := enqueueJMAPIngestDecisions(tx, in, msgID, finalFolder, unreadInt, starInt); err != nil {
			return "", false, err
		}
	}
	_ = mailproto.RefreshThreadStats(tx, tid)
	tasks, ok := hooks.(incomingTaskHooks)
	queued := false
	if ok && explicitIncrement && in.Folder == "inbox" && workflowFolder == "inbox" {
		queued, err = tasks.QueueIncomingTasks(tx, in.AccountID, msgID, rfcClean, in.Parsed.Sender.Email, in.Parsed.Subject, nowMs)
		if err != nil {
			return "", false, err
		}
	}
	if err := tx.Commit(); err != nil {
		return "", false, err
	}
	if queued {
		tasks.WakeIncomingTasks(db)
	}
	if in.onCreated != nil {
		in.onCreated(finalFolder)
	}
	if hooks != nil {
		hooks.AfterMessageCommit(db, in.AccountID, in.AccountEmail, msgID, workflowFolder, in.Parsed, true, unreadInt != 0, in.Source, decision.SuppressNotify)
	}
	return msgID, true, nil
}
