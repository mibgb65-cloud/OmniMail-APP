package storage

import (
	"database/sql"
	"testing"
)

func TestCalendarHubV18UpgradesExistingSchema(t *testing.T) {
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
	if !hasMigrationVersion(db, 18) {
		t.Fatal("未记录 v18")
	}
	var messageID, organizer string
	var seq int
	if err := db.QueryRow(`SELECT message_id,organizer_email,sequence FROM calendar_events WHERE uid='a'`).
		Scan(&messageID, &organizer, &seq); err != nil || messageID != "meeting" || organizer != "org@example.test" || seq != 2 {
		t.Fatalf("旧日程未关联正确邀请：%s %s %d (%v)", messageID, organizer, seq, err)
	}
}

func TestCalendarHubV18OnNewDatabase(t *testing.T) {
	db, err := OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if !hasMigrationVersion(db, 17) || !hasMigrationVersion(db, 18) {
		t.Fatal("新库未完成 v17 和 v18 迁移")
	}
	if err := RunMigrations(db); err != nil {
		t.Fatal(err)
	}
}
