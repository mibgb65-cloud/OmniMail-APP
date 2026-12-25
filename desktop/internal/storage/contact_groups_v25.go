package storage

import (
	"database/sql"
	"encoding/json"
	"slices"
	"time"

	"omnimail/internal/groupname"
)

const contactGroupsVersion = 25

var presetGroups = []string{"核心项目组", "设计评审", "财务与法务", "外部供应商"}

type contactGroupRow struct {
	id     string
	raw    string
	groups []string
	valid  bool
}

func loadExistingGroupNames(tx *sql.Tx) ([]string, error) {
	rows, err := tx.Query(`SELECT name FROM contact_groups ORDER BY rowid`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	names := []string{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	return names, rows.Err()
}

func loadContactGroupRows(tx *sql.Tx) ([]contactGroupRow, error) {
	rows, err := tx.Query(`SELECT id, groups_json FROM contacts ORDER BY rowid`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []contactGroupRow{}
	for rows.Next() {
		var rec contactGroupRow
		if err := rows.Scan(&rec.id, &rec.raw); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(rec.raw), &rec.groups); err != nil {
			rec.groups = nil
		} else {
			rec.valid = true
		}
		out = append(out, rec)
	}
	return out, rows.Err()
}

// normalizeContactGroups 合并存量大小写别名并保留历史超长分组；leading 仅用于首次迁移的预设。
func normalizeContactGroups(tx *sql.Tx, leading, existing []string, rows []contactGroupRow) ([]string, error) {
	// 部分预览库已安装阈值触发器，v25、v37 写回联系人时就会用到 v44 补齐的列。
	if err := ensureAutomationDirtyColumn(tx); err != nil {
		return nil, err
	}
	all := append(append([]string{}, leading...), existing...)
	for _, rec := range rows {
		if rec.valid {
			all = append(all, rec.groups...)
		}
	}
	canonical := groupname.Dedupe(all)
	if !slices.Equal(existing, canonical) {
		if _, err := tx.Exec(`DELETE FROM contact_groups`); err != nil {
			return nil, err
		}
		for _, name := range canonical {
			if _, err := tx.Exec(`INSERT INTO contact_groups(name) VALUES (?)`, name); err != nil {
				return nil, err
			}
		}
	}
	for _, rec := range rows {
		if !rec.valid {
			continue
		}
		next := []string{}
		for _, raw := range rec.groups {
			name, ok := groupname.Resolve(canonical, raw)
			if !ok || groupname.Index(next, name) >= 0 {
				continue
			}
			next = append(next, name)
		}
		encoded, err := json.Marshal(next)
		if err != nil {
			return nil, err
		}
		if string(encoded) == rec.raw {
			continue
		}
		if _, err := tx.Exec(`UPDATE contacts SET groups_json=? WHERE id=?`, string(encoded), rec.id); err != nil {
			return nil, err
		}
	}
	return canonical, nil
}

func migrateContactGroups(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// 仅在首次迁移时写入预设分组，允许用户重命名或删除空组。
	if _, err := tx.Exec(`CREATE TABLE IF NOT EXISTS contact_groups (name TEXT PRIMARY KEY NOT NULL)`); err != nil {
		return err
	}
	existing, err := loadExistingGroupNames(tx)
	if err != nil {
		return err
	}
	hasGroups, err := tableHasColumn(tx, "contacts", "groups_json")
	if err != nil {
		return err
	}
	rows := []contactGroupRow{}
	if hasGroups {
		rows, err = loadContactGroupRows(tx)
		if err != nil {
			return err
		}
	}
	if _, err := normalizeContactGroups(tx, presetGroups, existing, rows); err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT INTO schema_migrations(version,applied_at) VALUES (?,?)`, contactGroupsVersion, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}
