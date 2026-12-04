package mailrepair

import (
	"database/sql"
	"strings"

	"omnimail/internal/mailproto"
	"omnimail/internal/security"
	"omnimail/internal/storage"
)

// repairEmptyContentIDBodies 从本地 CAS 原始 .eml.zst 自动恢复早期因正文段附带 Content-ID 而被漏解析的存量空正文邮件。
func repairEmptyContentIDBodies(db *sql.DB, blobs *storage.BlobStore) error {
	if db == nil || blobs == nil {
		return nil
	}
	rows, err := db.Query(`
		SELECT id, raw_blob_sha256 FROM messages
		WHERE raw_blob_sha256 != ''
		  AND TRIM(body_text) = ''
		  AND TRIM(body_html_sanitized) = ''`)
	if err != nil {
		return err
	}
	var ids, shas []string
	for rows.Next() {
		var id, sha string
		if rows.Scan(&id, &sha) == nil {
			ids, shas = append(ids, id), append(shas, sha)
		}
	}
	rows.Close()
	for i := range ids {
		RebuildEmptyBodyFromBlob(db, blobs, ids[i], shas[i])
	}
	return nil
}

// RebuildEmptyBodyFromBlob 从本地 .eml.zst 重解析单封空正文邮件，回填正文、摘要、外链图标记与全文检索索引。
func RebuildEmptyBodyFromBlob(db *sql.DB, blobs *storage.BlobStore, msgID, rawSHA string) bool {
	if db == nil || blobs == nil || msgID == "" || rawSHA == "" {
		return false
	}
	rawBytes, err := blobs.GetRawEML(rawSHA)
	if err != nil || len(rawBytes) == 0 {
		return false
	}
	parsed, err := mailproto.ParseRawMessage(rawBytes)
	if err != nil || parsed == nil {
		return false
	}
	bodyText := strings.TrimSpace(parsed.BodyText)
	rawHTML := strings.TrimSpace(parsed.BodyHTML)
	if bodyText == "" && rawHTML == "" {
		return false
	}
	sanitized, hasRemote := security.SanitizeMailHTML(rawHTML, loadMessageCIDs(db, msgID))
	if sanitized == "" && bodyText != "" {
		sanitized = security.PlainTextToHTML(bodyText)
	}
	if bodyText == "" && sanitized != "" {
		bodyText = mailproto.StripHTMLToText(sanitized)
	}
	snippet := mailproto.MakeSnippet(bodyText, sanitized, 140)
	remInt := 0
	if hasRemote {
		remInt = 1
	}
	if _, err := db.Exec(`
		UPDATE messages
		SET body_text = ?,
		    body_html_sanitized = ?,
		    snippet = CASE WHEN TRIM(snippet) = '' THEN ? ELSE snippet END,
		    has_remote_images = CASE WHEN ? = 1 THEN 1 ELSE has_remote_images END
		WHERE id = ?`, bodyText, sanitized, snippet, remInt, msgID); err != nil {
		return false
	}
	_, _ = db.Exec(`UPDATE messages_fts SET body_text = ? WHERE message_id = ?`, bodyText, msgID)
	// 清理早期把带 Content-ID 的 text/plain 或 text/html 正文误存的 inline 附件记录。
	_, _ = db.Exec(`
		DELETE FROM attachments
		WHERE message_id = ? AND is_inline = 1 AND LOWER(mime_type) IN ('text/plain', 'text/html')`, msgID)
	return true
}
