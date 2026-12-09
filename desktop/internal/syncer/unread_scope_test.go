package syncer

import (
	"database/sql"
	"fmt"
	"omnimail/internal/search"
	"omnimail/internal/storage"
	"testing"
)

func unreadFixture(t *testing.T, n int) *sql.DB {
	t.Helper()
	db, err := storage.OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	for _, a := range []string{"a", "b"} {
		_, err = tx.Exec(`INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at)
		VALUES (?,'Test','T',?,'imap','IMAP','imap','localhost',143,'none','localhost',25,'none',1)`, a, a+"@example.test")
		if err != nil {
			t.Fatal(err)
		}
	}
	if _, err = tx.Exec(`INSERT INTO threads(id,account_id,subject,snippet,last_msg_at,unread_count)VALUES('th','a','S','',1,?)`, n); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= n; i++ {
		if _, err = tx.Exec(`INSERT INTO messages(id,account_id,thread_id,folder,remote_mailbox_id,remote_uid,sender_name,sender_email,subject,sent_at,received_at)
	VALUES(?,'a','th','inbox','a:INBOX',?,'Test','test@example.test','S',1,?)`, fmt.Sprint(i), i, i); err != nil {
			t.Fatal(err)
		}
	}
	if err = tx.Commit(); err != nil {
		t.Fatal(err)
	}
	return db
}

func checkCount(t *testing.T, db *sql.DB, query string, want int) {
	t.Helper()
	var n int
	if err := db.QueryRow(query).Scan(&n); err != nil || n != want {
		t.Fatalf("计数=%d，预期 %d: %v", n, want, err)
	}
}
func TestScopedReadAndUndo(t *testing.T) {
	db := unreadFixture(t, 9)
	if _, err := db.Exec(`UPDATE messages SET folder='drafts' WHERE id='1';UPDATE messages SET folder='outbox' WHERE id='2';
	UPDATE messages SET folder='scheduled' WHERE id='3';UPDATE messages SET folder='trash' WHERE id='4';UPDATE messages SET folder='spam' WHERE id='5';
	UPDATE messages SET folder='archive' WHERE id='6';UPDATE messages SET account_id='b' WHERE id='9';
	INSERT INTO labels VALUES('test-label','Test label','#aaa');
	INSERT INTO message_labels SELECT id,'test-label' FROM messages WHERE id IN ('4','6','7');`); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		s search.MarkAllReadScope
		n int
	}{
		{search.MarkAllReadScope{Folder: "all"}, 4}, {search.MarkAllReadScope{AccountID: "a", Folder: "inbox"}, 2},
		{search.MarkAllReadScope{Folder: "trash"}, 1}, {search.MarkAllReadScope{LabelID: "test-label"}, 2},
		{search.MarkAllReadScope{Folder: "all", View: &search.MailSearchQuery{AccountIDs: []string{"b"}, Folder: "inbox", Tab: "unread", Limit: 1}}, 1},
	} {
		res, _, err := MarkAllReadLocalAndQueue(db, tc.s)
		if err != nil || res.UpdatedCount != tc.n {
			t.Fatal(res, err)
		}
		checkCount(t, db, `SELECT count(*) FROM imap_op_queue WHERE op_type='mark_read'`, tc.n)
		checkCount(t, db, `SELECT unread_count=(SELECT count(*) FROM messages WHERE is_unread=1 AND folder NOT IN('trash','spam')) FROM threads`, 1)
		if _, err := MarkReadLocalAndQueue(db, res.MailIDs, false); err != nil {
			t.Fatal(err)
		}
		checkCount(t, db, `SELECT count(*) FROM imap_op_queue WHERE op_type='mark_read'`, 0)
	}
	checkCount(t, db, `SELECT COUNT(*) FROM sqlite_master WHERE type='index' AND name IN('idx_msg_unread_scope','idx_imap_op_acc_msg')`, 2)
	if err := storage.RunMigrations(db); err != nil {
		t.Fatal(err)
	}
}

func TestSmallScopeRaceRequiresConfirmation(t *testing.T) {
	db := unreadFixture(t, 51)
	if _, _, err := MarkAllReadLocalAndQueue(db, search.MarkAllReadScope{Folder: "inbox", SmallOnly: true}); err == nil {
		t.Fatal("超过阈值不应直接写入")
	}
	checkCount(t, db, "SELECT sum(is_unread) FROM messages", 51)
	checkCount(t, db, "SELECT count(*) FROM imap_op_queue", 0)
}
