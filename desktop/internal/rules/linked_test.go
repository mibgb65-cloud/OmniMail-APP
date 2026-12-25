package rules

import (
	"testing"
	"time"

	"omnimail/internal/automation"
	"omnimail/internal/conditions"
	"omnimail/internal/storage"
)

func TestRecordOnlyRuleLinksManualHitAndExclusion(t *testing.T) {
	db, err := storage.OpenProfileDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer storage.CheckpointAndClose(db)
	_, err = db.Exec(`INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at)
 VALUES('a','Sales','S','team@example.test','imap','IMAP','imap','localhost',143,'none','localhost',25,'none',1);
 INSERT INTO threads(id,account_id,subject,last_msg_at) VALUES('thread','a','测试',1);
 INSERT INTO messages(id,account_id,thread_id,folder,subject,received_at,sent_at) VALUES('one','a','thread','inbox','客户询价',1,1),('two','a','thread','inbox','询价已作废',2,2)`)
	if err != nil {
		t.Fatal(err)
	}
	rule, err := SaveRule(db, InboxRuleDTO{Name: "询价", Enabled: true, AccountScope: "a", Conditions: []conditions.Condition{
		{Field: "subject", Value: "询价"}, {Mode: "OR", Negate: true, Children: []conditions.Condition{{Field: "subject", Value: "作废"}}},
	}, ActionType: "record"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = automation.Save(t.Context(), db, automation.Task{Name: "通知", Enabled: true, Workflow: &automation.Workflow{Event: "rule_hit", Target: rule.ID, Actions: []automation.Action{{Type: "notify"}}}}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	p, err := PreviewRule(db, rule)
	if err != nil || p.HitCount != 1 || p.Samples[0].ID != "one" {
		t.Fatal(p, err)
	}
	if more, err := automation.Dispatch(t.Context(), db, time.Now()); err != nil || more {
		t.Fatal("预览触发了自动化", err)
	}
	if count, err := RunRuleNow(db, rule.ID); err != nil || count != 1 {
		t.Fatal(count, err)
	}
	if _, err = automation.Dispatch(t.Context(), db, time.Now()); err != nil {
		t.Fatal(err)
	}
	j, err := automation.Claim(t.Context(), db, "")
	if err != nil || j == nil || j.Status != "completed" || j.MailID != "one" {
		t.Fatal(j, err)
	}
	var n int
	if err = db.QueryRow(`SELECT count(*) FROM messages WHERE folder='inbox' AND is_unread=1 AND is_starred=0`).Scan(&n); err != nil || n != 2 {
		t.Fatal(n, err)
	}
	rule.Actions = append(rule.Actions, RuleAction{Type: "archive"})
	if _, err = SaveRule(db, rule); err == nil {
		t.Fatal("仅记录命中与移动邮件互斥")
	}
}
