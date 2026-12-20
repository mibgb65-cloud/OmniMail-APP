package storage

import (
	"database/sql"
	"os"
)

// 配额为零时保留全部缓存，手动清理由 ClearAllAttachmentCache 单独触发。
func (b *BlobStore) EnforceAttachmentLimit(db *sql.DB, limitBytes int64) (int64, error) {
	if limitBytes <= 0 {
		return 0, nil
	}
	return b.trimAttachmentCache(db, limitBytes)
}

func (b *BlobStore) ClearAllAttachmentCache(db *sql.DB) (int64, error) {
	return b.trimAttachmentCache(db, 0)
}

type cachedBlob struct {
	sha            string
	size, accessed int64
}

// 同一个文件只占一次空间。正文、草稿和没有其他来源的文件都不参与淘汰。
func (b *BlobStore) trimAttachmentCache(db *sql.DB, limit int64) (int64, error) {
	if db == nil {
		return 0, nil
	}
	rows, err := db.Query(`SELECT blob_sha256,MAX(size_bytes),MAX(last_access_at) FROM attachments
 WHERE status='ready' AND blob_sha256<>'' AND blob_sha256 NOT IN (SELECT blob_sha256 FROM draft_inline_images)
 GROUP BY blob_sha256 HAVING MAX(is_inline)=0 ORDER BY MAX(last_access_at),MAX(size_bytes) DESC`)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	var list []cachedBlob
	var size int64
	for rows.Next() {
		var entry cachedBlob
		if err = rows.Scan(&entry.sha, &entry.size, &entry.accessed); err != nil {
			return 0, err
		}
		size += entry.size
		list = append(list, entry)
	}
	if err = rows.Err(); err != nil {
		return 0, err
	}
	var freed int64
	for _, entry := range list {
		if limit > 0 && size <= limit {
			break
		}
		n, err := b.evictAttachment(db, entry)
		if err != nil {
			return freed, err
		}
		freed += n
		size -= entry.size
	}
	return freed, nil
}

func (b *BlobStore) evictAttachment(db *sql.DB, entry cachedBlob) (int64, error) {
	path, err := b.AttachmentPath(entry.sha)
	if err != nil {
		return 0, err
	}
	tx, err := db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	// 计算候选名单后，用户可能又打开了附件，或把同一个文件插入了草稿。
	rows, err := tx.Query(`SELECT a.is_inline=1 OR a.last_access_at>? OR EXISTS (
  SELECT 1 FROM draft_inline_images d WHERE d.blob_sha256=a.blob_sha256),
  (acc.protocol='imap' AND m.remote_uid>0 AND m.remote_mailbox_id<>'') OR
  (acc.protocol='jmap' AND a.remote_blob_id<>''),m.raw_blob_sha256
 FROM attachments a JOIN messages m ON m.id=a.message_id
 JOIN accounts acc ON acc.id=m.account_id
 WHERE a.status='ready' AND a.blob_sha256=?`, entry.accessed, entry.sha)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	found := false
	for rows.Next() {
		var protected, remote bool
		var raw string
		if err = rows.Scan(&protected, &remote, &raw); err != nil {
			return 0, err
		}
		if protected {
			return 0, nil
		}
		if !remote {
			original, err := b.RawPath(raw)
			if err != nil {
				return 0, nil
			}
			if info, err := os.Stat(original); err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
				return 0, nil
			}
		}
		found = true
	}
	if err = rows.Err(); err != nil || !found {
		return 0, err
	}
	// 转发和粘贴的普通附件也可能与缓存共用文件，删除前在事务内复核草稿引用。
	draftRefs := make(map[string]struct{})
	if err := b.collectDraftAttachmentRefs(tx, draftRefs); err != nil {
		return 0, err
	}
	if _, used := draftRefs[entry.sha]; used {
		return 0, nil
	}
	if _, err = tx.Exec(`UPDATE attachments SET status='remote',local_path='' WHERE blob_sha256=? AND status='ready'`, entry.sha); err != nil {
		return 0, err
	}
	freed := entry.size
	if err = os.Remove(path); os.IsNotExist(err) {
		freed = 0
	} else if err != nil {
		return 0, err
	}
	return freed, tx.Commit()
}
