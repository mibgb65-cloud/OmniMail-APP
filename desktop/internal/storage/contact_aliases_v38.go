package storage

import (
	"database/sql"
	"strings"
	"time"
)

const contactAliasesIdentityVersion = 38

type contactAliasRow struct {
	email     string
	contactID string
}

// v2 的 contact_aliases 使用 COLLATE NOCASE 主键，SQLite 在 NUL 处停止比较，
// 会把等长前缀不同的历史异常邮箱判为相同而误合并或约束冲突。v38 重建为完整地址主键，
// 并在 Go 侧按完整小写地址去重、保留含 NUL 的别名。
func migrateContactAliasesIdentity(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	exists, err := txHasTable(tx, "contact_aliases")
	if err != nil {
		return err
	}
	rows := []contactAliasRow{}
	changed := false
	if exists {
		aliasRows, err := tx.Query(`SELECT email, contact_id FROM contact_aliases ORDER BY rowid`)
		if err != nil {
			return err
		}
		seen := map[string]bool{}
		for aliasRows.Next() {
			var row contactAliasRow
			if err := aliasRows.Scan(&row.email, &row.contactID); err != nil {
				aliasRows.Close()
				return err
			}
			lower := strings.ToLower(row.email)
			if lower != row.email {
				changed = true
				row.email = lower
			}
			if seen[lower] {
				changed = true
				continue
			}
			seen[lower] = true
			rows = append(rows, row)
		}
		if err := aliasRows.Err(); err != nil {
			aliasRows.Close()
			return err
		}
		aliasRows.Close()
	}
	if _, err := tx.Exec(`DROP TABLE IF EXISTS contact_aliases_v38`); err != nil {
		return err
	}
	if _, err := tx.Exec(`CREATE TABLE contact_aliases_v38 (
		email TEXT NOT NULL PRIMARY KEY,
		contact_id TEXT NOT NULL REFERENCES contacts(id) ON DELETE CASCADE
	)`); err != nil {
		return err
	}
	for _, row := range rows {
		var owner bool
		if err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM contacts WHERE id=?)`, row.contactID).Scan(&owner); err != nil {
			return err
		}
		if !owner {
			changed = true
			continue
		}
		if _, err := tx.Exec(`INSERT INTO contact_aliases_v38(email,contact_id) VALUES (?,?)`, row.email, row.contactID); err != nil {
			return err
		}
	}
	if exists {
		if _, err := tx.Exec(`DROP TABLE contact_aliases`); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`ALTER TABLE contact_aliases_v38 RENAME TO contact_aliases`); err != nil {
		return err
	}
	if _, err := tx.Exec(`CREATE INDEX IF NOT EXISTS idx_contact_aliases_owner ON contact_aliases(contact_id)`); err != nil {
		return err
	}
	syncExists, err := txHasTable(tx, "contact_sync")
	if err != nil {
		return err
	}
	if syncExists {
		for _, op := range []string{"INSERT", "DELETE", "UPDATE"} {
			stmt := "CREATE TRIGGER IF NOT EXISTS contact_sync_contact_aliases_" + op +
				" AFTER " + op + " ON contact_aliases BEGIN UPDATE contact_sync SET dirty=1 WHERE dirty=0; END"
			if _, err := tx.Exec(stmt); err != nil {
				return err
			}
		}
		if changed {
			if _, err := tx.Exec(`UPDATE contact_sync SET dirty=1 WHERE dirty=0`); err != nil {
				return err
			}
		}
	}
	// 重建别名表会移除旧表上的触发器。预览版已建自动化表，需在同一事务内补回阈值检查。
	if enabled, err := txHasTable(tx, "automation_specs"); err != nil {
		return err
	} else if enabled {
		if err := installThresholdChanges(tx); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`INSERT INTO schema_migrations(version,applied_at) VALUES (?,?) ON CONFLICT(version) DO NOTHING`,
		contactAliasesIdentityVersion, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}

func txHasTable(tx *sql.Tx, name string) (bool, error) {
	var exists bool
	err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM sqlite_master WHERE type='table' AND name=?)`, name).Scan(&exists)
	return exists, err
}
