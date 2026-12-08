package mailimport

import (
	"database/sql"
	"strings"
	"sync"
)

// dedupIndex 在导入启动时预加载目标账户已有 rfc_message_id 与 raw_blob_sha256，
// 避免每封邮件重复查询 SQLite，并在单次导入批次内防重。
type dedupIndex struct {
	mu      sync.RWMutex
	enabled bool
	rfcSet  map[string]struct{}
	shaSet  map[string]struct{}
}

func loadDedupIndex(db *sql.DB, accountID string, enabled bool) (*dedupIndex, error) {
	idx := &dedupIndex{
		enabled: enabled,
		rfcSet:  make(map[string]struct{}),
		shaSet:  make(map[string]struct{}),
	}
	if !enabled || db == nil {
		return idx, nil
	}
	rows, err := db.Query(`SELECT rfc_message_id, raw_blob_sha256 FROM messages WHERE account_id = ?`, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var rfcID, rawSHA string
		if rows.Scan(&rfcID, &rawSHA) == nil {
			if k := normalizeRFCKey(rfcID); k != "" {
				idx.rfcSet[k] = struct{}{}
			}
			if s := strings.ToLower(strings.TrimSpace(rawSHA)); s != "" {
				idx.shaSet[s] = struct{}{}
			}
		}
	}
	return idx, rows.Err()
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

// CheckAndMark 在单写协程提交前做权威判重并登记，返回 true 表示已重复应跳过。
func (d *dedupIndex) CheckAndMark(rfcID, rawSHA string) bool {
	if d == nil || !d.enabled {
		return false
	}
	rfcKey := normalizeRFCKey(rfcID)
	shaKey := strings.ToLower(strings.TrimSpace(rawSHA))

	d.mu.Lock()
	defer d.mu.Unlock()
	if rfcKey != "" {
		if _, ok := d.rfcSet[rfcKey]; ok {
			return true
		}
	}
	if shaKey != "" {
		if _, ok := d.shaSet[shaKey]; ok {
			return true
		}
	}
	if rfcKey != "" {
		d.rfcSet[rfcKey] = struct{}{}
	}
	if shaKey != "" {
		d.shaSet[shaKey] = struct{}{}
	}
	return false
}
