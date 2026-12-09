package syncer

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"omnimail/internal/events"
	"omnimail/internal/profilemgr"
)

func TestFullSyncCheckpointFailureRetriesWithoutFalseCompletion(t *testing.T) {
	sess, mb := newHistorySession(t, 92, 99)
	mustHistoryExec(t, sess.DB, `CREATE TRIGGER fail_history BEFORE UPDATE OF oldest_uid ON remote_mailboxes
		BEGIN SELECT RAISE(ABORT,'synthetic checkpoint failure'); END`)
	// 连终态也写失败，RPC 和事件仍必须看到内存中的真实错误终态。
	mustHistoryExec(t, sess.DB, `CREATE TRIGGER fail_terminal BEFORE UPDATE ON full_sync_jobs
		WHEN NEW.state='error' BEGIN SELECT RAISE(ABORT,'synthetic terminal failure'); END`)
	bus := events.NewBus()
	m := NewManager(nil, bus)
	m.sess = sess
	var snapshots []events.SyncFullProgressPayload
	bus.Subscribe(func(name string, payload any) {
		if name == events.SyncFullProgress {
			snapshots = append(snapshots, payload.(events.SyncFullProgressPayload))
		}
	})
	var attempts int
	m.fullSyncBatchHook = func(ctx context.Context, sess *profilemgr.Session, current backfillMailboxRow, _ int, report func(backfillStep)) error {
		attempts++
		step, err := saveBackfillProgress(ctx, sess.DB, current, 80, 99, false)
		report(step)
		return err
	}
	runTestFullSync(t, m, sess, mb.AccountID)
	states, err := m.GetFullSyncStates()
	if err != nil || attempts != 3 || len(states) != 1 || states[0].State != FullSyncError || states[0].Phase != "" {
		t.Fatalf("错误未能有界收敛：attempts=%d states=%+v err=%v", attempts, states, err)
	}
	got := readHistoryMailbox(t, sess, mb.ID)
	if got.OldestUID != 92 || got.Exhausted || loadAccountFullSyncState(sess.DB, mb.AccountID).State != FullSyncRunning {
		t.Fatalf("故障夹具的持久化状态错误：%+v", got)
	}
	var retrying int
	for i, event := range snapshots {
		if i > 0 && event.UpdatedAt <= snapshots[i-1].UpdatedAt {
			t.Fatalf("进度事件版本回退：%+v", snapshots)
		}
		if event.State == FullSyncRunning && event.Phase == "retrying" && event.LastError != "" {
			retrying++
		}
	}
	if retrying != 3 || snapshots[len(snapshots)-1].State != FullSyncError {
		t.Fatalf("退避或终态未发送：%+v", snapshots)
	}
}

func TestFullSyncHistoryDeltaFlushKeepsCommittedFoldersAndExhaustion(t *testing.T) {
	sess, mb := newHistorySession(t, 3, 3)
	bus := events.NewBus()
	m := NewManager(nil, bus)
	m.sess = sess
	var deltas []events.MailDeltaPayload
	bus.Subscribe(func(name string, payload any) {
		if name == events.MailDelta {
			deltas = append(deltas, payload.(events.MailDeltaPayload))
		}
	})
	attempts := 0
	m.fullSyncBatchHook = func(ctx context.Context, sess *profilemgr.Session, current backfillMailboxRow, _ int, report func(backfillStep)) error {
		attempts++
		if attempts == 1 {
			// 同一步先有摘要变更，再有部分提交；两段中重复源箱仅应出现一次。
			report(backfillStep{created: 1, folders: []string{"inbox"}})
			report(backfillStep{created: 1, folders: []string{"archive", "inbox", "untrusted folder"}})
			return errors.New("synthetic connection loss")
		}
		step, err := saveBackfillProgress(ctx, sess.DB, current, 1, 3, true)
		report(step)
		return err
	}
	runTestFullSync(t, m, sess, mb.AccountID)
	states, err := m.GetFullSyncStates()
	if err != nil || len(states) != 1 || states[0].State != FullSyncCompleted || states[0].FetchedCount != 2 {
		t.Fatalf("部分提交未保留：%+v err=%v", states, err)
	}
	if len(deltas) != 2 || !slices.Equal(deltas[0].HistoryFolders, []string{"inbox"}) ||
		!slices.Equal(deltas[1].HistoryFolders, []string{"archive", "inbox"}) ||
		len(deltas[0].AddedIDs)+len(deltas[1].AddedIDs) != 0 {
		t.Fatalf("节流或退出 flush 未合并历史范围：%+v", deltas)
	}
}

func TestFullSyncMailboxReadErrorDoesNotComplete(t *testing.T) {
	sess, mb := newHistorySession(t, 3, 3)
	mustHistoryExec(t, sess.DB, `UPDATE remote_mailboxes SET oldest_uid='unreadable' WHERE id=?`, mb.ID)
	m := NewManager(nil, nil)
	m.sess = sess
	runTestFullSync(t, m, sess, mb.AccountID)
	states, err := m.GetFullSyncStates()
	if err != nil || len(states) != 1 || states[0].State != FullSyncError {
		t.Fatalf("读取邮箱失败却未暴露错误：%+v err=%v", states, err)
	}
}

func TestFullSyncHistoryDeltaDoesNotWaitForNextSlowChunk(t *testing.T) {
	sess, mb := newHistorySession(t, 3, 3)
	bus := events.NewBus()
	m := NewManager(nil, bus)
	m.sess = sess
	deltas := make(chan events.MailDeltaPayload, 2)
	bus.Subscribe(func(name string, payload any) {
		if name == events.MailDelta {
			deltas <- payload.(events.MailDeltaPayload)
		}
	})
	pub := historyPublisher{m: m, sess: sess, accountID: mb.AccountID,
		last: time.Now().Add(-fullSyncDeltaInterval + 50*time.Millisecond)}
	defer pub.flush()
	pub.record(backfillStep{created: 1, folders: []string{"archive", "inbox"}})
	select {
	case delta := <-deltas:
		if !slices.Equal(delta.HistoryFolders, []string{"archive", "inbox"}) || len(delta.AddedIDs) != 0 {
			t.Fatalf("延迟广播载荷错误：%+v", delta)
		}
	case <-time.After(time.Second):
		t.Fatal("节流窗口结束应主动广播，不应等待下一批次")
	}
}

func runTestFullSync(t *testing.T, m *Manager, sess *profilemgr.Session, account string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(sess.Ctx, 5*time.Second)
	defer cancel()
	runner := &fullSyncRunner{cancel: cancel, done: make(chan struct{})}
	m.fullSyncJobs[account] = runner
	st := FullSyncStateDTO{AccountID: account, State: FullSyncRunning}
	if err := m.publishFullSyncState(sess, &st); err != nil {
		t.Fatal(err)
	}
	m.runFullSyncLoop(ctx, sess, runner, st, []time.Duration{0, 0, 0})
}
