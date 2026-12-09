package mailimport

import (
	"database/sql"
	"fmt"
	"strings"
	"sync/atomic"
	"time"
)

var importLabelSeq atomic.Uint64

var importLabelPalette = []string{
	"#2563EB",
	"#4F46E5",
	"#0891B2",
	"#059669",
	"#D97706",
	"#DC2626",
	"#7C3AED",
	"#DB2777",
}

type labelResolver struct {
	byLowerName map[string]string
}

func loadLabelResolver(db *sql.DB) (*labelResolver, error) {
	r := &labelResolver{byLowerName: make(map[string]string)}
	if db == nil {
		return r, nil
	}
	rows, err := db.Query(`SELECT id, name FROM labels`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id, name string
		if rows.Scan(&id, &name) == nil {
			key := strings.ToLower(strings.TrimSpace(name))
			if key != "" {
				r.byLowerName[key] = id
			}
		}
	}
	return r, rows.Err()
}

// ResolveIDsInTx 在当前批处理事务内按名称获取或创建标签，返回去重后的 label_id 列表。
func (r *labelResolver) ResolveIDsInTx(tx *sql.Tx, names []string) []string {
	if r == nil || len(names) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(names))
	ids := make([]string, 0, len(names))
	for _, raw := range names {
		clean := normalizeImportLabelName(raw)
		if clean == "" {
			continue
		}
		key := strings.ToLower(clean)
		id, ok := r.byLowerName[key]
		if !ok {
			id = fmt.Sprintf("lbl-imp-%d-%d", time.Now().UnixMilli()%1_000_000_000, importLabelSeq.Add(1))
			color := pickLabelColor(clean)
			if _, err := tx.Exec(`INSERT OR IGNORE INTO labels(id, name, color) VALUES (?, ?, ?)`, id, clean, color); err == nil {
				var actualID string
				if tx.QueryRow(`SELECT id FROM labels WHERE name = ?`, clean).Scan(&actualID) == nil && actualID != "" {
					id = actualID
				}
				r.byLowerName[key] = id
			} else {
				continue
			}
		}
		if _, dup := seen[id]; !dup {
			seen[id] = struct{}{}
			ids = append(ids, id)
		}
	}
	return ids
}

func normalizeImportLabelName(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	s = strings.Join(strings.Fields(s), " ")
	runes := []rune(s)
	if len(runes) <= 30 {
		return s
	}
	// 优先保留路径末段并截断到 30 字符上限
	if idx := strings.LastIndex(s, "/"); idx >= 0 && idx < len(s)-1 {
		tail := []rune(strings.TrimSpace(s[idx+1:]))
		if len(tail) > 0 && len(tail) <= 30 {
			return string(tail)
		}
		if len(tail) > 30 {
			return string(tail[:30])
		}
	}
	return string(runes[:30])
}

func pickLabelColor(name string) string {
	var h uint32 = 2166136261
	for i := 0; i < len(name); i++ {
		h ^= uint32(name[i])
		h *= 16777619
	}
	return importLabelPalette[int(h)%len(importLabelPalette)]
}
