package backup

import (
	"bytes"
	"database/sql"
	"testing"

	"omnimail/internal/storage"
)

func snapshotOf(t *testing.T, db *sql.DB) snapshot {
	t.Helper()
	s, err := readSnapshot(t.Context(), db)
	checkSync(t, err)
	return s
}

func containsBatch(log [][]byte, batch []byte) bool {
	for _, existing := range log {
		if bytes.Equal(existing, batch) {
			return true
		}
	}
	return false
}

// settle 让多台模拟设备按 UID 顺序读取全部云端批次并交换到无新批次为止。
func settle(t *testing.T, devices []*sql.DB, log [][]byte) [][]byte {
	t.Helper()
	for round := 0; round < 16; round++ {
		added := false
		for _, db := range devices {
			batch := exchangeRound(t, db, log...)
			if len(batch) > 0 && !containsBatch(log, batch) {
				log = append(log, batch)
				added = true
			}
		}
		if !added {
			return log
		}
	}
	t.Fatal("跨设备同步未收敛")
	return nil
}

func seedConflictDevices(t *testing.T) (a, b *sql.DB, dirB string, log [][]byte) {
	t.Helper()
	dirA, dirB := t.TempDir(), t.TempDir()
	a, b = openDevice(t, dirA), openDevice(t, dirB)
	_, err := merge(t.Context(), a, snapshot{Version: 1, Groups: []string{"Team", "Design"}, People: []person{
		{Email: "keep@example.test", Name: "Keep", Groups: []string{"Team"}},
		{Email: "gone@example.test", Name: "Gone", Note: "original", Groups: []string{"Team", "Design"}},
	}})
	checkSync(t, err)
	initial := exchangeRound(t, a)
	if len(initial) == 0 {
		t.Fatal("初始同步未生成批次")
	}
	exchangeRound(t, b, initial)
	exchangeRound(t, a, initial)
	if extra := exchangeRound(t, b, initial); len(extra) != 0 {
		t.Fatal("B 首次同步不应回传")
	}
	return a, b, dirB, [][]byte{initial}
}

func TestSyncDeleteContactConflictConverges(t *testing.T) {
	a, b, dirB, log := seedConflictDevices(t)
	// A 删除联系人，B 同时编辑该联系人的名称、备注和分组。
	if _, err := a.Exec(`DELETE FROM contacts WHERE email='gone@example.test'`); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Exec(`UPDATE contacts SET name='B edited', note='B note', groups_json='["Design"]' WHERE email='gone@example.test'`); err != nil {
		t.Fatal(err)
	}
	aBatch, bBatch := exchangeRound(t, a), exchangeRound(t, b)
	if len(aBatch) == 0 || len(bBatch) == 0 {
		t.Fatal("并发删除与编辑未生成批次")
	}
	log = settle(t, []*sql.DB{a, b}, append(log, aBatch, bBatch))
	for i, db := range []*sql.DB{a, b} {
		s := snapshotOf(t, db)
		if len(s.People) != 1 || s.People[0].Email != "keep@example.test" {
			t.Fatalf("设备 %d 删除冲突未收敛：%+v", i, s.People)
		}
	}
	// 重放全部历史批次并重启 B 后，已删除联系人不得复活，也不得产生新批次。
	exchangeRound(t, a, log...)
	exchangeRound(t, b, log...)
	if batch := exchangeRound(t, a, log...); len(batch) != 0 {
		t.Fatal("删除冲突收敛后重放仍产生新批次")
	}
	storage.CheckpointAndClose(b)
	b = openDevice(t, dirB)
	if s := snapshotOf(t, b); len(s.People) != 1 || s.People[0].Email != "keep@example.test" {
		t.Fatalf("重启后已删除联系人复活：%+v", s.People)
	}
	if batch := exchangeRound(t, b, log...); len(batch) != 0 {
		t.Fatal("重启后重放旧批次复活了联系人")
	}
}

func TestSyncDeleteGroupConflictConverges(t *testing.T) {
	a, b, _, log := seedConflictDevices(t)
	// A 删除 Team 分组并移除成员关系，B 同时新建联系人并加入 Team 与 Design。
	if _, err := a.Exec(`DELETE FROM contact_groups WHERE name='Team'`); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Exec(`UPDATE contacts SET groups_json=CASE WHEN email='gone@example.test' THEN '["Design"]' ELSE '[]' END`); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Exec(`INSERT INTO contacts(id,name,email,groups_json,updated_at) VALUES ('new','New','new@example.test','["Team","Design"]',2)`); err != nil {
		t.Fatal(err)
	}
	aBatch, bBatch := exchangeRound(t, a), exchangeRound(t, b)
	if len(aBatch) == 0 || len(bBatch) == 0 {
		t.Fatal("并发删除分组与新增成员未生成批次")
	}
	settle(t, []*sql.DB{a, b}, append(log, aBatch, bBatch))
	for i, db := range []*sql.DB{a, b} {
		s := snapshotOf(t, db)
		if containsString(s.Groups, "Team") || !containsString(s.Groups, "Design") {
			t.Fatalf("设备 %d 分组删除冲突未收敛：%v", i, s.Groups)
		}
		if len(s.People) != 3 {
			t.Fatalf("设备 %d 联系人数量错误：%+v", i, s.People)
		}
		var added *person
		for j := range s.People {
			if s.People[j].Email == "new@example.test" {
				added = &s.People[j]
			}
		}
		if added == nil || containsString(added.Groups, "Team") || !containsString(added.Groups, "Design") {
			t.Fatalf("设备 %d 新联系人分组未按已删除分组收敛：%+v", i, s.People)
		}
	}
}
