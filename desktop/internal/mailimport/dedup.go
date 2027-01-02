package mailimport

import (
	"context"
	"database/sql"
	"strings"
	"sync"

	"omnimail/internal/mailproto"
)

// dedupIndex 在导入启动时预加载目标账户已有 rfc_message_id 与 raw_blob_sha256，
// 避免每封邮件重复查询 SQLite，并在单次导入批次内防重。
type dedupIndex struct {
	mu      sync.RWMutex
	enabled bool
	lastRow int64
	rfcSet  map[string]struct{}
	shaSet  map[string]struct{}
	partial map[string]bool
	legacy  map[string]string
	threads map[string]string
}

// 连续导入同一账户的多个归档时共享判重集合，切换账户时释放上一份索引。
type accountIndex struct {
	accountID string
	index     *dedupIndex
}

func (d RunDeps) dedupFor(ctx context.Context, accountID string, enabled bool) (*dedupIndex, error) {
	if d.previous != nil && d.previous.accountID == accountID && d.previous.index != nil {
		return d.previous.index, nil
	}
	index, err := loadDedupIndex(ctx, d.DB, accountID, enabled)
	if d.previous != nil && err == nil {
		*d.previous = accountIndex{accountID, index}
	}
	return index, err
}

func loadDedupIndex(ctx context.Context, db *sql.DB, accountID string, enabled bool) (*dedupIndex, error) {
	idx := &dedupIndex{
		enabled: enabled,
		rfcSet:  make(map[string]struct{}),
		shaSet:  make(map[string]struct{}),
		partial: make(map[string]bool),
		legacy:  make(map[string]string),
		threads: make(map[string]string),
	}
	if !enabled || db == nil {
		return idx, nil
	}
	// 首次同步可与导入同时进行。保存读取起点，后续在批次写事务内只补查新到的记录。
	if err := db.QueryRowContext(ctx, "SELECT coalesce(max(rowid),0) FROM messages").Scan(&idx.lastRow); err != nil {
		return nil, err
	}
	rows, err := db.QueryContext(ctx, `SELECT m.rfc_message_id,m.raw_blob_sha256,m.thread_id,
 CASE WHEN m.rfc_message_id='' AND m.folder='archive' AND m.remote_uid=0 AND m.remote_mailbox_id='' AND m.remote_msg_id='' AND p.message_id IS NULL THEN substr(m.raw_headers,1,65536) ELSE '' END,
 coalesce((p.text_only OR p.incomplete) AND p.pending_box='' AND m.remote_uid=0 AND m.remote_mailbox_id='',0),
 CASE WHEN m.folder='archive' AND m.remote_uid=0 AND m.remote_mailbox_id='' AND m.remote_msg_id='' AND p.message_id IS NULL THEN m.id ELSE '' END,
 CASE WHEN p.kind='pst' AND (m.rfc_message_id='' OR m.rfc_message_id LIKE 'local.%@omnimail.invalid') THEN p.fingerprint ELSE '' END,m.id
 FROM messages m LEFT JOIN pst_messages p ON p.message_id=m.id WHERE m.account_id=?`, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var rfcID, rawSHA, threadID, headers, id, pstKey, msgID string
		var partial bool
		if err := rows.Scan(&rfcID, &rawSHA, &threadID, &headers, &partial, &id, &pstKey, &msgID); err != nil {
			return nil, err
		}
		idx.legacyKey("pst:", pstKey, msgID)
		if headers != "" {
			values := mailproto.ExtractRawHeaderValues(headers, "Message-ID")
			if len(values) == 1 {
				rfcID = mailproto.ArchiveMessageID(values[0])
			}
		}
		if id != "" {
			idx.legacyKey("sha:", rawSHA, id)
			idx.legacyKey("id:", normalizeRFCKey(rfcID), id)
		}
		if partial && rfcID != "" {
			idx.partial[normalizeRFCKey(rfcID)] = true
		}
		idx.rememberThread(rfcID, threadID)
		idx.add(rfcID, rawSHA)
	}
	return idx, rows.Err()
}

// 旧版没有来源记录。若多封归档邮件命中了同一个标识，保留它们各自的位置。
func (d *dedupIndex) legacyKey(prefix, key, id string) {
	if key == "" {
		return
	}
	if _, ok := d.legacy[prefix+key]; ok {
		id = ""
	}
	d.legacy[prefix+key] = id
}

func (d *dedupIndex) refresh(tx *sql.Tx, accountID string) error {
	if d == nil || !d.enabled {
		return nil
	}
	var latest int64
	if err := tx.QueryRow("SELECT coalesce(max(rowid),0) FROM messages").Scan(&latest); err != nil {
		return err
	}
	if latest <= d.lastRow {
		return nil
	}
	rows, err := tx.Query("SELECT rfc_message_id,raw_blob_sha256,thread_id FROM messages NOT INDEXED WHERE rowid>? AND account_id=?", d.lastRow, accountID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id, sha, threadID string
		if err := rows.Scan(&id, &sha, &threadID); err != nil {
			return err
		}
		d.rememberThread(id, threadID)
		d.markImported(id, sha)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	d.lastRow = latest
	return nil
}

func normalizeRFCKey(raw string) string {
	return strings.ToLower(strings.Trim(strings.TrimSpace(raw), "<>"))
}

// HasSHA 供并发解析 worker 快速预过滤重复原文，避免无谓的 MIME 解码与磁盘压缩。
func (d *dedupIndex) HasSHA(rawSHA string) bool {
	if d == nil || !d.enabled || rawSHA == "" {
		return false
	}
	key := strings.ToLower(strings.TrimSpace(rawSHA))
	d.mu.RLock()
	_, ok := d.shaSet[key]
	d.mu.RUnlock()
	return ok
}

// HasRFC 供并发解析 worker 快速预过滤重复 Message-ID。
func (d *dedupIndex) HasRFC(rfcID string) bool {
	if d == nil || !d.enabled {
		return false
	}
	key := normalizeRFCKey(rfcID)
	if key == "" {
		return false
	}
	d.mu.RLock()
	_, ok := d.rfcSet[key]
	d.mu.RUnlock()
	return ok
}

// 旧版的归档没有完整度标记。仅在新副本带有附件时准备内容，由写入事务核对原件。
func (d *dedupIndex) needsContent(opts prepareOptions, id string, attachments int) bool {
	if !opts.completeCopy {
		return false
	}
	key := normalizeRFCKey(id)
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.partial[key] || opts.keepFolders && attachments > 0 && d.legacy["id:"+key] != ""
}

// 只有写协程更新索引，单封写入失败时保留后续来源的重试机会。
func (d *dedupIndex) markImported(rfcID, rawSHA string) {
	if d == nil || !d.enabled {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.add(rfcID, rawSHA)
}

func (d *dedupIndex) add(rfcID, rawSHA string) {
	if key := normalizeRFCKey(rfcID); key != "" {
		d.rfcSet[key] = struct{}{}
	}
	if key := strings.ToLower(strings.TrimSpace(rawSHA)); key != "" {
		d.shaSet[key] = struct{}{}
	}
}
