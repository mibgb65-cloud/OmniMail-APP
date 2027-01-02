package main

import (
	"context"
	"slices"
	"sync"
	"time"

	"omnimail/internal/events"
	"omnimail/services"
)

type toastAccount struct {
	system, filed, systemFiled toastGroup
}
type toastAccountKey struct{ profile, account string }
type toastKey struct {
	mail  string
	owner toastAccountKey
}
type toastMessage struct {
	title, body string
	target      events.OpenMailIntent
}
type SystemToastQueue struct {
	mu       sync.Mutex
	accounts map[toastAccountKey]*toastAccount
	order    []toastAccountKey
	recent   []toastKey
	pending  map[toastKey]services.NotifyMailEvent
	bus      *events.Bus
	seq      int
	deadline time.Time
	window   time.Duration
	wake     chan struct{}
	done     chan struct{}
	ctx      context.Context
	cancel   context.CancelFunc
	send     func(context.Context, toastMessage) error
}

func startSystemToastQueue(bus *events.Bus) *SystemToastQueue {
	q := newSystemToastQueue(1800*time.Millisecond, showSystemToast)
	q.bus = bus
	return q
}
func newSystemToastQueue(window time.Duration, send func(context.Context, toastMessage) error) *SystemToastQueue {
	ctx, cancel := context.WithCancel(context.Background())
	q := &SystemToastQueue{
		accounts: map[toastAccountKey]*toastAccount{}, pending: map[toastKey]services.NotifyMailEvent{}, window: window,
		wake: make(chan struct{}, 1), done: make(chan struct{}), ctx: ctx, cancel: cancel, send: send,
	}
	go q.run()
	return q
}
func (q *SystemToastQueue) signal() {
	select {
	case q.wake <- struct{}{}:
	default:
	}
}
func (q *SystemToastQueue) resetLocked() {
	clear(q.accounts)
	clear(q.pending)
	q.order, q.recent, q.deadline, q.seq = nil, nil, time.Time{}, 0
}
func (q *SystemToastQueue) EnqueueMail(ev services.NotifyMailEvent) {
	if ev.MailID == "" {
		return
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	owner := toastAccountKey{ev.ProfileID, ev.AccountID}
	key := toastKey{ev.MailID, owner}
	_, exists := q.pending[key]
	if q.ctx.Err() != nil || exists && ev.FiledTo == "" {
		return
	}
	wasEmpty := len(q.accounts) == 0
	if q.accounts[owner] == nil {
		q.accounts[owner] = &toastAccount{}
		q.order = append(q.order, owner)
	}
	// 归类可晚于普通来信，也可能先完成。合并窗口内同一封邮件只计一次，保留最终去向。
	if !exists {
		if len(q.recent) == 500 {
			q.fold(q.recent[0])
			delete(q.pending, q.recent[0])
			q.recent = q.recent[1:]
		}
		q.recent = append(q.recent, key)
	}
	ev.Sender = limitToastText(ev.Sender, 120)
	ev.Subject = limitToastText(ev.Subject, 240)
	ev.AccountTag = limitToastText(ev.AccountTag, 64)
	q.pending[key] = ev
	if wasEmpty {
		q.deadline = time.Now().Add(q.window)
		q.signal()
	}
}

func (q *SystemToastQueue) ClearPending(accountID string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if accountID == "" {
		q.resetLocked()
		q.signal()
		return
	}
	q.order = slices.DeleteFunc(q.order, func(owner toastAccountKey) bool {
		if owner.account != accountID {
			return false
		}
		delete(q.accounts, owner)
		return true
	})
	q.recent = slices.DeleteFunc(q.recent, func(key toastKey) bool {
		if key.owner.account == accountID {
			delete(q.pending, key)
			return true
		}
		return false
	})
	if len(q.accounts) == 0 {
		q.deadline = time.Time{}
		q.signal()
	}
}

func (q *SystemToastQueue) Stop() { q.cancel(); <-q.done; q.ClearPending("") }

func (q *SystemToastQueue) run() {
	defer close(q.done)
	for q.ctx.Err() == nil {
		q.mu.Lock()
		var timer *time.Timer
		var tick <-chan time.Time
		if len(q.accounts) > 0 {
			if wait := time.Until(q.deadline); wait > 0 {
				timer = time.NewTimer(wait)
				tick = timer.C
			} else {
				batch := q.take()
				q.mu.Unlock()
				q.deliver(batch)
				continue
			}
		}
		q.mu.Unlock()
		select {
		case <-q.ctx.Done():
		case <-q.wake:
		case <-tick:
		}
		if timer != nil {
			timer.Stop()
		}
	}
}
