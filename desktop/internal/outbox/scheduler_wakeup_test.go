package outbox

import (
	"context"
	"testing"
	"time"

	"omnimail/internal/config"
	"omnimail/internal/mailproto"
)

func TestSchedulerEventDrivenImmediateWakeup(t *testing.T) {
	sess := openTestOutboxSession(t)
	settings := config.LoadProfileSettings(sess.ProfileDir)

	deliveredCh := make(chan struct{}, 1)
	sched := NewScheduler(nil, nil)
	sched.SetTransportOverride(func(_ context.Context, _ mailproto.EndpointConfig, _ string, _ []string, _ []byte) error {
		select {
		case deliveredCh <- struct{}{}:
		default:
		}
		return nil
	})
	sched.OnSessionOpened(sess)
	t.Cleanup(func() { sched.OnSessionClosing(sess) })

	// 等待空队列进入静默休眠后再入队新任务，验证 wakeCh 能立即唤醒而不依赖 1s 轮询
	time.Sleep(40 * time.Millisecond)

	draft, err := CreateDraft(sess.DB, settings, CreateDraftRequest{
		Mode:      "new",
		PrefillTo: []string{"bob@example.com"},
		Subject:   "Event Wakeup",
		Body:      "Immediate wake check",
	})
	if err != nil {
		t.Fatalf("CreateDraft: %v", err)
	}

	start := time.Now()
	if _, err := sched.SendDraft(sess, SendDraftRequest{
		DraftID:          draft.ID,
		BypassUndoWindow: true,
	}); err != nil {
		t.Fatalf("SendDraft: %v", err)
	}

	select {
	case <-deliveredCh:
		if elapsed := time.Since(start); elapsed > 600*time.Millisecond {
			t.Fatalf("expected immediate event-driven wakeup (<600ms), took %s", elapsed)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for event-driven outbox wakeup")
	}
}
