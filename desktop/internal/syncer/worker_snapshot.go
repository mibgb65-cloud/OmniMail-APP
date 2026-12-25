package syncer

import (
	"sync"
	"time"
)

type triggerMode uint8

const (
	triggerModeNone triggerMode = iota
	triggerModeInboxOnly
	triggerModeFull
)

// WorkerSnapshot 记录单个邮箱后台同步协程的实时运行快照（供诊断包与排障视图读取，不含邮件正文或凭据）。
type WorkerSnapshot struct {
	AccountID      string `json:"accountId"`
	Running        bool   `json:"running"`
	TriggerSource  string `json:"triggerSource,omitempty"`
	Stage          string `json:"stage,omitempty"`
	CurrentMailbox string `json:"currentMailbox,omitempty"`
	Route          string `json:"route,omitempty"`
	StartedAtMs    int64  `json:"startedAtMs,omitempty"`
	ElapsedMs      int64  `json:"elapsedMs,omitempty"`
}

type workerStateTracker struct {
	mu          sync.Mutex
	pending     triggerMode
	source      string
	inboxSource string
	snap        WorkerSnapshot
}

func (t *workerStateTracker) requestTrigger(mode triggerMode, source string) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if mode == triggerModeInboxOnly {
		t.inboxSource = source
	}
	if mode > t.pending {
		t.pending = mode
		t.source = source
		return true
	}
	if t.pending == triggerModeNone {
		t.pending = triggerModeFull
		t.source = source
		return true
	}
	return false
}

func (t *workerStateTracker) consumeTrigger() (triggerMode, string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	mode, src := t.pending, t.source
	t.pending, t.source, t.inboxSource = triggerModeNone, "", ""
	return mode, src
}

func (t *workerStateTracker) hasInboxTrigger() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.inboxSource != ""
}

func (t *workerStateTracker) consumeInboxTrigger() (string, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	source := t.inboxSource
	t.inboxSource = ""
	if t.pending == triggerModeInboxOnly {
		t.pending, t.source = triggerModeNone, ""
	}
	return source, t.pending != triggerModeNone
}

func (t *workerStateTracker) beginCycle(accountID, source string, now time.Time) int64 {
	ms := now.UnixMilli()
	t.mu.Lock()
	t.snap = WorkerSnapshot{
		AccountID:     accountID,
		Running:       true,
		TriggerSource: source,
		StartedAtMs:   ms,
	}
	t.mu.Unlock()
	return ms
}

func (t *workerStateTracker) updateStage(stage, mailbox string) int64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.snap.Stage = stage
	if mailbox != "" {
		t.snap.CurrentMailbox = mailbox
	}
	return t.snap.StartedAtMs
}

func (t *workerStateTracker) setRoute(route string) {
	if route == "" {
		return
	}
	t.mu.Lock()
	t.snap.Route = route
	t.mu.Unlock()
}

func (t *workerStateTracker) endCycle(accountID string) {
	t.mu.Lock()
	route := t.snap.Route
	t.snap = WorkerSnapshot{AccountID: accountID, Running: false, Route: route}
	t.mu.Unlock()
}

func (t *workerStateTracker) snapshot(accountID string) WorkerSnapshot {
	t.mu.Lock()
	cp := t.snap
	t.mu.Unlock()
	if cp.AccountID == "" {
		cp.AccountID = accountID
	}
	if cp.Running && cp.StartedAtMs > 0 {
		cp.ElapsedMs = max(0, time.Now().UnixMilli()-cp.StartedAtMs)
	}
	return cp
}
