package backup

import (
	"bytes"
	"database/sql"
	"errors"
	"testing"
)

func TestLegacyAbnormalDataSyncAndFailureRetry(t *testing.T) {
	ctx := t.Context()
	a := openDevice(t, t.TempDir())
	b := openDevice(t, t.TempDir())
	long := seedLegacyContacts(t, a)
	initial := exchangeRound(t, a)
	if len(initial) == 0 {
		t.Fatal("未生成初始同步批次")
	}
	if extra := exchangeRound(t, b, initial); len(extra) != 0 {
		t.Fatal("新设备首次同步不应回传")
	}
	for _, db := range []*sql.DB{a, b} {
		s, err := readSnapshot(ctx, db)
		if err != nil {
			t.Fatal(err)
		}
		checkLegacySnapshot(t, s, long)
	}
	// 另一台设备新增联系人并删除普通联系人，旧异常联系人与长分组必须保留。
	if _, err := b.Exec(`INSERT INTO contacts(id,name,email,groups_json,updated_at)
		VALUES ('added','Added','added@example.test','["Team"]',2)`); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Exec(`DELETE FROM contacts WHERE email='normal@example.test'`); err != nil {
		t.Fatal(err)
	}
	bChange := exchangeRound(t, b)
	if len(bChange) == 0 {
		t.Fatal("跨设备修改未生成批次")
	}
	aChange := exchangeRound(t, a, initial, bChange)
	changes := [][]byte{bChange}
	if len(aChange) > 0 {
		changes = append(changes, aChange)
	}
	_ = exchangeRound(t, b, changes...)
	for i, db := range []*sql.DB{a, b} {
		s, err := readSnapshot(ctx, db)
		if err != nil {
			t.Fatal(err)
		}
		if len(s.People) != 2 {
			var emails []string
			for _, p := range s.People {
				emails = append(emails, p.Email)
			}
			t.Fatalf("增删同步后联系人数量错误：设备 %d 有 %v", i, emails)
		}
		foundAdded, foundLegacy := false, false
		for _, p := range s.People {
			if p.Email == "added@example.test" {
				foundAdded = true
			}
			if p.Email == "legacy@@bad" && len(p.Name) == 10000 && containsString(p.Groups, long) {
				foundLegacy = true
			}
			if p.Email == "normal@example.test" {
				t.Fatal("已删除联系人被恢复")
			}
		}
		if !foundAdded || !foundLegacy {
			t.Fatalf("跨设备增删未收敛：%+v", s.People)
		}
	}
	// 损坏或密钥错误的批次失败后，重新读取正确批次仍可继续同步。
	c := openDevice(t, t.TempDir())
	before, err := Cursor(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	x := startRound(t, c)
	bad := bytes.Clone(initial)
	bad[len(bad)-1] ^= 1
	if err := x.Receive(1, bad); !errors.Is(err, ErrSyncPassword) {
		t.Fatalf("损坏批次未返回密码错误：%v", err)
	}
	if cur, err := Cursor(ctx, c); err != nil || cur.UID != before.UID || cur.Validity != before.Validity ||
		cur.Dirty != before.Dirty || cur.Generation != before.Generation {
		t.Fatalf("失败后游标被推进：%+v %+v %v", before, cur, err)
	}
	x = startRound(t, c)
	if err := x.Receive(1, initial); err != nil {
		t.Fatal(err)
	}
	if _, _, err := x.Commit(ctx, c); err != nil {
		t.Fatal(err)
	}
	s, err := readSnapshot(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	checkLegacySnapshot(t, s, long)
}

func TestSyncCommitFailureRollsBackAndRetries(t *testing.T) {
	ctx := t.Context()
	a := openDevice(t, t.TempDir())
	long := seedLegacyContacts(t, a)
	initial := exchangeRound(t, a)
	c := openDevice(t, t.TempDir())
	if _, err := c.Exec(`CREATE TRIGGER reject_insert BEFORE INSERT ON contacts
		WHEN NEW.email='normal@example.test' BEGIN SELECT RAISE(ABORT,'fail'); END`); err != nil {
		t.Fatal(err)
	}
	before, err := Cursor(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	x := startRound(t, c)
	if err := x.Receive(1, initial); err != nil {
		t.Fatal(err)
	}
	if _, _, err := x.Commit(ctx, c); err == nil {
		t.Fatal("写入失败未返回错误")
	}
	if cur, err := Cursor(ctx, c); err != nil || cur.UID != before.UID || cur.Validity != before.Validity ||
		cur.Dirty != before.Dirty || cur.Generation != before.Generation {
		t.Fatalf("提交失败后游标被推进：%+v %+v %v", before, cur, err)
	}
	var count int
	if err := c.QueryRow(`SELECT count(*) FROM contacts`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("提交失败后残留部分联系人：%d %v", count, err)
	}
	if _, err := c.Exec(`DROP TRIGGER reject_insert`); err != nil {
		t.Fatal(err)
	}
	x = startRound(t, c)
	if err := x.Receive(1, initial); err != nil {
		t.Fatal(err)
	}
	if _, _, err := x.Commit(ctx, c); err != nil {
		t.Fatalf("重试提交失败：%v", err)
	}
	s, err := readSnapshot(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	checkLegacySnapshot(t, s, long)
}
