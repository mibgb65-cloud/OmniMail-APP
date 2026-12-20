package syncer

import (
	"database/sql"
	"path"
	"strings"

	"omnimail/internal/apperr"
	"omnimail/internal/jmap"
	"omnimail/internal/mailproto"
)

func (s *jmapSync) ingest(email jmap.Email, source IngestSource) error {
	if email.ID == "" {
		return apperr.New(apperr.CodeConnFailed, "JMAP 邮件缺少远端标识")
	}
	var skip bool
	if err := s.db().QueryRowContext(s.ctx, `SELECT EXISTS(SELECT 1 FROM imap_op_queue
		WHERE account_id=? AND remote_msg_id=? AND op_type='delete_perm')
		OR EXISTS(SELECT 1 FROM messages WHERE account_id=? AND remote_msg_id=?)`,
		s.acc.ID, email.ID, s.acc.ID, email.ID).Scan(&skip); err != nil {
		return err
	}
	if skip {
		return nil
	}
	mailbox, folder := s.selectMailbox(email.MailboxIDs)
	parsed := parsedJMAPEmail(email)
	s.loadJMAPCalendar(email, parsed)
	s.cacheJMAPInlineImages(parsed)
	msgID, created, err := IngestMessage(s.db(), s.w.sess.Blobs, s.w.hooks, IngestInput{
		Source: source, AccountID: s.acc.ID, AccountEmail: s.acc.Email,
		RemoteMsgID: email.ID, RemoteBlobID: email.BlobID, RemoteThreadID: email.ThreadID,
		RemoteMailboxID: s.localMailboxID(mailbox), Folder: folder, ReceivedAt: email.ReceivedAt,
		IsUnread: !email.Keywords["$seen"], IsStarred: email.Keywords["$flagged"], SizeBytes: email.Size,
		Parsed:    parsed,
		onCreated: s.onCreated,
		onUpdated: func(id string) { s.delta.UpdatedIDs = append(s.delta.UpdatedIDs, id) },
	})
	if err == nil && created {
		s.delta.AddedIDs = append(s.delta.AddedIDs, msgID)
	}
	return err
}

func parsedJMAPEmail(e jmap.Email) *mailproto.ParsedEmail {
	addresses := func(input []jmap.Address) []mailproto.EmailAddress {
		out := make([]mailproto.EmailAddress, 0, len(input))
		for _, a := range input {
			out = append(out, mailproto.EmailAddress{Name: a.Name, Email: a.Email})
		}
		return out
	}
	first := func(ss []string) string {
		if len(ss) > 0 {
			return ss[0]
		}
		return ""
	}
	body := func(parts []jmap.BodyPart) string {
		var out []string
		for _, part := range parts {
			out = append(out, e.BodyValues[part.PartID].Value)
		}
		return strings.Join(out, "\n")
	}
	p := &mailproto.ParsedEmail{
		RFCMessageID: first(e.MessageID), InReplyTo: first(e.InReplyTo), References: e.References,
		Subject: e.Subject, SentAt: e.SentAt, ReplyTo: addresses(e.ReplyTo), To: addresses(e.To), Cc: addresses(e.CC), Bcc: addresses(e.BCC),
		BodyText: body(e.TextBody), BodyHTML: body(e.HTMLBody),
	}
	if len(e.From) > 0 {
		p.Sender = mailproto.EmailAddress{Name: e.From[0].Name, Email: e.From[0].Email}
	}
	if p.BodyText == "" {
		p.BodyText = mailproto.StripHTMLToText(p.BodyHTML)
		if p.BodyText == "" {
			p.BodyText = e.Preview
		}
	}
	setJMAPCalendar(e, p, nil)
	for _, att := range e.Attachments {
		if att.BlobID == "" {
			continue
		}
		name := path.Base(strings.ReplaceAll(att.Name, "\\", "/"))
		if name == "." || name == "/" || name == ".." {
			name = "attachment"
		}
		ext, kind := mailproto.ClassifyAttachmentKind(name, att.Type)
		p.Attachments = append(p.Attachments, mailproto.ParsedAttachment{
			PartID: att.PartID, Filename: name, Ext: ext, MimeType: att.Type, ContentID: att.CID,
			IsInline: strings.EqualFold(att.Disposition, "inline"), Kind: kind,
			RemoteBlobID: att.BlobID, RemoteSize: max(att.Size, 0),
		})
	}
	return p
}

func (s *jmapSync) updateKnown(tx *sql.Tx, e jmap.Email) (bool, error) {
	var id, threadID string
	err := tx.QueryRowContext(s.ctx, `SELECT id,thread_id FROM messages WHERE account_id=? AND remote_msg_id=?`,
		s.acc.ID, e.ID).Scan(&id, &threadID)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	mailbox, folder := s.selectMailbox(e.MailboxIDs)
	// 用户在拉取过程中可能新建离线操作；不覆盖尚未被远端确认的本地修改。
	const nextUnread = `CASE WHEN EXISTS(SELECT 1 FROM imap_op_queue WHERE message_id=?1 AND op_type IN ('mark_read','mark_unread')) THEN is_unread ELSE ?2 END`
	const nextStar = `CASE WHEN EXISTS(SELECT 1 FROM imap_op_queue WHERE message_id=?1 AND op_type IN ('star','unstar')) THEN is_starred ELSE ?3 END`
	const nextFolder = `CASE WHEN snooze_until>0 OR EXISTS(SELECT 1 FROM imap_op_queue WHERE message_id=?1 AND op_type='move') THEN folder ELSE ?4 END`
	res, err := tx.ExecContext(s.ctx, `UPDATE messages SET is_unread=`+nextUnread+`, is_starred=`+nextStar+`,
		folder=`+nextFolder+`, remote_mailbox_id=?5 WHERE id=?1 AND
		(is_unread<>`+nextUnread+` OR is_starred<>`+nextStar+` OR folder<>`+nextFolder+` OR remote_mailbox_id<>?5)`,
		id, !e.Keywords["$seen"], e.Keywords["$flagged"], folder, s.localMailboxID(mailbox))
	if err != nil {
		return true, err
	}
	n, err := res.RowsAffected()
	if err != nil || n == 0 {
		return true, err
	}
	err = mailproto.RefreshThreadStats(tx, threadID)
	if err == nil {
		s.delta.UpdatedIDs = append(s.delta.UpdatedIDs, id)
	}
	return true, err
}

func (s *jmapSync) removeKnown(tx *sql.Tx, id string) error {
	var localID, threadID string
	err := tx.QueryRowContext(s.ctx, `SELECT id,thread_id FROM messages WHERE account_id=? AND remote_msg_id=?`,
		s.acc.ID, id).Scan(&localID, &threadID)
	if err != nil && err != sql.ErrNoRows {
		return err
	}
	if _, err := tx.ExecContext(s.ctx, `DELETE FROM imap_op_queue WHERE account_id=? AND remote_msg_id=?`, s.acc.ID, id); err != nil {
		return err
	}
	if localID == "" {
		return nil
	}
	res, err := tx.ExecContext(s.ctx, `DELETE FROM messages WHERE id=?`, localID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n == 0 {
		return err
	}
	if _, err := tx.ExecContext(s.ctx, `DELETE FROM messages_fts WHERE message_id=?`, localID); err != nil {
		return err
	}
	if err := mailproto.RefreshThreadStats(tx, threadID); err != nil {
		return err
	}
	s.delta.RemovedIDs = append(s.delta.RemovedIDs, localID)
	return nil
}
