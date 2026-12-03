package storage

import (
	"database/sql"
	"slices"
	"testing"
)

func TestLabelIndexMigration(t *testing.T) {
	for _, name := range []string{"fresh", "upgrade-v14"} {
		t.Run(name, func(t *testing.T) {
			db, err := OpenProfileDB(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			defer CheckpointAndClose(db)

			if name == "upgrade-v14" {
				// 从最新版夹具撤销 v15 和 v16 的新增对象，不只回拨版本号。
				if _, err := db.Exec(`DROP INDEX idx_msg_labels_label;
					DROP TRIGGER trg_msg_digest_au;
					DROP TABLE message_chat_digest;
					DROP TABLE chat_peer_overrides;
					DROP INDEX idx_msg_chat_recent;
					DROP INDEX idx_msg_counts_cover;
					DROP INDEX idx_msg_mb_recent;
					DELETE FROM schema_migrations WHERE version >= 15;`); err != nil {
					t.Fatal(err)
				}
				var version int
				if err := db.QueryRow(`SELECT MAX(version) FROM schema_migrations`).Scan(&version); err != nil || version != 14 {
					t.Fatalf("未构造 v14 存量库，版本 = %d，错误：%v", version, err)
				}
				if err := RunMigrations(db); err != nil {
					t.Fatal(err)
				}
			}

			assertLabelIndexColumns(t, db)
			if appliedAt := labelIndexAppliedAt(t, db); appliedAt <= 0 {
				t.Fatalf("v15 迁移时间无效：%d", appliedAt)
			}

			const marker = 42
			if _, err := db.Exec(`UPDATE schema_migrations SET applied_at = ? WHERE version = 15`, marker); err != nil {
				t.Fatal(err)
			}
			if err := RunMigrations(db); err != nil {
				t.Fatal(err)
			}
			if err := migrateLabelIndex(db); err != nil {
				t.Fatal(err)
			}
			assertLabelIndexColumns(t, db)
			if got := labelIndexAppliedAt(t, db); got != marker {
				t.Fatalf("重复执行改写了 v15 迁移时间：%d", got)
			}
		})
	}
}

func labelIndexAppliedAt(t *testing.T, db *sql.DB) int64 {
	t.Helper()
	var appliedAt int64
	if err := db.QueryRow(`SELECT applied_at FROM schema_migrations WHERE version = 15`).Scan(&appliedAt); err != nil {
		t.Fatal(err)
	}
	return appliedAt
}

func assertLabelIndexColumns(t *testing.T, db *sql.DB) {
	t.Helper()
	rows, err := db.Query(`SELECT name FROM pragma_index_info('idx_msg_labels_label') ORDER BY seqno`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()

	var columns []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		columns = append(columns, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(columns, []string{"label_id", "message_id"}) {
		t.Fatalf("反向索引缺失或列顺序错误：%v", columns)
	}
}
