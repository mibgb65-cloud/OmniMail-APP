package backup

import (
	"bytes"
	"database/sql"
	"omnimail/internal/storage"
	"slices"
	"testing"
)

func database(t *testing.T) *sql.DB {
	t.Helper()
	db, err := storage.OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { storage.CheckpointAndClose(db) })
	return db
}

func TestEncryptedMerge(t *testing.T) {
	db := database(t)
	ctx := t.Context()
	src := snapshot{Version: 1, Groups: []string{"Empty", "North"}, People: []person{
		{Name: "Test", Email: "a@example.test", Note: "sample", Aliases: []string{"alt@example.test"}, Groups: []string{"North"}, VIP: true},
		{Name: "Two", Email: "b@example.test", Phone: "123", Blocked: true},
	}}
	if _, err := merge(ctx, db, src); err != nil {
		t.Fatal(err)
	}
	pw := "test-passphrase"
	data, summary, err := Export(ctx, db, pw)
	if err != nil || summary.Contacts != 2 || bytes.Contains(data, []byte("sample")) {
		t.Fatal(summary, err)
	}
	target := database(t)
	if _, err = Restore(ctx, target, "wrong-password", data); err == nil {
		t.Fatal("错误密码")
	}
	bad := bytes.Clone(data)
	bad[len(bad)-1] ^= 1
	if _, err = Restore(ctx, target, pw, bad); err == nil {
		t.Fatal("密文被改写")
	}
	local, err := readSnapshot(ctx, target)
	if err != nil || len(local.People) != 0 || slices.Contains(local.Groups, "Empty") {
		t.Fatal("错误备份影响了本机", err)
	}
	if _, err = merge(ctx, target, snapshot{Version: 1, Groups: []string{"Local"}, People: []person{{Email: "alt@example.test", Name: "Local", Groups: []string{"Local"}}}}); err != nil {
		t.Fatal(err)
	}
	for _, want := range []int{1, 0} {
		got, err := Restore(ctx, target, pw, data)
		if err != nil || got.Added != want {
			t.Fatal(got, err)
		}
	}
	after, err := readSnapshot(ctx, target)
	if err != nil || len(after.People) != 2 || !slices.Contains(after.Groups, "Empty") {
		t.Fatal("空组或人数错误", err)
	}
	for _, p := range after.People {
		if p.Email == "alt@example.test" {
			if p.Name != "Local" || p.Note != "sample" || !p.VIP || !slices.Equal(p.Groups, []string{"Local", "North"}) || !slices.Equal(p.Aliases, []string{"a@example.test"}) {
				t.Fatal("合并丢失资料")
			}
		} else if p.Email != "b@example.test" || !p.Blocked || p.Phone != "123" {
			t.Fatal("新成员资料错误")
		}
	}
}

func TestRestoreTransaction(t *testing.T) {
	db := database(t)
	if _, err := db.Exec(`CREATE TRIGGER reject_last BEFORE INSERT ON contacts WHEN NEW.name='fail' BEGIN SELECT RAISE(ABORT,'rollback'); END`); err != nil {
		t.Fatal(err)
	}
	_, err := merge(t.Context(), db, snapshot{Version: 1, Groups: []string{"Rollback"}, People: []person{{Name: "ok", Email: "ok@example.test"}, {Name: "fail", Email: "fail@example.test"}}})
	if err == nil {
		t.Fatal("预期回滚")
	}
	result, err := readSnapshot(t.Context(), db)
	if err != nil || len(result.People) != 0 || slices.Contains(result.Groups, "Rollback") {
		t.Fatal("事务未完整回滚", err)
	}
}
