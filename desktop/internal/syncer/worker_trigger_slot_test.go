package syncer

import (
	"context"
	"testing"
	"time"
)

func TestIDLECanUseReservedSlotWhileFullSyncWaits(t *testing.T) {
	worker, sess, _ := newOrdinaryIMAPFixture(t, true, 3)
	worker.ctx = sess.Ctx
	worker.sem = make(chan struct{}, maxConcurrentAccountSyncs-1)
	worker.inboxSem = make(chan struct{}, 1)
	worker.wakeCh = make(chan struct{}, 1)
	for range cap(worker.sem) {
		worker.sem <- struct{}{}
	}
	worker.state.requestTrigger(triggerModeFull, "poll")
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	worker.ctx = ctx
	slot := make(chan chan struct{}, 1)
	go func() { slot <- worker.waitTriggeredSlot() }()
	worker.TriggerInboxOnly("idle")
	if got := <-slot; got != worker.inboxSem {
		t.Fatal("IDLE 没有获得保留槽位")
	}
	<-worker.inboxSem
	if source, pending := worker.state.consumeInboxTrigger(); source != "idle" || !pending {
		t.Fatal("保留槽位应处理 IDLE 并保留原来的全量同步请求", source, pending)
	}
	if mode, source := worker.state.consumeTrigger(); mode != triggerModeFull || source != "poll" {
		t.Fatal("常规同步请求丢失", mode, source)
	}
}
