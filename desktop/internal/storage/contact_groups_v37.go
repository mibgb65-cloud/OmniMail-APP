package storage

import (
	"database/sql"
	"time"
)

const contactGroupsNormalizeVersion = 37

// v25 已在部分空间执行过，旧版本按原串回填的分组可能仍含大小写别名或历史超长名称。
// 本迁移只合并大小写别名、保留旧长分组、空组和成员关系，不重新写入已删除的预设分组。
func migrateContactGroupsNormalize(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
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
	// 已启用自动化的预览空间中，分组归一化只应触发联系人同步。
	quiet, err := txHasTable(tx, "automation_quiet")
	if err != nil {
		return err
	}
	if quiet {
		if _, err = tx.Exec(`INSERT INTO automation_quiet(reason) VALUES('contact_groups_v37')`); err != nil {
			return err
		}
	}
	if _, err := normalizeContactGroups(tx, nil, existing, rows); err != nil {
		return err
	}
	if quiet {
		if _, err = tx.Exec(`DELETE FROM automation_quiet WHERE reason='contact_groups_v37'`); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`INSERT INTO schema_migrations(version,applied_at) VALUES (?,?)`, contactGroupsNormalizeVersion, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}
