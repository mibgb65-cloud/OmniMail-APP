package main

import (
	"fmt"
	"slices"

	"omnimail/internal/events"
	"omnimail/services"
)

type toastGroup struct {
	count, seq int
	latest     services.NotifyMailEvent
}

func (g *toastGroup) record(ev services.NotifyMailEvent, seq int) {
	g.count++
	g.latest, g.seq = ev, seq
}

func (g *toastGroup) merge(other toastGroup) {
	if other.count == 0 || !other.active() {
		return
	}
	g.count += other.count
	if other.seq > g.seq {
		g.latest, g.seq = other.latest, other.seq
	}
}

func (g toastGroup) active() bool {
	ctx := g.latest.SessionContext
	return ctx == nil || ctx.Err() == nil
}

func (g toastGroup) target() events.OpenMailIntent {
	ev := g.latest
	return events.OpenMailIntent{ProfileID: ev.ProfileID, AccountID: ev.AccountID, MailID: ev.MailID}
}

type toastBatch struct {
	toastAccount
	tags []string
}

// 最近 500 封允许自动化补充或覆盖去向，更早的邮件只保留分组计数和摘要。
func (q *SystemToastQueue) fold(key toastKey) {
	ev := q.pending[key]
	if ev.SessionContext != nil && ev.SessionContext.Err() != nil {
		return
	}
	a := q.accounts[key.owner]
	q.seq++
	if ev.FiledTo != "" {
		a.filed.record(ev, q.seq)
	}
	if ev.InAppOnly {
		return
	}
	a.system.record(ev, q.seq)
	if ev.FiledTo != "" {
		a.systemFiled.record(ev, q.seq)
	}
}

func (q *SystemToastQueue) take() toastBatch {
	var batch toastBatch
	for _, key := range q.recent {
		q.fold(key)
	}
	for _, id := range q.order {
		a := q.accounts[id]
		batch.filed.merge(a.filed)
		batch.system.merge(a.system)
		batch.systemFiled.merge(a.systemFiled)
		tag := a.system.latest.AccountTag
		if tag != "" && a.system.active() && !slices.Contains(batch.tags, tag) {
			batch.tags = append(batch.tags, tag)
		}
	}
	q.resetLocked()
	return batch
}

func (q *SystemToastQueue) deliver(batch toastBatch) {
	if q.ctx.Err() != nil {
		return
	}
	if g := batch.filed; g.count > 0 && g.active() {
		q.bus.Emit(events.MailFiled, events.MailFiledPayload{
			OpenMailIntent: g.target(), Count: g.count,
			AccountTag: g.latest.AccountTag, FolderName: g.latest.FiledTo,
		})
	}
	g := batch.system
	if g.count == 0 || !g.active() {
		return
	}
	title, body := batch.systemText()
	_ = q.send(q.ctx, toastMessage{limitToastText(title, 120), limitToastText(body, 240), g.target()})
}

func (batch toastBatch) systemText() (string, string) {
	g := batch.system
	filed := batch.systemFiled
	if filed.count == 0 {
		return formatMailToast(g.latest, g.count, batch.tags)
	}
	ev := filed.latest
	path := ev.FiledTo
	if ev.AccountTag != "" {
		path = ev.AccountTag + " · " + path
	}
	if ev.Language == "en-US" {
		if g.count == 1 {
			return "New email automatically filed", path
		}
		return fmt.Sprintf("%d new emails · %d automatically filed", g.count, filed.count), "Latest filing: " + path
	}
	if g.count == 1 {
		return "新邮件已自动归类", path
	}
	return fmt.Sprintf("收到 %d 封新邮件，%d 封已自动归类", g.count, filed.count), "最近归类至「" + path + "」"
}
