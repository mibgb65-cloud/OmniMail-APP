package outbox

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"omnimail/internal/accounts"
	"omnimail/internal/config"
	"omnimail/internal/mailproto"
	"omnimail/internal/profilemgr"
)

func queueFixture(t *testing.T, s *Scheduler, sess *profilemgr.Session, account, subject string, at int64) OutboxJobDTO {
	t.Helper()
	draft, err := CreateDraft(sess.DB, config.DefaultAppSettings(), CreateDraftRequest{
		Mode: "new", AccountID: account, Subject: subject, Body: "fixture", PrefillTo: []string{"receiver@example.test"},
	})
	if err != nil {
		t.Fatal(err)
	}
	job, err := s.SendDraft(sess, SendDraftRequest{DraftID: draft.ID, ScheduledAtUnixMs: at, BypassUndoWindow: true})
	if err != nil {
		t.Fatal(err)
	}
	return job
}

func TestSlowMailboxDoesNotBlockOtherAccounts(t *testing.T) {
	sess := openTestOutboxSession(t)
	acc, err := accounts.List(sess.DB, sess.Vault)
	if err != nil || len(acc) != 2 {
		t.Fatal(err)
	}
	slow, fast := acc[0], acc[1]
	scheduler := NewScheduler(nil, nil)
	started := make(chan string, 32)
	release := make(chan struct{})
	var slowCalls atomic.Int32
	scheduler.SetTransportOverride(func(ctx context.Context, ep mailproto.EndpointConfig, _ string, _ []string, raw []byte) error {
		msg, err := mailproto.ParseRawMessage(raw)
		if err != nil {
			return err
		}
		started <- msg.Subject
		if ep.Email == slow.Email && slowCalls.Add(1) == 1 {
			select {
			case <-release:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		return nil
	})
	scheduler.OnSessionOpened(sess)
	t.Cleanup(func() { scheduler.OnSessionClosing(sess) })
	defer close(release)
	expect := func(want string) {
		t.Helper()
		select {
		case got := <-started:
			if got != want {
				t.Fatalf("期望 %s，实际 %s", want, got)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("任务 %s 被其他账户阻塞", want)
		}
	}
	queueFixture(t, scheduler, sess, slow.ID, "slow", 0)
	expect("slow")
	var queued []OutboxJobDTO
	for i := range 12 {
		queued = append(queued, queueFixture(t, scheduler, sess, slow.ID, fmt.Sprintf("behind-%d", i), 0))
	}
	start := time.Now()
	queueFixture(t, scheduler, sess, fast.ID, "immediate", 0)
	expect("immediate")
	t.Logf("另一邮箱入队到投递 %v", time.Since(start))
	deadline := time.Now().Add(180 * time.Millisecond).UnixMilli()
	queueFixture(t, scheduler, sess, fast.ID, "scheduled", deadline)
	expect("scheduled")
	if time.Now().UnixMilli() < deadline || slowCalls.Load() != 1 {
		t.Fatal("提前投递或同账户重叠")
	}
	if err := scheduler.CancelJob(sess, queued[0].ID); err != nil {
		t.Fatal(err)
	}
	release <- struct{}{}
	for i := 1; i < len(queued); i++ {
		expect(fmt.Sprintf("behind-%d", i))
	}
}

func TestConcurrentDeliveryLimitAndSessionClose(t *testing.T) {
	sess := openTestOutboxSession(t)
	scheduler := NewScheduler(nil, nil)
	accountsList, err := accounts.List(sess.DB, sess.Vault)
	if err != nil {
		t.Fatal(err)
	}
	for i := len(accountsList); i <= maxConcurrentDeliveries; i++ {
		acc, err := accounts.Create(sess.DB, sess.Vault, accounts.ConnectRequest{
			Provider: "netease", Name: "Fixture", Email: fmt.Sprintf("account%d@example.test", i),
			AuthMode: "password", Secret: "fixture", SkipProbe: true,
		})
		if err != nil {
			t.Fatal(err)
		}
		accountsList = append(accountsList, acc)
	}
	started := make(chan string, len(accountsList))
	scheduler.SetTransportOverride(func(ctx context.Context, ep mailproto.EndpointConfig, _ string, _ []string, _ []byte) error {
		started <- ep.Email
		<-ctx.Done()
		return ctx.Err()
	})
	scheduler.OnSessionOpened(sess)
	t.Cleanup(func() { scheduler.OnSessionClosing(sess) })
	var jobs []OutboxJobDTO
	for _, account := range accountsList {
		jobs = append(jobs, queueFixture(t, scheduler, sess, account.ID, "bound", 0))
	}
	for range maxConcurrentDeliveries {
		select {
		case <-started:
		case <-time.After(2 * time.Second):
			t.Fatal("队列未能占满发件槽位")
		}
	}
	select {
	case email := <-started:
		t.Fatalf("超出发件并发上限，启动 %s", email)
	case <-time.After(40 * time.Millisecond):
	}
	scheduler.OnSessionClosing(sess)
	for _, job := range jobs {
		var state string
		var retries int
		err := sess.DB.QueryRow(`SELECT state,retry_count FROM outbox_jobs WHERE id=?`, job.ID).Scan(&state, &retries)
		if err != nil || state != "undo_pending" || retries != 0 {
			t.Fatal("关闭空间应保留尚未投递的任务和重试预算", state, retries, err)
		}
	}
}
