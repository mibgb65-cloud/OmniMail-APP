package mcpserver

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"omnimail/internal/events"
)

func TestMailNavigationRejectsUnavailableTargets(t *testing.T) {
	prof, _, mgr, bus, _ := newTestEnv(t)
	sess, err := prof.ActiveSession()
	if err != nil {
		t.Fatal(err)
	}
	seedTestAccountsAndMails(t, sess.DB)
	guard := &GuardContext{Session: sess, Client: ClientKeyDTO{AllowedAccountIDs: []string{"acc-work"}}}
	emitted := 0
	bus.Subscribe(func(name string, _ any) {
		if name == events.AgentUINavigate {
			emitted++
		}
	})
	if _, err := sess.DB.Exec("UPDATE messages SET folder='trash' WHERE id='m-normal'"); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"missing", "m-priv", "m-normal"} {
		raw, _ := json.Marshal(map[string]string{"route": "mail", "folder": "inbox", "mailId": id})
		if _, err := mgr.toolUINavigate(guard, raw); err == nil {
			t.Errorf("不应成功打开 %s", id)
		}
	}
	if emitted != 0 {
		t.Fatal("不可用邮件不应触发界面切换")
	}
}

func TestMailNavigationNeedsReaderConfirmation(t *testing.T) {
	prof, _, mgr, bus, _ := newTestEnv(t)
	sess, err := prof.ActiveSession()
	if err != nil {
		t.Fatal(err)
	}
	seedTestAccountsAndMails(t, sess.DB)
	ctx, cancel := context.WithTimeout(sess.Ctx, 100*time.Millisecond)
	defer cancel()
	guard := &GuardContext{Session: sess, Ctx: ctx, Client: ClientKeyDTO{AllAccounts: true}}
	var dispatched bool
	bus.Subscribe(func(name string, _ any) {
		if name == events.AgentUINavigate {
			dispatched = true
		}
	})
	_, err = mgr.toolUINavigate(guard, json.RawMessage(`{"route":"mail","mailId":"m-normal"}`))
	if err == nil || !dispatched {
		t.Fatal("只送达事件时不得报告已打开邮件")
	}
}
