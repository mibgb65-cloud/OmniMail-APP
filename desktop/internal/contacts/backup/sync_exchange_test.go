package backup

import (
	"bytes"
	"database/sql"
	"errors"
	"slices"
	"testing"

	"omnimail/internal/storage"
)

func checkSync(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func openDevice(t *testing.T, dir string) *sql.DB {
	t.Helper()
	db, err := storage.OpenProfileDB(dir)
	checkSync(t, err)
	t.Cleanup(func() { _ = db.Close() })
	c, err := Cursor(t.Context(), db)
	checkSync(t, err)
	if c.Account == "" {
		_, err = db.Exec(`INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at)
 VALUES ('a','Test','T','a@example.test','imap','IMAP','imap','localhost',143,'none','localhost',25,'none',1)`)
		checkSync(t, err)
		checkSync(t, StartSync(t.Context(), db, "a", "a@example.test", "test-generation"))
	}
	return db
}

func startRound(t *testing.T, db *sql.DB) *Exchange {
	t.Helper()
	c, err := Cursor(t.Context(), db)
	checkSync(t, err)
	x, err := BeginExchange(t.Context(), db, c, make([]byte, 32), 7)
	checkSync(t, err)
	return x
}

func exchangeRound(t *testing.T, db *sql.DB, changes ...[]byte) []byte {
	t.Helper()
	x := startRound(t, db)
	for _, change := range changes {
		checkSync(t, x.Receive(x.After()+1, change))
	}
	pending, _, err := x.Commit(t.Context(), db)
	checkSync(t, err)
	return pending
}

func TestSyncSimultaneousEditsAndRestart(t *testing.T) {
	dir := t.TempDir()
	a, b := openDevice(t, dir), openDevice(t, t.TempDir())
	_, err := merge(t.Context(), a, snapshot{Version: 1, Groups: []string{"A", "B"}, People: []person{{Name: "Person", Email: "p@example.test"}}})
	checkSync(t, err)
	initial := exchangeRound(t, a)
	for _, db := range []*sql.DB{a, b} {
		if len(exchangeRound(t, db, initial)) != 0 {
			t.Fatal("首次同步重复回传")
		}
	}
	_, err = a.Exec(`UPDATE contacts SET name='first',phone='123',groups_json='["A"]'`)
	checkSync(t, err)
	_, err = b.Exec(`UPDATE contacts SET name='last',note='other',groups_json='["B"]'`)
	checkSync(t, err)
	first, last := exchangeRound(t, a), exchangeRound(t, b)
	storage.CheckpointAndClose(a)
	a = openDevice(t, dir)
	if retry := exchangeRound(t, a); len(retry) == 0 || !bytes.Equal(first, retry) {
		t.Fatal("重启后丢失或重建了未确认的批次")
	}
	_, err = a.Exec(`UPDATE contacts SET company='edited while offline'`)
	checkSync(t, err)
	next := exchangeRound(t, a, first, last, first)
	if len(next) == 0 {
		t.Fatal("等待确认时的修改丢失")
	}
	if len(exchangeRound(t, b, first, last, first, next)) > 0 || len(exchangeRound(t, a, next)) > 0 {
		t.Fatal("重复确认触发回传")
	}
	for _, db := range []*sql.DB{a, b} {
		s, err := readSnapshot(t.Context(), db)
		checkSync(t, err)
		if len(s.People) != 1 {
			t.Fatal("联系人数量有误")
		}
		p := s.People[0]
		if p.Name != "last" || p.Phone != "123" || p.Note != "other" || p.Company != "edited while offline" || !slices.Equal(p.Groups, []string{"A", "B"}) {
			t.Fatal("并发编辑未收敛")
		}
	}
}

func TestSyncResumeAndHistoryGuard(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	a, b := openDevice(t, t.TempDir()), openDevice(t, dir)
	_, err := merge(ctx, a, snapshot{Version: 1, Groups: []string{"Empty"}, People: []person{{Name: "Person", Email: "p@example.test"}}})
	checkSync(t, err)
	initial := exchangeRound(t, a)
	exchangeRound(t, a, initial)
	_, err = a.Exec(`UPDATE contacts SET name='new'`)
	checkSync(t, err)
	next := exchangeRound(t, a)
	if err = startRound(t, b).Receive(2, next); !errors.Is(err, ErrSyncHistory) {
		t.Fatal("接受了缺少前序记录的批次", err)
	}
	x := startRound(t, b)
	checkSync(t, x.Receive(1, initial))
	checkSync(t, x.Checkpoint(ctx, b))
	storage.CheckpointAndClose(b)
	b = openDevice(t, dir)
	s, err := readSnapshot(ctx, b)
	checkSync(t, err)
	if len(s.People) > 0 || slices.Contains(s.Groups, "Empty") {
		t.Fatal("读取中途写入了部分通讯录")
	}
	_, err = b.Exec(`INSERT INTO contact_groups(name) VALUES ('Offline')`)
	checkSync(t, err)
	if len(exchangeRound(t, b, next)) == 0 {
		t.Fatal("分页期间的本机编辑丢失")
	}
	s, err = readSnapshot(ctx, b)
	checkSync(t, err)
	if len(s.People) != 1 || s.People[0].Name != "new" || !slices.Contains(s.Groups, "Empty") || !slices.Contains(s.Groups, "Offline") {
		t.Fatal("断点恢复后资料不完整")
	}
	c, err := Cursor(ctx, b)
	checkSync(t, err)
	if _, err = BeginExchange(ctx, b, c, make([]byte, 32), 8); !errors.Is(err, ErrSyncHistory) {
		t.Fatal("目录已被重建", err)
	}
	x = startRound(t, b)
	checkSync(t, StopSync(ctx, b, c))
	checkSync(t, StartSync(ctx, b, "a", "a@example.test", "another-generation"))
	if _, _, err = x.Commit(ctx, b); !errors.Is(err, ErrChanged) {
		t.Fatal("旧请求覆盖新设置", err)
	}
}
