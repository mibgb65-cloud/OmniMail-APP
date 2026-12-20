package enterprise

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"omnimail/internal/contacts"
	"omnimail/internal/storage"
)

func testDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := storage.OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { storage.CheckpointAndClose(db) })
	for _, id := range []string{"a", "b"} {
		_, err = db.Exec(`INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at)
  VALUES (?, 'Test','T',?,'mail263','263','authcode','imap.263.net',993,'SSL/TLS','smtp.example.test',465,'SSL/TLS',1)`, id, id+"@example.test")
		if err != nil {
			t.Fatal(err)
		}
	}
	return db
}

func TestScopedDirectoryReplaceAndSuggestions(t *testing.T) {
	ctx := t.Context()
	db := testDB(t)
	if _, err := contacts.SaveContact(db, contacts.ContactItemDTO{Name: "我的备注名", Email: "one@example.test", VIP: true, Note: "个人"}); err != nil {
		t.Fatal(err)
	}
	mailbox, err := LookupMailbox(ctx, db, "a")
	if err != nil {
		t.Fatal(err)
	}
	p := Snapshot{Members: []Member{{Name: "王明", Email: "one@example.test", Department: "售后", Phone: "123"}, {Name: "林禾", Email: "lin@team.example.test"}}}
	if err := Replace(ctx, db, mailbox, p); err != nil {
		t.Fatal(err)
	}
	if err := Replace(ctx, db, mailbox, p); !errors.Is(err, ErrChanged) {
		t.Fatal("旧版响应应失效", err)
	}
	if d, err := Load(ctx, db, "b"); err != nil || len(d.Members) != 0 {
		t.Fatal("邮箱间目录串用", err)
	}
	for _, q := range []string{"WM", "wangming", "售后", "王明", "one@"} {
		hits, err := Suggest(ctx, db, "a", q)
		if err != nil || len(hits) != 1 || hits[0].Email != "one@example.test" {
			t.Fatal(q, err)
		}
	}
	if _, err := contacts.AddBlacklist(db, "team.example.test", "domain", ""); err != nil {
		t.Fatal(err)
	}
	if rows, err := Suggest(ctx, db, "a", "lin"); err != nil || len(rows) != 0 {
		t.Fatal("拦截域名", err)
	}
	delta := Snapshot{Members: []Member{{Email: "one@example.test", Title: "经理"}}}
	mailbox.Revision = 1
	if err := Replace(ctx, db, mailbox, delta); err != nil {
		t.Fatal(err)
	}
	d, err := Load(ctx, db, "a")
	if err != nil || len(d.Members) != 1 || d.Revision != 2 || d.Members[0].Phone != "" {
		t.Fatal("整表替换失败", err)
	}
	list, err := contacts.Directory(db)
	if err != nil || len(list) != 1 || !list[0].VIP || list[0].Name != "我的备注名" || list[0].Note != "个人" {
		t.Fatal("修改了个人联系人", err)
	}
	if _, err := db.Exec(`DELETE FROM accounts WHERE id='a'`); err != nil {
		t.Fatal(err)
	}
	if d, err := Load(ctx, db, "a"); err != nil || d.Revision != 0 || len(d.Members) != 0 {
		t.Fatal("账户删除后残留目录", err)
	}
}

func TestReplaceRollbackAndValidation(t *testing.T) {
	db := testDB(t)
	ctx := t.Context()
	mailbox, err := LookupMailbox(ctx, db, "a")
	if err != nil {
		t.Fatal(err)
	}
	p := Snapshot{Members: []Member{{Name: "旧", Email: "first@example.test"}}}
	if err := Replace(ctx, db, mailbox, p); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TRIGGER fail_write BEFORE INSERT ON enterprise_members WHEN NEW.name='失败' BEGIN SELECT RAISE(ABORT,'failed');END`); err != nil {
		t.Fatal(err)
	}
	mailbox.Revision = 1
	for _, batch := range []Snapshot{
		{Members: []Member{{Name: "新", Email: "other@example.test"}, {Name: "失败", Email: "fail@example.test"}}},
		{Members: []Member{{Name: "恶意", Email: "a@example.test,b@example.test"}}},
		{Members: p.Members, Skipped: 1}, {},
	} {
		if err := Replace(ctx, db, mailbox, batch); err == nil {
			t.Fatal("接受了错误的替换")
		}
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if err := Replace(canceled, db, mailbox, p); err == nil {
		t.Fatal("取消后仍然更新")
	}
	d, err := Load(ctx, db, "a")
	if err != nil || d.Revision != 1 || len(d.Members) != 1 || d.Members[0].Name != "旧" {
		t.Fatal("旧目录未回滚", err)
	}
}
