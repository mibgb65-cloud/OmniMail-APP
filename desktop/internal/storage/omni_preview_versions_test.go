package storage

import (
	"database/sql"
	"testing"
)

// 以 v36 为共同起点，按旧版的表和登记号构造两条升级路径。
func TestOmniPreviewAndContactsUpgrade(t *testing.T) {
	for _, tc := range []struct {
		name    string
		preview bool
		version int
	}{
		{"mixed41", true, 41}, {"missed43", true, 43},
		{"contacts37", false, 37}, {"contacts38", false, 38}, {"chat37", true, 37}, {"omni38", true, 38}, {"automation41", true, 41},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			db := openLegacyDB(t, dir, 36)
			long := seedLegacyGroups(t, db)
			if tc.preview {
				mixed := tc.name == "mixed41" || tc.name == "missed43"
				if mixed {
					if err := migrateContactGroupsNormalize(db); err != nil {
						t.Fatal(err)
					}
				}
				seedPreviewSchema(t, db, tc.version, mixed)
			} else {
				if err := migrateContactGroupsNormalize(db); err != nil {
					t.Fatal(err)
				}
				if tc.version >= 38 {
					if err := migrateContactAliasesIdentity(db); err != nil {
						t.Fatal(err)
					}
				}
			}
			if err := db.Close(); err != nil {
				t.Fatal(err)
			}
			for range 2 {
				current, err := OpenProfileDB(dir)
				if err != nil {
					t.Fatal(err)
				}
				assertLegacyGroupsNormalized(t, current, long)
				assertIntegrity(t, current)
				for _, table := range []string{"ai_chat_archive", "omni_runs", "omni_proposals", "automation_specs", "automation_edits"} {
					if !legacyTableExists(t, current, table) {
						t.Errorf("缺少 %s", table)
					}
				}
				checks := []struct {
					query string
					want  int
				}{
					{`SELECT count(*) FROM schema_migrations WHERE version BETWEEN 37 AND 43`, 7},
					{`SELECT count(*) FROM pragma_index_list('contact_aliases') i, pragma_index_xinfo(i.name) x WHERE i.origin='pk' AND x.name='email' AND x.coll='BINARY'`, 1},
					{`SELECT count(*) FROM automation_quiet`, 0},
					{`SELECT count(*) FROM automation_events`, 0},
					{`SELECT count(*) FROM sqlite_master WHERE type='trigger' AND name LIKE 'automation_threshold_contact_aliases_%'`, 3},
				}
				for _, check := range checks {
					var n int
					if err := current.QueryRow(check.query).Scan(&n); err != nil || n != check.want {
						t.Fatalf("%s: %d %v", check.query, n, err)
					}
				}
				if tc.preview && tc.version >= 38 {
					var mode string
					if err := current.QueryRow(`SELECT mode FROM omni_models WHERE target='fixture'`).Scan(&mode); err != nil || mode != "tool" {
						t.Fatal(mode, err)
					}
				}
				if err = current.Close(); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}

func seedPreviewSchema(t *testing.T, db *sql.DB, version int, mixed bool) {
	t.Helper()
	for i, migrate := range []func(*sql.DB) error{migrateMailChat, migrateOmniRuns, migrateOmniAutomation, migrateWorkflows, migrateAutomationEdits} {
		if i == 0 && mixed {
			continue
		}
		if i+37 > version {
			break
		}
		if err := migrate(db); err != nil {
			t.Fatal(err)
		}
	}
	for i, id := range []int{mailChatVersion, omniRunsVersion} {
		if mixed && i == 0 {
			continue
		}
		if _, err := db.Exec(`UPDATE schema_migrations SET version=? WHERE version=?`, 37+i, id); err != nil {
			t.Fatal(err)
		}
	}
	if version == 43 {
		if err := migrateMailChat(db); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`INSERT INTO schema_migrations(version,applied_at) SELECT 43,applied_at FROM schema_migrations WHERE version=38`); err != nil {
			t.Fatal(err)
		}
	}
	if version >= 38 {
		if _, err := db.Exec(`INSERT INTO omni_models VALUES('fixture','tool')`); err != nil {
			t.Fatal(err)
		}
	}
	if version >= 40 {
		_, err := db.Exec(`INSERT INTO agent_automations(id,name,prompt,cadence,local_time,local_date,weekday,account_id,sender,subject,enabled,revision,next_at,updated_at)
 VALUES('g','测试','分组变更','mail','','',0,'','','',1,1,0,1);
 INSERT INTO automation_specs(task_id,event,spec,start_at) VALUES('g','group_join','{}',1)`)
		if err != nil {
			t.Fatal(err)
		}
	}
}
