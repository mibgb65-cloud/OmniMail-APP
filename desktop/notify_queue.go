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
	tag    string
	count  int
	latest services.NotifyMailEvent
	seq    int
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
	seen     map[toastKey]bool
	seq      int
	deadline time.Time
	window   time.Duration
	wake     chan struct{}
	done     chan struct{}
	ctx      context.Context
	cancel   context.CancelFunc
	send     func(context.Context, toastMessage) error
}

func startSystemToastQueue() *SystemToastQueue {
	return newSystemToastQueue(1800*time.Millisecond, showSystemToast)
}
func newSystemToastQueue(window time.Duration, send func(context.Context, toastMessage) error) *SystemToastQueue {
	ctx, cancel := context.WithCancel(context.Background())
	q := &SystemToastQueue{
		accounts: map[toastAccountKey]*toastAccount{}, seen: map[toastKey]bool{}, window: window,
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
	clear(q.seen)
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
	if q.ctx.Err() != nil || q.seen[key] {
		return
	}
	wasEmpty := len(q.accounts) == 0
	a := q.accounts[owner]
	if a == nil {
		a = &toastAccount{}
		q.accounts[owner] = a
		q.order = append(q.order, owner)
	}
	// 生产事件只在首次入库时产生；内存再按最近 500 个 ID 去重，溢出不丢计数和最新摘要。
	if len(q.recent) == 500 {
		delete(q.seen, q.recent[0])
		q.recent = q.recent[1:]
	}
	q.recent = append(q.recent, key)
	q.seen[key] = true
	a.count++
	ev.Sender = limitToastText(ev.Sender, 120)
	ev.Subject = limitToastText(ev.Subject, 240)
	ev.AccountTag = limitToastText(ev.AccountTag, 64)
	q.seq++
	a.latest, a.seq = ev, q.seq
	if ev.AccountTag != "" {
		a.tag = ev.AccountTag
	}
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
			delete(q.seen, key)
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
				msg := q.take()
				q.mu.Unlock()
				if q.ctx.Err() == nil {
					msg.title, msg.body = limitToastText(msg.title, 120), limitToastText(msg.body, 240)
					_ = q.send(q.ctx, msg)
				}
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

func (q *SystemToastQueue) take() toastMessage {
	var latest *toastAccount
	var tags []string
	seen := map[string]bool{}
	count := 0
	for _, id := range q.order {
		a := q.accounts[id]
		count += a.count
		if latest == nil || latest.seq < a.seq {
			latest = a
		}
		if a.tag != "" && !seen[a.tag] {
			seen[a.tag] = true
			tags = append(tags, a.tag)
		}
	}
	ev := latest.latest
	q.resetLocked()
	target := events.OpenMailIntent{ProfileID: ev.ProfileID, AccountID: ev.AccountID, MailID: ev.MailID}
	title, body := formatMailToast(ev, count, tags)
	return toastMessage{title, body, target}
}
