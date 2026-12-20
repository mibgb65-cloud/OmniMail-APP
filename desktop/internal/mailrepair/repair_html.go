package mailrepair

import (
	"database/sql"
	"fmt"
	"strings"
	"sync"

	"omnimail/internal/mailproto"
	"omnimail/internal/security"
	"omnimail/internal/storage"
)

var (
	lazyCheckMu      sync.Mutex
	lazyCheckedBlobs = make(map[string]struct{})
)

func markLazyRebuildChecked(key string) bool {
	lazyCheckMu.Lock()
	defer lazyCheckMu.Unlock()
	if _, seen := lazyCheckedBlobs[key]; seen {
		return false
	}
	if len(lazyCheckedBlobs) >= 8192 {
		clear(lazyCheckedBlobs)
	}
	lazyCheckedBlobs[key] = struct{}{}
	return true
}

// 首次打开旧空间时只记下候选邮件，避免为显示列表而解压所有历史原件及其附件。
func queueLegacyHTMLStyles(db *sql.DB) error {
	_, err := db.Exec(`
		INSERT OR IGNORE INTO pending_html_repairs(message_id)
		SELECT id FROM messages
		WHERE raw_blob_sha256 != '' AND body_html_sanitized != ''
		  AND (
		    INSTR(LOWER(body_html_sanitized), '<style') = 0
		    OR (INSTR(LOWER(body_html_sanitized), 'background') > 0
		        AND INSTR(body_html_sanitized, 'data-omnimail-bg=') = 0
		        AND INSTR(body_html_sanitized, 'omnimail-css-url:') = 0)
		  )`)
	return err
}

// 从单封邮件的原件重建安全样式。只有读写成功或原文无需修复时才能移除待办标记。
func rebuildMessageHTML(db *sql.DB, blobs *storage.BlobStore, msgID, rawSHA string) (string, bool) {
	if blobs == nil {
		return "", false
	}
	rawBytes, err := blobs.GetRawEML(rawSHA)
	if err != nil || len(rawBytes) == 0 {
		return "", false
	}
	rawHTML := mailproto.ExtractRawBodyHTML(rawBytes)
	if strings.TrimSpace(rawHTML) == "" {
		return "", true
	}
	lowRaw := strings.ToLower(rawHTML)
	if !strings.Contains(lowRaw, "<style") && !strings.Contains(lowRaw, "class=") &&
		!strings.Contains(lowRaw, "scope=") && !strings.Contains(lowRaw, "url(") && !strings.Contains(lowRaw, "background=") {
		return "", true
	}
	sanitized, hasRemote := security.SanitizeMailHTML(rawHTML, loadMessageCIDs(db, msgID))
	if sanitized == "" {
		return "", true
	}
	remInt := 0
	if hasRemote {
		remInt = 1
	}
	_, err = db.Exec(`UPDATE messages SET body_html_sanitized = ?, has_remote_images = CASE WHEN ? = 1 THEN 1 ELSE has_remote_images END WHERE id = ? AND raw_blob_sha256 = ?`,
		sanitized, remInt, msgID, rawSHA)
	return sanitized, err == nil
}

// TryLazyRebuildHTML 按需恢复单封邮件缺失的 <style> 与 class。文件暂不可读时下次打开重试。
func TryLazyRebuildHTML(db *sql.DB, msgID string, strippedBackground bool) string {
	var rawSHA string
	query := `SELECT m.raw_blob_sha256 FROM pending_html_repairs p JOIN messages m ON m.id=p.message_id WHERE p.message_id=?`
	if strippedBackground {
		query = `SELECT raw_blob_sha256 FROM messages WHERE id=?`
	}
	if db == nil || db.QueryRow(query, msgID).Scan(&rawSHA) != nil || rawSHA == "" {
		return ""
	}
	key := fmt.Sprintf("%p|%s|%s", db, msgID, rawSHA)
	if !markLazyRebuildChecked(key) {
		return ""
	}
	rebuilt, checked := rebuildMessageHTML(db, discoverBlobStore(db), msgID, rawSHA)
	if checked {
		_, err := db.Exec(`DELETE FROM pending_html_repairs WHERE message_id=? AND EXISTS (
		  SELECT 1 FROM messages WHERE id=? AND raw_blob_sha256=?)`, msgID, msgID, rawSHA)
		checked = err == nil
	}
	if !checked {
		lazyCheckMu.Lock()
		delete(lazyCheckedBlobs, key)
		lazyCheckMu.Unlock()
	}
	return rebuilt
}

func loadMessageCIDs(db *sql.DB, msgID string) map[string]string {
	rows, err := db.Query(`SELECT id, content_id FROM attachments WHERE message_id = ? AND content_id != ''`, msgID)
	if err != nil {
		return nil
	}
	defer rows.Close()
	out := make(map[string]string)
	for rows.Next() {
		var id, cid string
		if rows.Scan(&id, &cid) == nil {
			if nk := security.NormalizeContentID(cid); nk != "" {
				out[nk] = id
			}
		}
	}
	return out
}
