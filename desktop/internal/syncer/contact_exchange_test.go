package syncer

import (
	"bytes"
	"database/sql"
	"errors"
	"omnimail/internal/contacts"
	"omnimail/internal/contacts/backup"
	"slices"
	"testing"
)

func TestContactExchangeTwoDevices(t *testing.T) {
	ctx := t.Context()
	c := folderServer(t, true)
	key := bytes.Repeat([]byte{42}, 32)
	a, b := unreadFixture(t, 0), unreadFixture(t, 0)
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, db := range []*sql.DB{a, b} {
		check(backup.StartSync(ctx, db, "a", "a@example.test", "device"))
	}
	run := func(db *sql.DB) {
		t.Helper()
		for range 4 {
			cursor, err := backup.Cursor(ctx, db)
			check(err)
			_, err = exchangeContacts(ctx, c, db, cursor, key)
			check(err)
			next, err := backup.Cursor(ctx, db)
			check(err)
			if !next.Dirty {
				return
			}
		}
		t.Fatal("同步未收敛")
	}
	get := func(db *sql.DB) contacts.ContactItemDTO {
		t.Helper()
		people, err := contacts.Directory(db)
		check(err)
		if len(people) != 1 {
			t.Fatalf("联系人数量 %d", len(people))
		}
		return people[0]
	}
	save := func(db *sql.DB, item contacts.ContactItemDTO) {
		t.Helper()
		_, err := contacts.SaveContact(db, item)
		check(err)
	}
	check(contacts.EditGroup(a, "create", "", "First", nil))
	save(a, contacts.ContactItemDTO{Name: "Person", Email: "person@example.test", Groups: []string{"First"}})
	run(a)
	cur, err := backup.Cursor(ctx, b)
	check(err)
	if _, err = exchangeContacts(ctx, c, b, cur, make([]byte, 32)); !errors.Is(err, backup.ErrSyncPassword) {
		t.Fatal("错误密码", err)
	}
	checkCount(t, b, "SELECT count(*) FROM contacts", 0)
	run(b)
	if !slices.Contains(get(b).Groups, "First") {
		t.Fatal("未同步成员")
	}
	check(contacts.EditGroup(b, "rename", "First", "Renamed", nil))
	p := get(a)
	p.Phone = "123"
	save(a, p)
	run(a)
	run(b)
	run(a)
	for _, db := range []*sql.DB{a, b} {
		p = get(db)
		if p.Phone != "123" || !slices.Equal(p.Groups, []string{"Renamed"}) {
			t.Fatal("离线编辑互相覆盖")
		}
	}
	check(contacts.EditGroup(a, "remove", "Renamed", "", []string{get(a).ID}))
	q := get(b)
	q.Note = "Updated"
	save(b, q)
	run(b)
	run(a)
	run(b)
	if get(b).Note != "Updated" || len(get(b).Groups) != 0 {
		t.Fatal("成员移除未传播")
	}
	check(contacts.DeleteContact(a, get(a).ID))
	check(contacts.EditGroup(a, "delete", "Renamed", "", nil))
	run(a)
	run(b)
	checkCount(t, b, "SELECT count(*) FROM contacts", 0)
	checkCount(t, b, "SELECT count(*) FROM contact_groups WHERE name='Renamed'", 0)
	before, err := backup.Cursor(ctx, b)
	check(err)
	run(a)
	run(b)
	after, err := backup.Cursor(ctx, b)
	check(err)
	if before.UID != after.UID {
		t.Fatal("出现重复回传")
	}
}

func TestContactExchangePages(t *testing.T) {
	ctx := t.Context()
	cli := folderServer(t, true)
	key := bytes.Repeat([]byte{43}, 32)
	a, b := unreadFixture(t, 0), unreadFixture(t, 0)
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	cursor := func(db *sql.DB) backup.SyncCursor { t.Helper(); c, err := backup.Cursor(ctx, db); check(err); return c }
	step := func(db *sql.DB) bool {
		t.Helper()
		changed, err := exchangeContacts(ctx, cli, db, cursor(db), key)
		check(err)
		return changed
	}
	for _, db := range []*sql.DB{a, b} {
		check(backup.StartSync(ctx, db, "a", "a@example.test", "device"))
	}
	_, err := contacts.SaveContact(a, contacts.ContactItemDTO{Name: "Person", Email: "person@example.test"})
	check(err)
	step(a)
	step(a)
	for i := range syncPageSize {
		_, err = a.Exec("UPDATE contacts SET note=?", i+1)
		check(err)
		step(a)
		step(a)
	}
	check(contacts.EditGroup(b, "create", "", "Local", nil))
	if step(b) || cursor(b).UID != syncPageSize || !cursor(b).Dirty {
		t.Fatal("未暂停在第一页末尾")
	}
	checkCount(t, b, "SELECT COUNT(*) FROM contacts", 0)
	box, err := openSyncFolder(cli, cursor(b))
	check(err)
	if box.NumMessages != syncPageSize+1 {
		t.Fatal("未读完历史时已上传")
	}
	if !step(b) {
		t.Fatal("最后一页未触发刷新")
	}
	checkCount(t, b, "SELECT COUNT(*) FROM contacts WHERE CAST(note AS INTEGER)=32", 1)
	step(b)
	step(a)
	checkCount(t, a, "SELECT COUNT(*) FROM contact_groups WHERE name='Local'", 1)
	if cursor(b).Dirty {
		t.Fatal("分页后未确认本机上传")
	}
}
