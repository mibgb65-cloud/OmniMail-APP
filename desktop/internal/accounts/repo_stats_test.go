package accounts

import (
	"strings"
	"testing"

	"omnimail/internal/security"
	"omnimail/internal/storage"
)

func TestAccountListAndGetByIDUseCoveringIndexStats(t *testing.T) {
	dir := t.TempDir()
	db, err := storage.OpenProfileDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer storage.CheckpointAndClose(db)

	vault, err := security.OpenVault("stats-perf", dir)
	if err != nil {
		t.Fatal(err)
	}

	acc1, err := Create(db, vault, ConnectRequest{
		Email: "a@qq.com", Provider: "qq", AuthMode: "app-password", Secret: "pass1", SkipProbe: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	acc2, err := Create(db, vault, ConnectRequest{
		Email: "b@gmail.com", Provider: "gmail", AuthMode: "app-password", Secret: "pass2", SkipProbe: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	for _, stmt := range []string{
		`INSERT INTO threads(id, account_id, subject, last_msg_at) VALUES ('t1', '` + acc1.ID + `', 'S1', 100), ('t2', '` + acc2.ID + `', 'S2', 200);`,
		`INSERT INTO messages(id, account_id, thread_id, folder, subject, sent_at, received_at, is_unread, size_bytes) VALUES
			('m1', '` + acc1.ID + `', 't1', 'inbox', 'S1', 100, 100, 1, 524288),
			('m2', '` + acc1.ID + `', 't1', 'sent', 'S1', 110, 110, 0, 524288),
			('m3', '` + acc2.ID + `', 't2', 'inbox', 'S2', 200, 200, 0, 2097152);`,
		`INSERT INTO attachments(id, message_id, filename, size_bytes, status) VALUES
			('att1', 'm1', 'a.pdf', 1048576, 'ready'),
			('att2', 'm1', 'b.pdf', 1048576, 'remote');`,
	} {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("预置邮件与附件失败: %v", err)
		}
	}

	rows, err := db.Query(`EXPLAIN QUERY PLAN
		SELECT m.account_id,
		       COALESCE(SUM(CASE WHEN m.folder = 'inbox' AND m.is_unread = 1 THEN 1 ELSE 0 END), 0),
		       COUNT(1),
		       COALESCE(SUM(m.size_bytes), 0)
		FROM messages m GROUP BY m.account_id`)
	if err != nil {
		t.Fatal(err)
	}
	var planDetails []string
	for rows.Next() {
		var id, parent, notused int
		var detail string
		if err := rows.Scan(&id, &parent, &notused, &detail); err == nil {
			planDetails = append(planDetails, detail)
		}
	}
	rows.Close()
	joinedPlan := strings.Join(planDetails, " | ")
	if !strings.Contains(joinedPlan, "USING COVERING INDEX idx_msg_acc_size_cover") {
		t.Fatalf("期望消息统计命中覆盖索引 idx_msg_acc_size_cover，实际计划: %s", joinedPlan)
	}

	list, err := List(db, vault)
	if err != nil || len(list) != 2 {
		t.Fatalf("List 返回异常: len=%d err=%v", len(list), err)
	}
	if list[0].UnreadCount != 1 || list[0].IndexedEmails != 2 || list[0].StorageMb != 1.0 || list[0].AttachmentCacheMb != 1.0 {
		t.Fatalf("acc1 聚合统计不符: %+v", list[0])
	}
	if list[1].UnreadCount != 0 || list[1].IndexedEmails != 1 || list[1].StorageMb != 2.0 || list[1].AttachmentCacheMb != 0 {
		t.Fatalf("acc2 聚合统计不符: %+v", list[1])
	}

	single, err := GetByID(db, vault, acc1.ID)
	if err != nil {
		t.Fatal(err)
	}
	if single.UnreadCount != 1 || single.IndexedEmails != 2 || single.StorageMb != 1.0 || single.AttachmentCacheMb != 1.0 {
		t.Fatalf("GetByID 单账号聚合统计不符: %+v", single)
	}
}
