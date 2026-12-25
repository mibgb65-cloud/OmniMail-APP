package services

import (
	"testing"
	"time"

	"omnimail/internal/automation"
	"omnimail/internal/conditions"
	"omnimail/internal/mailproto"
	"omnimail/internal/rules"
	"omnimail/internal/syncer"
)

func TestInboxRulesToWorkflow(t *testing.T) {
	svc, sess, driver := testAutomations(t)
	pipeline := NewMailPipelineCoordinator(svc.mgr, nil)
	AttachAutomationRuntime(pipeline, svc)
	_, err := sess.DB.Exec(`INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at)
 VALUES ('a','Test','T','team@example.test','imap','IMAP','imap','localhost',143,'none','localhost',25,'none',1);
 INSERT INTO remote_mailboxes(id,account_id,remote_name,local_folder,updated_at) VALUES ('mb','a','INBOX','inbox',1);
 INSERT INTO labels VALUES('L','报价','#123456')`)
	if err != nil {
		t.Fatal(err)
	}
	c := []conditions.Condition{
		{Mode: "OR", Children: []conditions.Condition{{Field: "subject", Operator: "contains_any", Value: "RFQ, 询价"}, {Field: "sender_domain", Value: "buyer.test"}}},
		{Field: "direct", Value: "true"},
		{Mode: "OR", Negate: true, Children: []conditions.Condition{{Field: "subject", Value: "作废"}, {Field: "body", Value: "忽略"}}},
	}
	r, err := rules.SaveRule(sess.DB, rules.InboxRuleDTO{Name: "报价", Enabled: true, StopMatching: true, Priority: 10, Conditions: c, Actions: []rules.RuleAction{{Type: "archive"}, {Type: "add_label", Target: "L"}}})
	if err != nil {
		t.Fatal(err)
	}
	lower, err := rules.SaveRule(sess.DB, rules.InboxRuleDTO{Name: "后续", Enabled: true, Priority: 20, Conditions: c, ActionType: "mark_read"})
	if err != nil {
		t.Fatal(err)
	}
	save := func(w automation.Workflow) automation.Task {
		task, err := svc.SaveAutomation("personal", automation.Task{Name: w.Event, Prompt: "处理", Workflow: &w, Enabled: true})
		if err != nil {
			t.Fatal(err)
		}
		return task
	}
	save(automation.Workflow{Event: "rule_hit", Target: lower.ID, Actions: []automation.Action{{Type: "agent"}}})
	save(automation.Workflow{Event: "label_add", Target: "L", Conditions: []conditions.Condition{{Field: "folder", Value: "inbox"}}, Actions: []automation.Action{{Type: "agent"}}})
	job := save(automation.Workflow{Event: "rule_hit", Target: r.ID, Conditions: []conditions.Condition{{Field: "folder", Value: "archive"}, {Field: "label", Value: "L"}, {Field: "unread", Value: "true"}}, Actions: []automation.Action{{Type: "star"}, {Type: "notify", Target: "已整理"}}})
	var uid uint32
	ingest := func(source syncer.IngestSource, subject, body, rfc string) string {
		t.Helper()
		uid++
		p := &mailproto.ParsedEmail{Sender: mailproto.EmailAddress{Email: "someone@vendor.test"}, To: []mailproto.EmailAddress{{Email: "team@example.test"}}, Subject: subject, BodyText: body, RFCMessageID: rfc, SentAt: time.Now()}
		id, _, err := syncer.IngestMessage(sess.DB, sess.Blobs, pipeline, syncer.IngestInput{Source: source, AccountID: "a", AccountEmail: "team@example.test", RemoteMailboxID: "mb", RemoteUID: uid, Parsed: p, Folder: "inbox", ReceivedAt: time.Now(), IsUnread: true})
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	ingest(syncer.IngestSourceInitial, "询价", "", "old")
	ingest(syncer.IngestSourceBackfill, "询价", "", "history")
	ingest(syncer.IngestSourceIncremental, "RFQ 作废", "", "exclude1")
	ingest(syncer.IngestSourceIncremental, "询价", "忽略", "exclude2")
	id := ingest(syncer.IngestSourceIncremental, "rfq", "请报价", "active")
	ingest(syncer.IngestSourceIncremental, "rfq", "请报价", "active")
	run := awaitRun(t, svc, "completed")
	if run.TaskID != job.ID || run.SessionID != "" || run.Event != "rule_hit" {
		t.Fatal(run)
	}
	var count int
	err = sess.DB.QueryRow(`SELECT count(*) FROM messages WHERE folder='archive' AND is_starred=1 AND id=?`, id).Scan(&count)
	if err != nil || count != 1 {
		t.Fatal("归档后未继续执行", err)
	}
	if state, err := svc.ListAutomations("personal"); err != nil || len(state.Runs) != 1 {
		t.Fatal("历史补齐或重复入库意外触发", state.Runs, err)
	}
	if len(driver.started) > 0 {
		t.Fatal("意外启动智能体")
	}
	result, err := svc.PreviewAutomation("personal", *job.Workflow)
	if err != nil || result.HitCount != 4 {
		t.Fatal("历史规则命中应可预览", result, err)
	}
}

func TestLocalAutomationDuringAgentRun(t *testing.T) {
	svc, sess, driver := testAutomations(t)
	save := func(w *automation.Workflow) automation.Task {
		t.Helper()
		task, err := svc.SaveAutomation("personal", automation.Task{Name: "提醒", Enabled: true, Cadence: "daily", LocalTime: "09:01", Prompt: "汇总", Workflow: w})
		if err != nil {
			t.Fatal(err)
		}
		return task
	}
	agent := save(nil)
	local := save(&automation.Workflow{Event: "schedule", Actions: []automation.Action{{Type: "notify"}}})
	if err := svc.RunAutomationNow("personal", agent.ID, agent.Revision); err != nil {
		t.Fatal(err)
	}
	select {
	case <-driver.started:
	case <-time.After(4 * time.Second):
		t.Fatal("没有启动智能体")
	}
	defer close(driver.release)
	if err := svc.RunAutomationNow("personal", local.ID, local.Revision); err != nil {
		t.Fatal(err)
	}
	for until := time.Now().Add(4 * time.Second); time.Now().Before(until); {
		var ok bool
		err := sess.DB.QueryRow(`SELECT EXISTS(SELECT 1 FROM agent_automation_runs WHERE task_id=? AND status='completed') AND EXISTS(SELECT 1 FROM agent_automation_runs WHERE task_id=? AND status='running')`, local.ID, agent.ID).Scan(&ok)
		if err != nil {
			t.Fatal(err)
		}
		if ok {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("本地通知被智能体阻塞")
}
