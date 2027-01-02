// Package content 负责在再次导入或收到 IMAP 原件时补齐已经确认属于同一封邮件的本机副本。
package content

import (
	"database/sql"
	"encoding/json"
	"strings"

	"omnimail/internal/mailproto"
	"omnimail/internal/mailsignal"
	"omnimail/internal/storage"
)

// Original 使用解析和净化后的内容，保留原记录的位置、标记、会话和标签。
type Original struct {
	Parsed                          *mailproto.ParsedEmail
	SHA, HTML, Snippet              string
	Size                            int64
	HasRemoteImages, HasAttachments bool
	SecurityJSON, MeetingJSON       string
	Digest                          mailsignal.Digest
}

// Foxmail 会将主题中的连续空格、制表符和换行合并成一个空格。
func SameSubject(a, b string) bool {
	return a == b || strings.Join(strings.Fields(a), " ") == strings.Join(strings.Fields(b), " ")
}

// IncludesAttachments 按内容和数量核对每份原有附件，包括同一文件的多个副本。
func IncludesAttachments(tx *sql.Tx, id string, hashes []string) (bool, error) {
	for _, hash := range hashes {
		if hash == "" {
			return false, nil
		}
	}
	encoded, err := json.Marshal(hashes)
	if err != nil {
		return false, err
	}
	var loss bool
	err = tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM attachments a WHERE message_id=?
 GROUP BY a.blob_sha256 HAVING a.blob_sha256='' OR count(*)>(SELECT count(*) FROM json_each(?) WHERE value=a.blob_sha256))`, id, string(encoded)).Scan(&loss)
	return !loss, err
}

// Replace 与附件、全文索引及远端位置在同一事务内更新。
func (c Original) Replace(tx *sql.Tx, id, thread string, hashes []string, insertAux func() error) (bool, error) {
	if c.SHA == "" || c.Parsed == nil {
		return false, nil
	}
	if ok, err := IncludesAttachments(tx, id, hashes); err != nil || !ok {
		return false, err
	}
	var err error
	p := c.Parsed
	to, _ := json.Marshal(p.To)
	cc, _ := json.Marshal(p.Cc)
	bcc, _ := json.Marshal(p.Bcc)
	refs, _ := json.Marshal(p.References)
	if _, err = tx.Exec(`UPDATE messages SET subject=?,body_text=?,body_html_sanitized=?,snippet=?,raw_headers=?,raw_blob_sha256=?,size_bytes=?,
 has_attachments=?,has_remote_images=?,security_json=?,meeting_invite_json=?,sender_name=?,to_json=?,cc_json=?,bcc_json=?,in_reply_to=?,references_json=? WHERE id=?`,
		p.Subject, p.BodyText, c.HTML, c.Snippet, p.RawHeaders, c.SHA, c.Size, c.HasAttachments, c.HasRemoteImages, c.SecurityJSON, c.MeetingJSON,
		p.Sender.Name, string(to), string(cc), string(bcc), strings.Trim(strings.TrimSpace(p.InReplyTo), "<>"), string(refs), id); err != nil {
		return false, err
	}
	if _, err = tx.Exec(`DELETE FROM attachments WHERE message_id=?`, id); err != nil {
		return false, err
	}
	if _, err = tx.Exec(`DELETE FROM messages_fts WHERE message_id=?`, id); err != nil {
		return false, err
	}
	if err = insertAux(); err != nil {
		return false, err
	}
	if err = storage.SaveChatDigest(tx, id, c.Digest.IsAutomated, c.Digest.ChatPreview, c.Digest.RichLayout, mailsignal.DigestVersion); err != nil {
		return false, err
	}
	return true, mailproto.RefreshThreadStats(tx, thread)
}
