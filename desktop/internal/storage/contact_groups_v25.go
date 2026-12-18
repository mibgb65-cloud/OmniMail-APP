package storage

import (
	"database/sql"
	"time"
)

const contactGroupsVersion = 25

func migrateContactGroups(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// 仅在首次迁移时写入预设分组，允许用户重命名或删除空组。
	for _, stmt := range []string{
		`CREATE TABLE IF NOT EXISTS contact_groups (name TEXT PRIMARY KEY NOT NULL)`,
		`INSERT OR IGNORE INTO contact_groups(name) VALUES ('核心项目组'),('设计评审'),('财务与法务'),('外部供应商')`,
	} {
		if _, err := tx.Exec(stmt); err != nil {
			return err
		}
	}
	hasGroups, err := tableHasColumn(tx, "contacts", "groups_json")
	if err != nil {
		return err
	}
	if hasGroups {
		if _, err := tx.Exec(`INSERT OR IGNORE INTO contact_groups(name)
   SELECT g.value FROM contacts c, json_each(CASE WHEN json_valid(c.groups_json) THEN c.groups_json ELSE '[]' END) g
   WHERE g.type='text' AND trim(g.value)<>''`); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`INSERT INTO schema_migrations(version,applied_at) VALUES (?,?)`, contactGroupsVersion, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}
