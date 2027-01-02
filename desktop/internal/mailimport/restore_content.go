package mailimport

import (
	"database/sql"
	"time"

	"omnimail/internal/mailfolders"
	"omnimail/internal/mailfolders/importpath"
	"omnimail/internal/mailimport/content"
)

// 再次导入时，若找到了同一封邮件的完整版本，保留用户整理过的目录、标记、标签和会话。
// 只更新可确认身份且尚未同步的导入邮件，原有附件必须全部包含在新副本内。
func (m preparedMessage) restoreContent(tx *sql.Tx, tree *mailfolders.ImportTree, uploadPST bool) (bool, error) {
	if m.parsed == nil || m.parsed.MIMEIncomplete || m.parsed.Sender.Email == "" || m.parsed.BodyText == "" && m.sanitized == "" && len(m.attachments) == 0 {
		return false, nil
	}
	// “导入并上传”仅针对本次选中的 PST。已整理过或来自其他来源的邮件只在本机补齐。
	var id, thread, batch string
	var originalFolder, subject, priorSHA string
	err := tx.QueryRow(`SELECT min(m.id),m.thread_id,CASE WHEN ? AND (m.folder<>p.folder_id OR p.kind<>'pst') THEN p.job_id ELSE ? END,
 CASE WHEN p.text_only AND p.folder_id=m.folder THEN m.folder ELSE '' END,m.subject,m.raw_blob_sha256
 FROM messages m INDEXED BY idx_msg_rfc_id JOIN pst_messages p ON p.message_id=m.id
 WHERE m.account_id=? AND m.rfc_message_id=? AND m.remote_uid=0 AND m.remote_mailbox_id='' AND m.remote_msg_id=''
 AND m.sender_email=? COLLATE NOCASE AND m.sent_at/1000=?
 AND (NOT p.incomplete OR (SELECT count(*) FROM attachments WHERE message_id=m.id)<?)
 AND (p.incomplete OR p.text_only) AND p.pending_box='' HAVING count(*)=1`,
		uploadPST, tree.Job, tree.Account, m.rfcClean, m.parsed.Sender.Email, m.sentMs/1000, len(m.attachments)).Scan(&id, &thread, &batch, &originalFolder, &subject, &priorSHA)
	if err == sql.ErrNoRows || err == nil && !content.SameSubject(subject, m.parsed.Subject) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if m.original != nil && (id != m.restoreID || priorSHA != m.restoreSHA) {
		return false, nil
	}
	ok, err := m.replaceContent(tx, id, thread, batch)
	if ok && err == nil && !uploadPST && mailfolders.IsStandardTarget(originalFolder) && m.path != "" && importpath.Role(m.path) != originalFolder {
		err = m.restoreFolder(tx, tree, id)
	}
	if ok && err == nil && m.original != nil {
		return true, m.original.Bind(tx, id)
	}
	return ok, err
}

// 首次整理旧归档时，只有信封、日期和正文均相符，且新原件能多带回附件时才替换内容。
func (m preparedMessage) restoreLegacyFiles(tx *sql.Tx, id, job string) error {
	if m.parsed == nil || m.parsed.MIMEIncomplete || m.parsed.Sender.Email == "" || m.parsed.BodyText == "" || m.flags.textOnly || m.flags.incomplete {
		return nil
	}
	var thread string
	err := tx.QueryRow(`SELECT thread_id FROM messages WHERE id=? AND to_json=? AND cc_json=? AND bcc_json=?
 AND body_html_sanitized=? AND (SELECT count(*) FROM attachments WHERE message_id=?)<?`,
		id, m.toJSON, m.ccJSON, m.bccJSON, m.sanitized, id, len(m.attachments)).Scan(&thread)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return err
	}
	_, err = m.replaceContent(tx, id, thread, job)
	return err
}

func (m preparedMessage) replaceContent(tx *sql.Tx, id, thread, job string) (bool, error) {
	hashes := make([]string, len(m.attachments))
	for i, part := range m.attachments {
		hashes[i] = part.sha
	}
	original := content.Original{
		Parsed: m.parsed, SHA: m.rawSHA, HTML: m.sanitized, Snippet: m.snippet, Size: m.sizeBytes,
		HasAttachments: len(m.attNames) > 0, HasRemoteImages: m.hasRemoteImg,
		SecurityJSON: m.securityJSON, MeetingJSON: m.meetingJSON, Digest: m.digest,
	}
	return original.Replace(tx, id, thread, hashes, func() error {
		kind, key := m.origin()
		if _, err := tx.Exec(`UPDATE pst_messages SET text_only=0,incomplete=0,kind=?,fingerprint=?,job_id=? WHERE message_id=?`, kind, key, job, id); err != nil {
			return err
		}
		m.msgID = id
		if err := insertImportedAux(tx, m, nil, time.Now().UnixMilli()); err != nil {
			return err
		}
		return insertImportedSearch(tx, []preparedMessage{m})
	})
}
