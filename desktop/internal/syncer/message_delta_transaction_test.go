package syncer

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"modernc.org/sqlite"
	"omnimail/internal/accounts"
	"omnimail/internal/events"
	"omnimail/internal/jmap"
	"omnimail/internal/profilemgr"
)

type folderQueryConnector struct {
	driver.Connector
	count *atomic.Int64
}

type syncSQLiteConn interface {
	driver.Conn
	driver.ConnBeginTx
	driver.ConnPrepareContext
	driver.ExecerContext
	driver.QueryerContext
	driver.Pinger
	driver.SessionResetter
	driver.Validator
}

type folderQueryConn struct {
	syncSQLiteConn
	count *atomic.Int64
}

func (c folderQueryConnector) Connect(ctx context.Context) (driver.Conn, error) {
	conn, err := c.Connector.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return folderQueryConn{conn.(syncSQLiteConn), c.count}, nil
}

func (c folderQueryConn) QueryContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Rows, error) {
	rows, err := c.syncSQLiteConn.QueryContext(ctx, q, args)
	if err != driver.ErrSkip && strings.HasSuffix(q, "GROUP BY account_id, folder") {
		c.count.Add(1)
	}
	return rows, err
}

func countSyncFolderQueries(t *testing.T, original *sql.DB) (*sql.DB, *atomic.Int64) {
	t.Helper()
	var seq int
	var name, path string
	if err := original.QueryRow(`PRAGMA database_list`).Scan(&seq, &name, &path); err != nil {
		t.Fatal(err)
	}
	raw, err := sqlite.NewConnector(path + "?_txlock=immediate&_pragma=foreign_keys(ON)&_pragma=busy_timeout(5000)")
	if err != nil {
		t.Fatal(err)
	}
	count := new(atomic.Int64)
	db := sql.OpenDB(folderQueryConnector{Connector: raw, count: count})
	t.Cleanup(func() { _ = db.Close() })
	return db, count
}

func TestJMAPDeltaRetainsCommittedBatchesAndIgnoresRollback(t *testing.T) {
	db, count := countSyncFolderQueries(t, unreadFixture(t, 1))
	exec := func(q string) {
		t.Helper()
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	exec(`UPDATE messages SET remote_msg_id='known',remote_mailbox_id='a:in',is_unread=1 WHERE id='1';
		INSERT INTO imap_op_queue(account_id,message_id,remote_msg_id,op_type,created_at)
		VALUES ('a','1','known','mark_unread',1),('a','1','known','unstar',1),('a','1','known','move',1)`)
	bus, deltas := recordMailDeltas()
	s := jmapSync{ctx: t.Context(), acc: accounts.EmailAccountDTO{ID: "a"},
		w:     &SyncWorker{sess: &profilemgr.Session{DB: db}, bus: bus},
		boxes: map[string]jmap.Mailbox{"in": {ID: "in", Role: "inbox"}, "ar": {ID: "ar", Role: "archive"}},
	}
	e := jmap.Email{ID: "known", MailboxIDs: map[string]bool{"in": true}, Keywords: map[string]bool{"$seen": true, "$flagged": true}}
	apply := func(page jmap.ChangePage) {
		t.Helper()
		if err := s.applyPage(page); err != nil {
			t.Fatal(err)
		}
	}
	apply(jmap.ChangePage{Updated: jmap.EmailList{List: []jmap.Email{e}}, Email: jmap.Changes{Destroyed: []string{"never-cached"}}})
	s.emitDelta()
	if len(*deltas) != 0 || count.Load() != 0 {
		t.Fatal("本地待操作和未知删除不应产生邮件变更或计数查询")
	}

	exec(`DELETE FROM imap_op_queue;
		CREATE TRIGGER reject_fixture_delete BEFORE DELETE ON messages WHEN old.id='1'
		BEGIN SELECT RAISE(ABORT,'fixture rollback'); END`)
	e.MailboxIDs = map[string]bool{"ar": true}
	apply(jmap.ChangePage{Created: jmap.EmailList{List: []jmap.Email{jmapFixtureEmail("created")}}})
	changed := jmap.ChangePage{Updated: jmap.EmailList{List: []jmap.Email{e}},
		Email: jmap.Changes{Destroyed: []string{"known"}}}
	if err := s.applyPage(changed); err == nil {
		t.Fatal("测试夹具应使更新及删除事务回滚")
	}
	s.emitDelta()
	if len(*deltas) != 1 || count.Load() != 1 {
		t.Fatal("只应广播先前已提交的新增，并查询一次目录计数")
	}
	d := (*deltas)[0]
	if len(d.AddedIDs) != 1 || len(d.UpdatedIDs)+len(d.RemovedIDs) != 0 {
		t.Fatalf("回滚记录混入变更：%+v", d)
	}
	checkCount(t, db, `SELECT COUNT(*) FROM messages WHERE id='1' AND folder='inbox' AND is_unread=1`, 1)

	exec(`DROP TRIGGER reject_fixture_delete`)
	s.delta = events.MailDeltaPayload{AccountID: "a"}
	apply(jmap.ChangePage{Updated: changed.Updated})
	s.emitDelta()
	if len(*deltas) != 2 || count.Load() != 2 || !slices.Equal((*deltas)[1].UpdatedIDs, []string{"1"}) {
		t.Fatal("文件夹和标志实际更新应合并为一次通知")
	}
	checkCount(t, db, `SELECT COUNT(*) FROM messages WHERE id='1' AND folder='archive' AND is_starred=1`, 1)

	s.delta = events.MailDeltaPayload{AccountID: "a"}
	apply(jmap.ChangePage{Email: changed.Email})
	s.emitDelta()
	if len(*deltas) != 3 || count.Load() != 3 || !slices.Equal((*deltas)[2].RemovedIDs, []string{"1"}) {
		t.Fatal("实际删除应通知一次")
	}
	s.delta = events.MailDeltaPayload{AccountID: "a"}
	apply(jmap.ChangePage{Email: changed.Email})
	s.emitDelta()
	if len(*deltas) != 3 || count.Load() != 3 {
		t.Fatal("重放删除不应再次通知或查计数")
	}
}
