package main

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"omnimail/services"
)

type toastAccount struct {
	tag    string
	count  int
	latest services.NotifyMailEvent
	seq    int
}
type toastKey struct{ mail, account string }
type SystemToastQueue struct {
	mu       sync.Mutex
	accounts map[string]*toastAccount
	order    []string
	recent   []toastKey
	seen     map[string]bool
	seq      int
	deadline time.Time
	window   time.Duration
	wake     chan struct{}
	done     chan struct{}
	ctx      context.Context
	cancel   context.CancelFunc
	send     func(context.Context, string, string) error
}

func startSystemToastQueue() *SystemToastQueue {
	return newSystemToastQueue(1800*time.Millisecond, showPrivacySystemToast)
}
func newSystemToastQueue(window time.Duration, send func(context.Context, string, string) error) *SystemToastQueue {
	ctx, cancel := context.WithCancel(context.Background())
	q := &SystemToastQueue{
		accounts: map[string]*toastAccount{}, seen: map[string]bool{}, window: window,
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
	if q.ctx.Err() != nil || q.seen[ev.MailID] {
		return
	}
	wasEmpty := len(q.accounts) == 0
	a := q.accounts[ev.AccountID]
	if a == nil {
		a = &toastAccount{}
		q.accounts[ev.AccountID] = a
		q.order = append(q.order, ev.AccountID)
	}
	// 生产事件只在首次入库时产生；内存再按最近 500 个 ID 去重，溢出不丢计数和最新摘要。
	if len(q.recent) == 500 {
		delete(q.seen, q.recent[0].mail)
		q.recent = q.recent[1:]
	}
	q.recent = append(q.recent, toastKey{ev.MailID, ev.AccountID})
	q.seen[ev.MailID] = true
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
	delete(q.accounts, accountID)
	q.order = slices.DeleteFunc(q.order, func(id string) bool { return id == accountID })
	q.recent = slices.DeleteFunc(q.recent, func(key toastKey) bool {
		if key.account == accountID {
			delete(q.seen, key.mail)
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
				title, body := q.take()
				q.mu.Unlock()
				if q.ctx.Err() == nil {
					_ = q.send(q.ctx, limitToastText(title, 120), limitToastText(body, 240))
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

func (q *SystemToastQueue) take() (string, string) {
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
	prefix := ""
	if count == 1 {
		if ev.AccountTag != "" {
			prefix = ev.AccountTag + " · "
		}
		return "新邮件 · " + ev.Sender, prefix + ev.Subject
	}
	if len(tags) > 0 {
		prefix = strings.Join(tags[:min(3, len(tags))], "、")
		if len(tags) > 3 {
			prefix += fmt.Sprintf(" 等 %d 个邮箱", len(tags))
		}
		prefix += " · "
	}
	return fmt.Sprintf("收到 %d 封新邮件", count), prefix + "最新：" + ev.Sender + " - " + ev.Subject
}

func limitToastText(text string, maxRunes int) string {
	text = strings.TrimSpace(text)
	n := 0
	for pos := range text {
		if n == maxRunes {
			return text[:pos] + "…"
		}
		n++
	}
	return text
}
