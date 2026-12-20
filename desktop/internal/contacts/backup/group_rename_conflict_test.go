package backup

import (
	"database/sql"
	"strings"
	"testing"

	"omnimail/internal/contacts"
	"omnimail/internal/storage"
)

func findContactID(t *testing.T, db *sql.DB, email string) string {
	t.Helper()
	people, err := contacts.Directory(db)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range people {
		if p.Email == email {
			return p.ID
		}
	}
	t.Fatalf("联系人不存在：%s", email)
	return ""
}

func hasFold(list []string, target string) bool {
	for _, value := range list {
		if strings.EqualFold(value, target) {
			return true
		}
	}
	return false
}

func checkRenameRemovalConverged(t *testing.T, label string, db *sql.DB) {
	t.Helper()
	s := snapshotOf(t, db)
	teamCount := 0
	for _, g := range s.Groups {
		if strings.EqualFold(g, "team") {
			teamCount++
			if g != "TEAM" {
				t.Fatalf("%s 分组规范名错误：%v", label, s.Groups)
			}
		}
	}
	if teamCount != 1 || !containsString(s.Groups, "Design") {
		t.Fatalf("%s 分组集合错误：%v", label, s.Groups)
	}
	if len(s.People) != 2 {
		t.Fatalf("%s 联系人数量错误：%+v", label, s.People)
	}
	for _, p := range s.People {
		switch p.Email {
		case "keep@example.test":
			if hasFold(p.Groups, "team") {
				t.Fatalf("%s 被移除成员仍保留在改名分组：%+v", label, p)
			}
		case "gone@example.test":
			if !hasFold(p.Groups, "team") || !containsString(p.Groups, "Design") {
				t.Fatalf("%s 其他成员分组丢失：%+v", label, p)
			}
		}
	}
}

func runGroupRenameRemovalConflict(t *testing.T, renameFirst bool) {
	t.Helper()
	a, b, dirB, log := seedConflictDevices(t)
	keepID := findContactID(t, b, "keep@example.test")
	if err := contacts.EditGroup(a, "rename", "Team", "TEAM", nil); err != nil {
		t.Fatal(err)
	}
	if err := contacts.EditGroup(b, "remove", "Team", "", []string{keepID}); err != nil {
		t.Fatal(err)
	}
	aBatch, bBatch := exchangeRound(t, a), exchangeRound(t, b)
	if len(aBatch) == 0 || len(bBatch) == 0 {
		t.Fatal("并发改名与移除成员未生成批次")
	}
	if renameFirst {
		log = append(log, aBatch, bBatch)
	} else {
		log = append(log, bBatch, aBatch)
	}
	log = settle(t, []*sql.DB{a, b}, log)
	checkRenameRemovalConverged(t, "A", a)
	checkRenameRemovalConverged(t, "B", b)
	_ = exchangeRound(t, a, log...)
	_ = exchangeRound(t, b, log...)
	if batch := exchangeRound(t, a, log...); len(batch) != 0 {
		t.Fatal("改名与移除冲突收敛后重放产生新批次")
	}
	if batch := exchangeRound(t, b, log...); len(batch) != 0 {
		t.Fatal("改名与移除冲突收敛后重放产生新批次")
	}
	if err := storage.CheckpointAndClose(b); err != nil {
		t.Fatal(err)
	}
	b = openDevice(t, dirB)
	checkRenameRemovalConverged(t, "B-reopen", b)
	if batch := exchangeRound(t, b, log...); len(batch) != 0 {
		t.Fatal("重开后重放旧批次产生新批次")
	}
}

func TestSyncGroupRenameAndConcurrentMemberRemovalConverges(t *testing.T) {
	t.Run("rename-first", func(t *testing.T) { runGroupRenameRemovalConflict(t, true) })
	t.Run("remove-first", func(t *testing.T) { runGroupRenameRemovalConflict(t, false) })
}
