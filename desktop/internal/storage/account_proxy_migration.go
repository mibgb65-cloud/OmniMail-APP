package storage

import (
	"database/sql"
	"time"
)

const accountProxyMigrationVersion = 18

func migrateAccountProxy(db *sql.DB) error {
	var mcpHasTransport int
	if err := db.QueryRow(`SELECT count(*) FROM pragma_table_info('mcp_clients') WHERE name='transport'`).Scan(&mcpHasTransport); err == nil && mcpHasTransport == 0 {
		_, _ = db.Exec(`DELETE FROM schema_migrations WHERE version=?`, mcpAccessMigrationVersion)
		if err := migrateMcpAccess(db); err != nil {
			return err
		}
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`DROP TABLE IF EXISTS account_proxies_v18`); err != nil {
		return err
	}
	if _, err := tx.Exec(`CREATE TABLE account_proxies_v18 (
		account_id TEXT PRIMARY KEY NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
		mode TEXT NOT NULL DEFAULT 'custom' CHECK (mode IN ('custom', 'off')),
		protocol TEXT NOT NULL DEFAULT '' CHECK (protocol IN ('', 'http', 'https', 'socks5')),
		address TEXT NOT NULL DEFAULT '' CHECK (length(address) <= 512),
		username TEXT NOT NULL DEFAULT '' CHECK (length(username) <= 256),
		CHECK (
			(mode = 'off' AND protocol = '' AND address = '' AND username = '') OR
			(mode = 'custom' AND protocol IN ('http', 'https', 'socks5') AND length(address) BETWEEN 1 AND 512)
		)
	)`); err != nil {
		return err
	}

	var hasOldTable int
	if err := tx.QueryRow(`SELECT count(*) FROM sqlite_master WHERE type='table' AND name='account_proxies'`).Scan(&hasOldTable); err != nil {
		return err
	}
	if hasOldTable != 0 {
		var hasModeCol int
		if err := tx.QueryRow(`SELECT count(*) FROM pragma_table_info('account_proxies') WHERE name='mode'`).Scan(&hasModeCol); err != nil {
			return err
		}
		if hasModeCol != 0 {
			if _, err := tx.Exec(`INSERT OR IGNORE INTO account_proxies_v18(account_id, mode, protocol, address, username)
				SELECT p.account_id, p.mode, p.protocol, p.address, COALESCE(p.username, '')
				FROM account_proxies p JOIN accounts a ON a.id = p.account_id`); err != nil {
				return err
			}
		} else {
			if _, err := tx.Exec(`INSERT OR IGNORE INTO account_proxies_v18(account_id, mode, protocol, address, username)
				SELECT p.account_id, 'custom', p.protocol, p.address, ''
				FROM account_proxies p JOIN accounts a ON a.id = p.account_id`); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(`DROP TABLE account_proxies`); err != nil {
			return err
		}
	}

	if _, err := tx.Exec(`ALTER TABLE account_proxies_v18 RENAME TO account_proxies`); err != nil {
		return err
	}
	if _, err := tx.Exec(`INSERT OR IGNORE INTO schema_migrations(version, applied_at) VALUES (?, ?)`,
		accountProxyMigrationVersion, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}
