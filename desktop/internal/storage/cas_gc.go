package storage

import (
	"database/sql"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func DirSizeBytes(root string) int64 {
	var total int64
	_ = filepath.WalkDir(root, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if info, statErr := d.Info(); statErr == nil && info.Size() > 0 {
			total += info.Size()
		}
		return nil
	})
	return total
}

// CleanOrphanBlobs 扫描并回收不再被 messages / outbox_jobs / attachments 引用的孤儿 CAS 文件。
func (b *BlobStore) CleanOrphanBlobs(db *sql.DB) (int64, error) {
	if db == nil {
		return 0, nil
	}
	b.rawWriteMu.Lock()
	defer b.rawWriteMu.Unlock()
	// 编辑中的新上传保留一天。替换签名后，旧草稿和本地发件副本仍可引用原图。
	_, err := db.Exec(`DELETE FROM draft_inline_images AS img
		WHERE draft_id='' AND id GLOB 'simg-*' AND created_at < ?
		AND NOT EXISTS (SELECT 1 FROM accounts WHERE instr(signature_html, '/omnimail-cid/' || img.id))
		AND NOT EXISTS (SELECT 1 FROM drafts WHERE instr(body_html, '/omnimail-cid/' || img.id))
		AND NOT EXISTS (SELECT 1 FROM messages WHERE id GLOB 'outmsg-*'
			AND instr(body_html_sanitized, '/omnimail-cid/' || img.id))`, time.Now().Add(-24*time.Hour).UnixMilli())
	if err != nil {
		return 0, err
	}
	rawRefs := make(map[string]struct{})
	rows, err := db.Query(`SELECT raw_blob_sha256 FROM messages WHERE raw_blob_sha256 != ''
		UNION SELECT raw_mime_sha256 FROM outbox_jobs WHERE raw_mime_sha256 != ''`)
	if err == nil {
		for rows.Next() {
			var h string
			if rows.Scan(&h) == nil {
				rawRefs[strings.ToLower(h)] = struct{}{}
			}
		}
		_ = rows.Close()
	}

	attRefs := make(map[string]struct{})
	aRows, err := db.Query(`SELECT blob_sha256 FROM attachments WHERE blob_sha256 != '' AND status = 'ready'
		UNION SELECT blob_sha256 FROM draft_inline_images WHERE blob_sha256 != ''`)
	if err == nil {
		for aRows.Next() {
			var h string
			if aRows.Scan(&h) == nil {
				attRefs[strings.ToLower(h)] = struct{}{}
			}
		}
		_ = aRows.Close()
	}
	if err := b.collectDraftAttachmentRefs(db, attRefs); err != nil {
		return 0, err
	}

	var freed int64
	_ = filepath.WalkDir(b.RawDir(), func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() || !strings.HasSuffix(d.Name(), ".eml.zst") {
			return nil
		}
		sha := strings.TrimSuffix(strings.ToLower(d.Name()), ".eml.zst")
		if _, ok := rawRefs[sha]; !ok {
			if info, err := d.Info(); err == nil {
				if os.Remove(path) == nil {
					freed += info.Size()
				}
			}
		}
		return nil
	})

	_ = filepath.WalkDir(b.AttachmentsDir(), func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil || d.IsDir() || strings.HasPrefix(d.Name(), ".") {
			return nil
		}
		sha := strings.ToLower(d.Name())
		if _, ok := attRefs[sha]; !ok {
			if info, err := d.Info(); err == nil {
				if os.Remove(path) == nil {
					freed += info.Size()
				}
			}
		}
		return nil
	})
	return freed, nil
}

func (b *BlobStore) collectDraftAttachmentRefs(db interface {
	Query(string, ...any) (*sql.Rows, error)
}, attRefs map[string]struct{}) error {
	rows, err := db.Query(`SELECT attachments_json FROM drafts WHERE attachments_json != '' AND attachments_json != '[]'`)
	if err != nil {
		return err
	}
	defer rows.Close()

	attDir := filepath.Clean(b.AttachmentsDir())
	type draftAttPath struct {
		FilePath string `json:"filePath"`
	}
	for rows.Next() {
		var rawJSON string
		if err := rows.Scan(&rawJSON); err != nil {
			return err
		}
		var items []draftAttPath
		if err := json.Unmarshal([]byte(rawJSON), &items); err != nil {
			return err
		}
		for _, item := range items {
			trimmed := strings.TrimSpace(item.FilePath)
			if trimmed == "" {
				continue
			}
			clean := filepath.Clean(trimmed)
			if rel, relErr := filepath.Rel(attDir, clean); relErr == nil && rel != "." && !strings.HasPrefix(rel, "..") {
				attRefs[strings.ToLower(filepath.Base(clean))] = struct{}{}
			}
		}
	}
	return rows.Err()
}
