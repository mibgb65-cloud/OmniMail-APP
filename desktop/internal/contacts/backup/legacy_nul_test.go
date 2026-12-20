package backup

import (
	"database/sql"
	"testing"

	"omnimail/internal/storage"
)

func seedNulContacts(t *testing.T, db *sql.DB) {
	t.Helper()
	for _, row := range []struct{ id, name, email, note string }{
		{"nul", "Nul", "nul@example.test", "one\x00two"},
		{"normal", "Normal", "normal@example.test", "normal note"},
	} {
		if _, err := db.Exec(`INSERT INTO contacts(id,name,email,note,groups_json,updated_at)
			VALUES (?,?,?,?,'[]',1)`, row.id, row.name, row.email, row.note); err != nil {
			t.Fatal(err)
		}
	}
}

func checkNulSnapshot(t *testing.T, s snapshot) {
	t.Helper()
	if len(s.People) != 2 {
		t.Fatalf("旧 NUL 备注升级后联系人数量错误：%d", len(s.People))
	}
	foundNul, foundNormal := false, false
	for _, p := range s.People {
		switch p.Email {
		case "nul@example.test":
			foundNul = true
			if p.Name != "Nul" || p.Note != "one\x00two" {
				t.Fatalf("旧 NUL 备注内容被改写：%+v", p)
			}
		case "normal@example.test":
			foundNormal = true
			if p.Name != "Normal" || p.Note != "normal note" {
				t.Fatalf("正常联系人被旧异常数据影响：%+v", p)
			}
		}
	}
	if !foundNul || !foundNormal {
		t.Fatalf("旧异常联系人或正常联系人丢失：%+v", s.People)
	}
}

func TestLegacyNulNoteBackupRestore(t *testing.T) {
	db := database(t)
	seedNulContacts(t, db)
	pw := "nul-test-passphrase"
	data, summary, err := Export(t.Context(), db, pw)
	if err != nil || summary.Contacts != 2 {
		t.Fatalf("含旧 NUL 备注时备份失败：%+v %v", summary, err)
	}
	target := database(t)
	result, err := Restore(t.Context(), target, pw, data)
	if err != nil || result.Added != 2 {
		t.Fatalf("恢复含旧 NUL 备注备份失败：%+v %v", result, err)
	}
	s, err := readSnapshot(t.Context(), target)
	if err != nil {
		t.Fatal(err)
	}
	checkNulSnapshot(t, s)
}

func TestLegacyNulNoteSyncAndReopen(t *testing.T) {
	ctx := t.Context()
	dirB := t.TempDir()
	a, b := openDevice(t, t.TempDir()), openDevice(t, dirB)
	seedNulContacts(t, a)
	initial := exchangeRound(t, a)
	if len(initial) == 0 {
		t.Fatal("未生成初始同步批次")
	}
	if extra := exchangeRound(t, b, initial); len(extra) != 0 {
		t.Fatal("新设备首次同步不应回传")
	}
	for i, db := range []*sql.DB{a, b} {
		s, err := readSnapshot(ctx, db)
		if err != nil {
			t.Fatalf("设备 %d 读取含 NUL 备注快照失败：%v", i, err)
		}
		checkNulSnapshot(t, s)
	}
	if err := storage.CheckpointAndClose(b); err != nil {
		t.Fatal(err)
	}
	b = openDevice(t, dirB)
	s, err := readSnapshot(ctx, b)
	if err != nil {
		t.Fatalf("重开后读取含 NUL 备注快照失败：%v", err)
	}
	checkNulSnapshot(t, s)
	if batch := exchangeRound(t, b, initial); len(batch) != 0 {
		t.Fatal("重开后重复回传旧 NUL 备注批次")
	}
}
