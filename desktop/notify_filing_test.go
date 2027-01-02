package main

import (
	"context"
	"strings"
	"testing"
	"time"

	"omnimail/internal/events"
	"omnimail/services"
)

func TestFiledMailDelivery(t *testing.T) {
	var desktop []toastMessage
	var ui []events.MailFiledPayload
	q := newSystemToastQueue(time.Hour, func(_ context.Context, msg toastMessage) error {
		desktop = append(desktop, msg)
		return nil
	})
	defer q.Stop()
	q.bus = events.NewBus()
	q.bus.Subscribe(func(name string, payload any) {
		if name == events.MailFiled {
			ui = append(ui, payload.(events.MailFiledPayload))
		}
	})
	flush := func() {
		q.mu.Lock()
		batch := q.take()
		q.mu.Unlock()
		q.deliver(batch)
	}
	ordinary := services.NotifyMailEvent{ProfileID: "p", AccountID: "a", MailID: "m", AccountTag: "工作", Subject: "482910"}
	filed := ordinary
	filed.FiledTo = "客户/德国"
	for _, pair := range [][]services.NotifyMailEvent{{ordinary, filed}, {filed, ordinary}} {
		ui, desktop = nil, nil
		for _, ev := range pair {
			q.NotifyIncoming(ev)
		}
		q.NotifyIncoming(filed)
		flush()
		if len(ui) != 1 || ui[0].Count != 1 || ui[0].FolderName != filed.FiledTo || ui[0].AccountTag != "工作" {
			t.Fatal(ui)
		}
		if len(desktop) != 1 || desktop[0].target != ui[0].OpenMailIntent || desktop[0].body != "工作 · 客户/德国" || strings.Contains(desktop[0].title, "482910") {
			t.Fatal(desktop)
		}
	}
	ui, desktop = nil, nil
	q.NotifyIncoming(filed)
	other := ordinary
	other.MailID = "later"
	q.NotifyIncoming(other)
	filed.FiledTo = "客户/欧洲"
	q.NotifyIncoming(filed)
	flush()
	if len(desktop) != 1 || !strings.Contains(desktop[0].title, "2 封新邮件，1 封已自动归类") || !strings.Contains(desktop[0].body, filed.FiledTo) || desktop[0].target.MailID != other.MailID {
		t.Fatal("混合来信应显示归类去向，并按新邮件的到达顺序定位", desktop)
	}
	if len(ui) != 1 || ui[0].Count != 1 || ui[0].MailID != filed.MailID || ui[0].FolderName != filed.FiledTo {
		t.Fatal(ui)
	}
	ui, desktop = nil, nil
	q.NotifyIncoming(ordinary)
	filed.InAppOnly = true
	q.NotifyIncoming(filed)
	filed.MailID, filed.FiledTo = "next", "订单"
	q.NotifyIncoming(filed)
	flush()
	if len(desktop) != 0 || len(ui) != 1 || ui[0].MailID != "next" || ui[0].Count != 2 || ui[0].FolderName != "订单" {
		t.Fatal(ui, desktop)
	}
	ctx, cancel := context.WithCancel(t.Context())
	filed.InAppOnly, filed.SessionContext = false, ctx
	q.NotifyIncoming(filed)
	cancel()
	flush()
	if len(ui) != 1 || len(desktop) != 0 {
		t.Fatal("已退出空间仍提示")
	}
}
