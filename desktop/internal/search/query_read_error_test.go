package search

import (
	"database/sql"
	"testing"

	"omnimail/internal/storage"
)

func TestListMessagesDoesNotReturnFalseLastPageOnReadError(t *testing.T) {
	for _, tc := range []struct {
		name   string
		schema string
	}{
		{"COUNT 查询", ""},
		{"分页查询", `CREATE TABLE messages(id TEXT, folder TEXT); INSERT INTO messages VALUES ('a','inbox')`},
		{"分页扫描", `CREATE TABLE messages(id TEXT, folder TEXT, received_at TEXT);
			INSERT INTO messages VALUES ('a','inbox','invalid timestamp')`},
		{"摘要查询", `CREATE TABLE messages(id TEXT, folder TEXT, received_at INT);
			INSERT INTO messages VALUES ('a','inbox',1)`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, err := sql.Open("sqlite", ":memory:")
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			if tc.schema != "" {
				if _, err := db.Exec(tc.schema); err != nil {
					t.Fatal(err)
				}
			}
			page, err := ListMessages(db, MailSearchQuery{Folder: "inbox"}, false)
			if err == nil || page.TotalCount != 0 || len(page.Items) != 0 || page.NextCursor != "" {
				t.Fatalf("读取失败不应返回一个成功的末页：%+v err=%v", page, err)
			}
		})
	}
}

func TestListMessagesDoesNotHideRemoteMetadataErrors(t *testing.T) {
	db, err := storage.OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer storage.CheckpointAndClose(db)
	if _, err := db.Exec(`DROP TABLE remote_mailboxes`); err != nil {
		t.Fatal(err)
	}
	if _, err := ListMessages(db, MailSearchQuery{Folder: "inbox"}, false); err == nil {
		t.Fatal("远端余量读取失败不应伪造历史已收尽")
	}
}
