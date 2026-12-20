package syncer

import (
	"bytes"
	"omnimail/internal/contacts"
	"omnimail/internal/contacts/backup"
	"testing"
)

func TestContactBackupRoundTrip(t *testing.T) {
	c := folderServer(t, true)
	versions, err := listBackups(c)
	if err != nil || len(versions) != 0 {
		t.Fatal(versions, err)
	}
	db := unreadFixture(t, 0)
	_, err = contacts.SaveContact(db, contacts.ContactItemDTO{Name: "测试", Email: "sample@example.test", Groups: []string{"团队"}})
	if err != nil {
		t.Fatal(err)
	}
	pass := "test-only-password"
	data, summary, err := backup.Export(t.Context(), db, pass)
	if err != nil || summary.Contacts != 1 || bytes.Contains(data, []byte("sample@example.test")) {
		t.Fatal(summary, err)
	}
	for range 2 {
		if err = appendBackup(c, data); err != nil {
			t.Fatal(err)
		}
	}
	versions, err = listBackups(c)
	if err != nil || len(versions) != 2 || versions[0].UID <= versions[1].UID {
		t.Fatal(versions, err)
	}
	old := versions[1]
	old.Validity++
	if _, err = readBackup(c, old); err == nil {
		t.Fatal("过期的文件夹版本")
	}
	raw, err := readBackup(c, versions[0])
	if err != nil || !bytes.Equal(raw, data) {
		t.Fatalf("读取失败 %v %d", err, len(raw))
	}
	target := unreadFixture(t, 0)
	result, err := backup.Restore(t.Context(), target, pass, raw)
	if err != nil || result.Added != 1 {
		t.Fatal(result, err)
	}
}
