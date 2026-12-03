package storage

import (
	"database/sql"
	"time"
)

const mcpAccessMigrationVersion = 17

func migrateMcpAccess(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, column := range []struct{ name, ddl string }{
		{"transport", `ALTER TABLE mcp_clients ADD COLUMN transport TEXT NOT NULL DEFAULT 'mcp' CHECK(transport IN ('mcp','api'))`},
		{"all_accounts", `ALTER TABLE mcp_clients ADD COLUMN all_accounts INTEGER NOT NULL DEFAULT 0 CHECK(all_accounts IN (0,1))`},
	} {
		var exists int
		if err := tx.QueryRow(`SELECT count(*) FROM pragma_table_info('mcp_clients') WHERE name=?`, column.name).Scan(&exists); err != nil {
			return err
		}
		if exists != 0 {
			continue
		}
		if _, err := tx.Exec(column.ddl); err != nil {
			return err
		}
		// 旧密钥继续使用 MCP，只有明确存为 [] 的旧白名单才保留原有的全邮箱语义。
		if column.name == "all_accounts" {
			if _, err := tx.Exec(`UPDATE mcp_clients SET all_accounts=1 WHERE allowed_account_ids_json='[]'`); err != nil {
				return err
			}
			if _, err := tx.Exec(`UPDATE mcp_clients SET scopes_json=json_insert(scopes_json,'$[#]','read_folders')
			  WHERE EXISTS (
			    SELECT 1 FROM json_each(CASE WHEN json_valid(scopes_json) THEN scopes_json ELSE '[]' END)
			    WHERE value='read_meta')`); err != nil {
				return err
			}
			if _, err := tx.Exec(`UPDATE mcp_clients SET scopes_json=json_insert(scopes_json,'$[#]','read_contacts')
			  WHERE all_accounts=1 AND EXISTS (
			    SELECT 1 FROM json_each(CASE WHEN json_valid(scopes_json) THEN scopes_json ELSE '[]' END)
			    WHERE value='read_meta')`); err != nil {
				return err
			}
		}
	}
	if _, err := tx.Exec(`INSERT INTO schema_migrations(version, applied_at) VALUES (?, ?)`,
		mcpAccessMigrationVersion, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}
