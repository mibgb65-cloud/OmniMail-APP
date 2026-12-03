package syncer

import (
	"context"
	"errors"
	"testing"
	"time"

	"omnimail/internal/search"
)

func TestFullSyncFolderCountsUseLocalListScope(t *testing.T) {
	sess, mb := newHistorySession(t, 3, 1)
	mustHistoryExec(t, sess.DB, `INSERT INTO remote_mailboxes(id,account_id,remote_name,local_folder,uid_validity,total_count,updated_at)
		VALUES ('qq:sent','acc-qq','Sent','sent',1,4,1)`)
	mustHistoryExec(t, sess.DB, `INSERT INTO threads(id,account_id,subject,last_msg_at) VALUES ('t1','acc-qq','Scope',1)`)
	mustHistoryExec(t, sess.DB, `INSERT INTO messages(id,account_id,thread_id,remote_mailbox_id,remote_uid,folder,sender_email,subject,sent_at,received_at)
		VALUES ('a','acc-qq','t1',?,1,'archive','synthetic@example.test','a',1,1),
		       ('b','acc-qq','t1','qq:sent',2,'inbox','synthetic@example.test','b',2,2),
		       ('c','acc-qq','t1','qq:sent',3,'inbox','synthetic@example.test','c',3,3)`, mb.ID)
	if err := saveFullSyncJob(sess.DB, FullSyncStateDTO{AccountID: mb.AccountID, State: FullSyncRunning, CurrentFolder: "inbox"}); err != nil {
		t.Fatal(err)
	}
	st := loadAccountFullSyncState(sess.DB, mb.AccountID)
	page, err := search.ListMessages(sess.DB, search.MailSearchQuery{AccountIDs: []string{mb.AccountID}, Folder: "inbox"}, false)
	event := st.toEventPayload()
	if err != nil || page.TotalCount != 2 || st.CurrentFolderSynced != page.TotalCount ||
		st.CurrentFolderTotal != 2 || st.LocalSynced != 3 || st.RemoteTotal != 5 ||
		event.CurrentFolderSynced != 2 || event.CurrentFolderTotal != 2 {
		t.Fatalf("当前文件夹口径与列表不同：%+v / %+v err=%v", st, page, err)
	}
}

func TestFullSyncPauseCancelsSharedMailboxWait(t *testing.T) {
	sess, mb := newHistorySession(t, 3, 3)
	m := NewManager(nil, nil)
	m.sess = sess
	unlock, err := m.lockBackfill(sess.Ctx, mb.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	if err := m.launchFullSyncForAccount(sess, mb.AccountID, false); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(time.Second)
	for {
		m.mu.Lock()
		users := m.backfillLocks[mb.ID].users
		m.mu.Unlock()
		if users == 2 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("全量任务没有排队等候同一邮箱锁")
		}
		time.Sleep(5 * time.Millisecond)
	}
	done := make(chan error, 1)
	go func() {
		st, err := m.PauseFullHistorySync(mb.AccountID)
		if err == nil && (len(st) != 1 || st[0].State != FullSyncPaused) {
			err = errors.New("暂停未返回明确的状态")
		}
		done <- err
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("暂停不应等待当前锁持有者退出")
	}
}

func TestLoadOlderUnifiedInboxSharesCancelableMailboxLock(t *testing.T) {
	sess, mb := newHistorySession(t, 3, 3)
	m := NewManager(nil, nil)
	m.sess = sess
	unlock, err := m.lockBackfill(sess.Ctx, mb.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	if _, err := m.LoadOlderMessages(ctx, "", "inbox", 50); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("统一收件箱没有使用具体邮箱的锁：%v", err)
	}
}

func TestBackfillRejectsStaleUIDValidityCheckpoint(t *testing.T) {
	sess, mb := newHistorySession(t, 3, 3)
	mustHistoryExec(t, sess.DB, `UPDATE remote_mailboxes SET uid_validity=2 WHERE id=?`, mb.ID)
	step, err := saveBackfillProgress(sess.Ctx, sess.DB, mb, 1, 3, true)
	got := readHistoryMailbox(t, sess, mb.ID)
	if !errors.Is(err, errBackfillMailboxChanged) || step.advanced || got.OldestUID != 3 || got.Exhausted {
		t.Fatalf("旧 UID 代际覆盖了新游标：%+v step=%+v err=%v", got, step, err)
	}
}
