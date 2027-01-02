package syncer

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"io"
	"strings"
	"time"

	"github.com/emersion/go-imap/v2"
	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/mailimport/content"
	"omnimail/internal/mailproto"
	"omnimail/internal/mailsignal"
	"omnimail/internal/security"
	"omnimail/internal/storage"
)

type receivedBody struct {
	content.Original
	parts []preparedAttachmentRow
	names []string
}

// 收信和反向同步找到的原件使用相同的附件编号及 HTML 净化流程，文件写入在数据库事务之前完成。
func prepareReceivedBody(blobs *storage.BlobStore, msgID string, in IngestInput) receivedBody {
	p := in.Parsed
	var sha string
	if blobs != nil && len(in.RawBytes) > 0 {
		sha, _ = blobs.PutRawEML(in.RawBytes)
	}
	size := in.SizeBytes
	if size <= 0 {
		size = int64(len(in.RawBytes))
	}
	parts, names, cids := prepareAttachmentRows(blobs, msgID, p.BodyHTML, p.Attachments)
	html, images := security.SanitizeMailHTML(p.BodyHTML, cids)
	if html == "" && p.BodyText != "" {
		html = security.PlainTextToHTML(p.BodyText)
	}
	snippet := mailproto.MakeSnippet(p.BodyText, p.BodyHTML, 140)
	return receivedBody{parts: parts, names: names, Original: content.Original{
		Parsed: p, SHA: sha, Size: size, HTML: html, Snippet: snippet, HasRemoteImages: images, HasAttachments: len(names) > 0,
		Digest: mailsignal.ComputeDigest(p.Sender.Email, snippet, p.RawHeaders, p.BodyText, html),
	}}
}

// 同一邮件编号还可能对应另一封邮件。只在同一邮箱和目录内匹配，额外核对信封、发件时间及原有正文。
func (body receivedBody) matchOriginal(tx *sql.Tx, in IngestInput, id string) (bool, error) {
	p := body.Parsed
	if body.SHA == "" || p == nil || p.RFCMessageID == "" || p.Sender.Email == "" || strings.TrimSpace(p.BodyText) == "" && len(p.Attachments) == 0 {
		return false, nil
	}
	var thread, oldText, subject string
	var partial bool
	var files int
	err := tx.QueryRow(`SELECT m.thread_id,m.body_text,m.subject,(p.text_only OR p.incomplete),
 (SELECT count(*) FROM attachments WHERE message_id=m.id) FROM messages m JOIN pst_messages p ON p.message_id=m.id
 WHERE m.id=? AND m.account_id=? AND m.folder=? AND m.rfc_message_id=? AND m.sender_email=? COLLATE NOCASE
 AND m.sent_at/1000=? AND (p.pending_box='' OR (p.pending_box=? AND m.folder=p.folder_id))
 AND (NOT p.incomplete OR (SELECT count(*) FROM attachments WHERE message_id=m.id)<?) AND `+pendingImport,
		id, in.AccountID, in.Folder, strings.Trim(strings.TrimSpace(p.RFCMessageID), "<>"), p.Sender.Email, p.SentAt.Unix(), in.RemoteMailboxID, len(body.parts)).Scan(&thread, &oldText, &subject, &partial, &files)
	if err == sql.ErrNoRows || err == nil && !content.SameSubject(subject, p.Subject) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !partial {
		original := strings.Join(strings.Fields(p.BodyText), " ")
		previous := strings.Join(strings.Fields(oldText), " ")
		// 客户端会重建 MIME 和改写换行。完整副本要求正文与所有附件一一对应。
		if original != previous || files != len(p.Attachments) {
			return false, nil
		}
		hashes := make([]string, len(p.Attachments))
		for i, part := range p.Attachments {
			digest := sha256.Sum256(part.Data)
			hashes[i] = hex.EncodeToString(digest[:])
		}
		return content.IncludesAttachments(tx, id, hashes)
	}
	if !content.MatchesText(oldText, p.BodyText, p.BodyHTML) || !content.CompleteParts(p, 0) {
		return false, nil
	}
	hashes := make([]string, len(body.parts))
	for i, part := range body.parts {
		hashes[i] = part.sha
	}
	settings := config.DefaultAppSettings()
	if in.profileDir != "" {
		settings = config.LoadProfileSettings(in.profileDir)
	}
	if settings.PhishingCheckEnabled && in.Folder != "sent" && in.Folder != "drafts" {
		body.SecurityJSON = content.SecurityJSON(p)
	}
	body.MeetingJSON = content.MeetingJSON(p, in.AccountEmail)
	return body.Replace(tx, id, thread, hashes, func() error {
		if _, err := tx.Exec("UPDATE pst_messages SET text_only=0,incomplete=0 WHERE message_id=?", id); err != nil {
			return err
		}
		return insertIngestedAuxRows(tx, id, p, body.parts, body.names, nil, time.Now().UnixMilli())
	})
}

// 按编号找到唯一候选时才读取原件，PEEK 避免改变线上已读状态。
func (t *pstTransfer) existingOriginal(ctx context.Context, m pstMessage, uid imap.UID) (*receivedBody, error) {
	var raw []byte
	section := &imap.FetchItemBodySection{Peek: true}
	err := streamIMAPSection(ctx, t.cli, uid, section, maxFetchTimeout, 100<<20, func(r io.Reader) error {
		var readErr error
		raw, readErr = io.ReadAll(r)
		return readErr
	})
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if isConnectionLevelError(err) {
			return nil, apperr.New(apperr.CodeNetworkOffline, "暂时无法核对邮箱中的邮件，请稍后重试")
		}
		return nil, errImportConflict
	}
	digest := sha256.Sum256(raw)
	sha := hex.EncodeToString(digest[:])
	if sameUpload(t.blobs, m.sha, sha, m.rfc) {
		return nil, nil
	}
	p, err := mailproto.ParseCompleteMessage(raw)
	if err != nil || p == nil || strings.Trim(strings.TrimSpace(p.RFCMessageID), "<>") != m.rfc {
		return nil, errImportConflict
	}
	if !m.incomplete && !m.textOnly {
		return &receivedBody{Original: content.Original{Parsed: p, SHA: sha}}, nil
	}
	body := prepareReceivedBody(t.blobs, m.id, IngestInput{Parsed: p, RawBytes: raw})
	if body.SHA == "" {
		return nil, errPSTStore
	}
	return &body, nil
}
