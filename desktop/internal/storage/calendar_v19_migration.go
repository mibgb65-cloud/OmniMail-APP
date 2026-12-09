package storage

import (
	"database/sql"
	"fmt"
	"time"
)

const calendarHubMigrationVersion = 19

const (
	calendarRangeIndex   = `CREATE INDEX IF NOT EXISTS idx_calendar_events_range ON calendar_events(start_at, end_at)`
	calendarMessageIndex = `CREATE INDEX IF NOT EXISTS idx_calendar_events_msg ON calendar_events(message_id)`
)

func migrateCalendarHubAfterProxy(db *sql.DB) error {
	var proxyReady bool
	if err := db.QueryRow(`SELECT count(*)=2 FROM pragma_table_info('account_proxies') WHERE name IN ('mode','username')`).
		Scan(&proxyReady); err != nil {
		return err
	}
	// 本地 Alpha 31 的 v18 标记可能对应日历而非代理；通过表结构判断，不能只读版本号。
	if !proxyReady {
		if err := migrateAccountProxy(db); err != nil {
			return err
		}
	}
	return migrateCalendarHub(db)
}

func migrateCalendarHub(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	for _, ddl := range []string{calendarEventsTableDDL, draftsTableDDL} {
		if _, err := tx.Exec(ddl); err != nil {
			return err
		}
	}

	for _, table := range []struct {
		name    string
		columns []struct{ name, definition string }
	}{
		{"calendar_events", []struct{ name, definition string }{
			{"organizer_name", "TEXT NOT NULL DEFAULT ''"},
			{"organizer_email", "TEXT NOT NULL DEFAULT ''"},
			{"location", "TEXT NOT NULL DEFAULT ''"},
			{"meeting_link", "TEXT NOT NULL DEFAULT ''"},
			{"description", "TEXT NOT NULL DEFAULT ''"},
			{"is_all_day", "INTEGER NOT NULL DEFAULT 0"},
			{"timezone", "TEXT NOT NULL DEFAULT ''"},
			{"sequence", "INTEGER NOT NULL DEFAULT 0"},
			{"method", "TEXT NOT NULL DEFAULT 'REQUEST'"},
			{"source", "TEXT NOT NULL DEFAULT 'ics'"},
			{"attendees_json", "TEXT NOT NULL DEFAULT '[]'"},
			{"prev_start_at", "INTEGER NOT NULL DEFAULT 0"},
			{"prev_end_at", "INTEGER NOT NULL DEFAULT 0"},
			{"reminded_at", "INTEGER NOT NULL DEFAULT 0"},
			{"updated_at", "INTEGER NOT NULL DEFAULT 0"},
		}},
		{"drafts", []struct{ name, definition string }{
			{"calendar_invite_json", "TEXT NOT NULL DEFAULT ''"},
		}},
	} {
		for _, column := range table.columns {
			var exists bool
			if err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM pragma_table_info(?) WHERE name=?)`,
				table.name, column.name).Scan(&exists); err != nil {
				return err
			}
			if !exists {
				if _, err := tx.Exec(fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", table.name, column.name, column.definition)); err != nil {
					return err
				}
			}
		}
	}
	for _, ddl := range []string{calendarRangeIndex, calendarMessageIndex} {
		if _, err := tx.Exec(ddl); err != nil {
			return err
		}
	}
	var hasInviteJSON bool
	if err := tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM pragma_table_info('messages') WHERE name='meeting_invite_json')`).
		Scan(&hasInviteJSON); err != nil {
		return err
	}
	if hasInviteJSON {
		if _, err := tx.Exec(calendarBackfillSQL); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(`INSERT OR IGNORE INTO schema_migrations(version, applied_at) VALUES (?, ?)`,
		calendarHubMigrationVersion, time.Now().UnixMilli()); err != nil {
		return err
	}
	return tx.Commit()
}
