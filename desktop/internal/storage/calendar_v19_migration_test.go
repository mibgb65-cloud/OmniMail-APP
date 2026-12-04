package storage

import (
	"database/sql"
	"testing"
)

func TestCalendarHubV19UpgradesExistingSchema(t *testing.T) {
	db, err := sql.Open("sqlite", buildSQLiteDSN(t.TempDir()+"/mail.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, ddl := range []string{
		`CREATE TABLE schema_migrations (version INTEGER PRIMARY KEY, applied_at INTEGER NOT NULL)`,
		`CREATE TABLE calendar_events (uid TEXT NOT NULL, account_id TEXT NOT NULL,
			message_id TEXT NOT NULL DEFAULT '', title TEXT NOT NULL DEFAULT '', start_at INTEGER NOT NULL,
			end_at INTEGER NOT NULL, rsvp_status TEXT NOT NULL DEFAULT 'pending', PRIMARY KEY (uid,account_id))`,
		`CREATE TABLE drafts (id TEXT PRIMARY KEY, updated_at INTEGER NOT NULL)`,
		`CREATE TABLE messages (id TEXT PRIMARY KEY, account_id TEXT NOT NULL, sent_at INTEGER NOT NULL, meeting_invite_json TEXT NOT NULL)`,
		`INSERT INTO messages VALUES ('meeting','acc',1,'{"uid":"a","method":"REQUEST","sequence":"2","startAtMs":100,"endAtMs":200,"organizerEmail":"org@example.test","attendees":[]}'),
			('reply','acc',2,'{"uid":"a","method":"REPLY","sequence":"3","startAtMs":100,"endAtMs":200}')`,
		`INSERT INTO calendar_events (uid,account_id,title,start_at,end_at,rsvp_status) VALUES ('a','acc','旧日程',100,200,'accepted')`,
		`INSERT INTO drafts VALUES ('draft',42)`,
		// 任意中间列已存在时，也要补齐其余字段。
		`ALTER TABLE calendar_events ADD COLUMN timezone TEXT NOT NULL DEFAULT ''`,
	} {
		if _, err := db.Exec(ddl); err != nil {
			t.Fatal(err)
		}
	}
	for range 2 {
		if err := migrateCalendarHub(db); err != nil {
			t.Fatal(err)
		}
	}
	var status, method, source, attendees string
	if err := db.QueryRow(`SELECT rsvp_status,method,source,attendees_json FROM calendar_events WHERE uid='a'`).
		Scan(&status, &method, &source, &attendees); err != nil || status != "accepted" || method != "REQUEST" || source != "ics" || attendees != "[]" {
		t.Fatalf("迁移覆盖旧数据或默认值错误：%s %s %s %s (%v)", status, method, source, attendees, err)
	}
	var raw string
	if err := db.QueryRow(`SELECT calendar_invite_json FROM drafts WHERE id='draft'`).Scan(&raw); err != nil || raw != "" {
		t.Fatalf("草稿迁移失败：%q (%v)", raw, err)
	}
	var indexes int
	if err := db.QueryRow(`SELECT count(*) FROM pragma_index_list('calendar_events')
		WHERE name IN ('idx_calendar_events_range','idx_calendar_events_msg')`).Scan(&indexes); err != nil || indexes != 2 {
		t.Fatalf("未建齐日程索引：%d (%v)", indexes, err)
	}
	if !hasMigrationVersion(db, calendarHubMigrationVersion) {
		t.Fatal("未记录日历 v19")
	}
	var messageID, organizer string
	var seq int
	if err := db.QueryRow(`SELECT message_id,organizer_email,sequence FROM calendar_events WHERE uid='a'`).
		Scan(&messageID, &organizer, &seq); err != nil || messageID != "meeting" || organizer != "org@example.test" || seq != 2 {
		t.Fatalf("旧日程未关联正确邀请：%s %s %d (%v)", messageID, organizer, seq, err)
	}
}

func TestCalendarHubV19OnNewDatabase(t *testing.T) {
	db, err := OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if !hasMigrationVersion(db, 17) || !hasMigrationVersion(db, accountProxyMigrationVersion) ||
		!hasMigrationVersion(db, calendarHubMigrationVersion) {
		t.Fatal("新库未完成 v17、代理 v18 和日历 v19 迁移")
	}
	if err := RunMigrations(db); err != nil {
		t.Fatal(err)
	}
}

// 两种 v18 都来自真实的本地 Alpha 构建路径，升级后必须同时具备两套功能。
func TestCalendarHubV19UpgradesBothV18Variants(t *testing.T) {
	for _, variant := range []string{"account-proxy", "calendar-alpha"} {
		t.Run(variant, func(t *testing.T) {
			db, err := OpenProfileDB(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			exec := func(q string, args ...any) {
				t.Helper()
				if _, err := db.Exec(q, args...); err != nil {
					t.Fatal(err)
				}
			}
			exec(`DELETE FROM schema_migrations WHERE version=?`, calendarHubMigrationVersion)
			exec(`INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,
				imap_security,smtp_host,smtp_port,smtp_security,created_at) VALUES ('a','A','A','a@example.test',
				'imap','IMAP','password','example.test',993,'SSL/TLS','example.test',465,'SSL/TLS',1)`)
			exec(`INSERT INTO drafts(id,account_id,updated_at) VALUES ('draft','a',1)`)
			exec(`INSERT INTO calendar_events(uid,account_id,start_at,end_at,title) VALUES ('meeting','a',100,200,'原日程')`)
			if variant == "calendar-alpha" {
				exec(`DROP TABLE account_proxies`)
				exec(`UPDATE drafts SET calendar_invite_json='{"enabled":true}' WHERE id='draft'`)
				exec(`UPDATE calendar_events SET source='compose',reminded_at=90 WHERE uid='meeting'`)
			} else {
				exec(`DROP INDEX idx_calendar_events_range`)
				exec(`DROP INDEX idx_calendar_events_msg`)
				exec(`ALTER TABLE calendar_events DROP COLUMN source`)
				exec(`ALTER TABLE drafts DROP COLUMN calendar_invite_json`)
				exec(`INSERT INTO account_proxies(account_id, mode) VALUES ('a','off')`)
			}
			for range 2 {
				if err := RunMigrations(db); err != nil {
					t.Fatal(err)
				}
			}
			if !hasMigrationVersion(db, calendarHubMigrationVersion) {
				t.Fatal("未记录日历 v19")
			}
			var title, source, draft, proxyMode string
			var remindedAt int64
			if err := db.QueryRow(`SELECT title, source, reminded_at FROM calendar_events WHERE uid='meeting'`).
				Scan(&title, &source, &remindedAt); err != nil || title != "原日程" {
				t.Fatalf("原日程丢失：%q (%v)", title, err)
			}
			if err := db.QueryRow(`SELECT calendar_invite_json FROM drafts WHERE id='draft'`).Scan(&draft); err != nil {
				t.Fatal(err)
			}
			if err := db.QueryRow(`SELECT coalesce((SELECT mode FROM account_proxies WHERE account_id='a'),'inherit')`).
				Scan(&proxyMode); err != nil {
				t.Fatal(err)
			}
			if variant == "calendar-alpha" {
				if source != "compose" || remindedAt != 90 || draft != `{"enabled":true}` || proxyMode != "inherit" {
					t.Fatalf("Alpha 日历或代理默认值错误：%s %d %s %s", source, remindedAt, draft, proxyMode)
				}
			} else if source != "ics" || draft != "" || proxyMode != "off" {
				t.Fatalf("代理设置或日程默认值错误：%s %s %s", source, draft, proxyMode)
			}
		})
	}
}
