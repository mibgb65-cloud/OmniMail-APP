package backup

import (
	"database/sql"
	"testing"

	"omnimail/internal/storage"
)

func seedNulAddressContacts(t *testing.T, db *sql.DB) {
	t.Helper()
	for _, row := range []struct{ id, email, note string }{
		{"nul-a", "x\x00a@example.test", "note-a"},
		{"nul-b", "x\x00b@example.test", "note-b"},
		{"normal", "normal@example.test", "note-normal"},
	} {
		if _, err := db.Exec(`INSERT INTO contacts(id,name,email,note,groups_json,updated_at)
			VALUES (?,?,?,?,'[]',1)`, row.id, row.id, row.email, row.note); err != nil {
			t.Fatal(err)
		}
	}
	for _, row := range []struct{ email, owner string }{
		{"alias\x00a@example.test", "nul-a"},
		{"alias\x00b@example.test", "nul-b"},
		{"Normal-Alias@Example.Test", "normal"},
	} {
		if _, err := db.Exec(`INSERT INTO contact_aliases(email,contact_id) VALUES (?,?)`, row.email, row.owner); err != nil {
			t.Fatal(err)
		}
	}
}

func personByEmail(t *testing.T, s snapshot, email string) person {
	t.Helper()
	for _, p := range s.People {
		if p.Email == email {
			return p
		}
	}
	t.Fatalf("缺少联系人 %q：%+v", email, s.People)
	return person{}
}

func checkNulAddressSnapshot(t *testing.T, s snapshot, editedB bool, afterDelete bool) {
	t.Helper()
	if afterDelete {
		if len(s.People) != 2 {
			t.Fatalf("删除一个 NUL 地址后联系人数量错误：%+v", s.People)
		}
		for _, p := range s.People {
			if p.Email == "x\x00a@example.test" {
				t.Fatalf("已删除的 NUL 地址联系人仍存在：%+v", p)
			}
		}
	} else if len(s.People) != 3 {
		t.Fatalf("NUL 地址联系人数量错误：%+v", s.People)
	}
	nulA, nulB := "note-a", "note-b"
	if editedB {
		nulB = "edited-b"
	}
	b := personByEmail(t, s, "x\x00b@example.test")
	if b.Note != nulB || !containsString(b.Aliases, "alias\x00b@example.test") {
		t.Fatalf("第二 NUL 地址联系人被误改或丢失别名：%+v", b)
	}
	normal := personByEmail(t, s, "normal@example.test")
	if normal.Note != "note-normal" || !containsString(normal.Aliases, "normal-alias@example.test") {
		t.Fatalf("正常联系人受影响：%+v", normal)
	}
	if !afterDelete {
		a := personByEmail(t, s, "x\x00a@example.test")
		if a.Note != nulA || !containsString(a.Aliases, "alias\x00a@example.test") {
			t.Fatalf("第一 NUL 地址联系人被误改或丢失别名：%+v", a)
		}
	}
}

func TestLegacyNulAddressesBackupRestoreAndAliases(t *testing.T) {
	db := database(t)
	seedNulAddressContacts(t, db)
	pw := "nul-address-passphrase"
	data, summary, err := Export(t.Context(), db, pw)
	if err != nil || summary.Contacts != 3 {
		t.Fatalf("含 NUL 地址备份失败：%+v %v", summary, err)
	}
	target := database(t)
	result, err := Restore(t.Context(), target, pw, data)
	if err != nil || result.Added != 3 {
		t.Fatalf("含 NUL 地址全本恢复误合并：%+v %v", result, err)
	}
	s, err := readSnapshot(t.Context(), target)
	if err != nil {
		t.Fatal(err)
	}
	checkNulAddressSnapshot(t, s, false, false)
	rows, err := target.Query(`SELECT ca.email, c.email FROM contact_aliases ca JOIN contacts c ON c.id=ca.contact_id`)
	if err != nil {
		t.Fatal(err)
	}
	owners := map[string]string{}
	for rows.Next() {
		var alias, primary string
		if err := rows.Scan(&alias, &primary); err != nil {
			t.Fatal(err)
		}
		owners[alias] = primary
	}
	rows.Close()
	if len(owners) != 3 ||
		owners["alias\x00a@example.test"] != "x\x00a@example.test" ||
		owners["alias\x00b@example.test"] != "x\x00b@example.test" ||
		owners["normal-alias@example.test"] != "normal@example.test" {
		t.Fatalf("别名归属错误：%v", owners)
	}
}

func TestLegacyNulAddressesSyncEditDeleteReplayReopen(t *testing.T) {
	ctx := t.Context()
	dirB := t.TempDir()
	a, b := openDevice(t, t.TempDir()), openDevice(t, dirB)
	seedNulAddressContacts(t, a)
	initial := exchangeRound(t, a)
	if len(initial) == 0 {
		t.Fatal("未生成初始同步批次")
	}
	exchangeRound(t, b, initial)
	exchangeRound(t, a, initial)
	if extra := exchangeRound(t, b, initial); len(extra) != 0 {
		t.Fatal("B 首次同步不应回传")
	}
	log := [][]byte{initial}
	for i, db := range []*sql.DB{a, b} {
		s, err := readSnapshot(ctx, db)
		if err != nil {
			t.Fatalf("设备 %d 读取含 NUL 地址快照失败：%v", i, err)
		}
		checkNulAddressSnapshot(t, s, false, false)
	}
	if _, err := a.Exec(`UPDATE contacts SET note='edited-b' WHERE id='nul-b'`); err != nil {
		t.Fatal(err)
	}
	editBatch := exchangeRound(t, a)
	if len(editBatch) == 0 {
		t.Fatal("单人编辑未生成批次")
	}
	log = settle(t, []*sql.DB{a, b}, append(log, editBatch))
	for i, db := range []*sql.DB{a, b} {
		s, err := readSnapshot(ctx, db)
		if err != nil {
			t.Fatalf("设备 %d 读取单人编辑快照失败：%v", i, err)
		}
		checkNulAddressSnapshot(t, s, true, false)
	}
	if _, err := a.Exec(`DELETE FROM contacts WHERE id='nul-a'`); err != nil {
		t.Fatal(err)
	}
	deleteBatch := exchangeRound(t, a)
	if len(deleteBatch) == 0 {
		t.Fatal("单人删除未生成批次")
	}
	log = settle(t, []*sql.DB{a, b}, append(log, deleteBatch))
	for i, db := range []*sql.DB{a, b} {
		s, err := readSnapshot(ctx, db)
		if err != nil {
			t.Fatalf("设备 %d 读取单人删除快照失败：%v", i, err)
		}
		checkNulAddressSnapshot(t, s, true, true)
	}
	_ = exchangeRound(t, a, log...)
	_ = exchangeRound(t, b, log...)
	if batch := exchangeRound(t, a, log...); len(batch) != 0 {
		t.Fatal("单人删除后重放产生新批次")
	}
	if batch := exchangeRound(t, b, log...); len(batch) != 0 {
		t.Fatal("单人删除后重放产生新批次")
	}
	if err := storage.CheckpointAndClose(b); err != nil {
		t.Fatal(err)
	}
	b = openDevice(t, dirB)
	s, err := readSnapshot(ctx, b)
	if err != nil {
		t.Fatal(err)
	}
	checkNulAddressSnapshot(t, s, true, true)
	if batch := exchangeRound(t, b, log...); len(batch) != 0 {
		t.Fatal("重开后重放旧批次产生新批次")
	}
}
