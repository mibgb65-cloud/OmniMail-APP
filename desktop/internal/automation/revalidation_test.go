package automation

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"omnimail/internal/conditions"
	"omnimail/internal/mailproto"
)

func TestRejectIncompatibleWorkflowParts(t *testing.T) {
	leaf := conditions.Condition{Field: "subject", Value: "报价"}
	group := conditions.Condition{Mode: "OR"}
	for range 32 {
		group.Children = append(group.Children, leaf)
	}
	for _, w := range []Workflow{
		{Event: "unknown"}, {Event: "matched"}, {Event: "received", Count: 1},
		{Event: "automated", SkipAutomatic: true}, {Event: "manual", Batch: 10},
		{Event: "received", Conditions: []conditions.Condition{group}, Exclude: []conditions.Condition{group}},
		{Event: "contact_changed", Conditions: []conditions.Condition{group}},
		{Event: "schedule", Conditions: []conditions.Condition{leaf}},
		{Event: "meeting_before", Workdays: 1}, {Event: "await_me", Workdays: 1, Minutes: 5},
		{Event: "await_reply", Workdays: 366}, {Event: "unlocked", Accounts: []string{"a"}},
		{Event: "received", Batch: 1, Semantic: "有报价"}, {Event: "rule_hit"},
	} {
		if err := w.validateFilter(); err == nil {
			t.Errorf("接受了无效条件 %+v", w)
		}
	}
	for _, w := range []Workflow{
		{Event: "before_send", Delay: 1, Actions: []Action{{Type: "block", Target: "禁止"}}},
		{Event: "received", Actions: []Action{{Type: "star"}, {Type: "agent"}}},
		{Event: "received", Actions: []Action{{Type: "star", Target: "L"}}},
		{Event: "todo_created", Actions: []Action{{Type: "archive"}}},
		{Event: "sent", Actions: []Action{{Type: "remind", Days: 1}}},
	} {
		if err := w.validateActions(); err == nil {
			t.Errorf("接受了无效操作 %+v", w)
		}
	}
}

func TestRuleScopePauseAndTaskEdits(t *testing.T) {
	f := flows(t)
	f.exec(`INSERT INTO inbox_rules(id,name,conditions_json,actions_json,account_scope,updated_at) VALUES ('r','业务','[]','[]','b',1)`)
	w := Workflow{Event: "rule_hit", Target: "r", Accounts: []string{"a"}, Delay: 5, Actions: []Action{{Type: "notify"}}}
	if _, err := Save(t.Context(), f.db, Task{Name: "test", Enabled: true, Workflow: &w}, f.now); err == nil {
		t.Fatal("允许了互斥的邮箱范围")
	}
	f.exec(`UPDATE inbox_rules SET account_scope='a'`)
	task := f.save(w)
	f.mail("one", f.now)
	f.exec(`INSERT INTO rule_hit_logs(rule_id,message_id,hit_at) VALUES ('r','one',1)`)
	f.ingest("one", "inbox")
	f.dispatch()
	f.exec(`UPDATE inbox_rules SET enabled=0`)
	f = f.advance(6 * time.Minute)
	f.expect("rule_hit/skipped")
	f.exec(`UPDATE inbox_rules SET enabled=1`)
	f.mail("two", f.now)
	f.exec(`INSERT INTO rule_hit_logs(rule_id,message_id,hit_at) VALUES ('r','two',1)`)
	f.ingest("two", "inbox")
	f.dispatch()
	task.Enabled = false
	if _, err := Save(t.Context(), f.db, task, f.now); err != nil {
		t.Fatal(err)
	}
	f.advance(time.Hour).expect("")
	f.count("SELECT count(*) FROM agent_automation_runs WHERE status='interrupted' AND reason='changed'", 1)
}

func TestStaleContactAndAttachment(t *testing.T) {
	f := flows(t)
	f.mail("mail", f.now)
	f.exec(`INSERT INTO contacts(id,email,name,source_account_id,updated_at) VALUES('c','contact@example.test','联系人','a',1);
 INSERT INTO attachments(id,message_id,filename,status) VALUES('file','mail','清单.pdf','pending')`)
	f.save(Workflow{Event: "group_join", Target: "客户", Delay: 1})
	f.save(Workflow{Event: "vip", Delay: 1})
	f.save(Workflow{Event: "downloaded", Delay: 1})
	f.exec(`UPDATE contacts SET groups_json='["客户"]',is_vip=1;
 UPDATE attachments SET status='ready',blob_sha256='x'`)
	f.dispatch()
	f.exec(`UPDATE contacts SET groups_json='[]',is_vip=0;
 UPDATE attachments SET status='pending'`)
	f.advance(2 * time.Minute).expect("group_join/skipped vip/skipped downloaded/skipped")
}

func TestRecurringMeetingRemovedDuringDelay(t *testing.T) {
	f := flows(t)
	f.now = f.now.Truncate(time.Second)
	start := f.now.Add(12 * time.Minute).UnixMilli()
	series := &mailproto.InviteSchedule{Rule: "FREQ=DAILY;COUNT=3"}
	f.save(Workflow{Event: "meeting_before", Minutes: 10, Delay: 2})
	f.exec(`INSERT INTO calendar_events(uid,account_id,source,method,start_at,end_at,timezone,schedule_json) VALUES('meeting','a','ics','REQUEST',?,?,'UTC',?)`, start, start+600000, series.JSON())
	f = f.advance(2 * time.Minute)
	f.expect("")
	series.Excluded = []int64{start}
	f.exec(`UPDATE calendar_events SET schedule_json=?`, series.JSON())
	f = f.advance(2 * time.Minute)
	f.expect("meeting_before/skipped")
	f = f.advance(24*time.Hour - 2*time.Minute)
	f.advance(2 * time.Minute).expect("meeting_before")
}

func TestLibraryReplacedDuringDelay(t *testing.T) {
	f := flows(t)
	f.save(Workflow{Event: "library_changed", Delay: 1})
	dir := t.TempDir()
	name := filepath.Join(dir, "记录.txt")
	scan := func() {
		if err := ScanLibrary(t.Context(), f.db, dir, f.now); err != nil {
			t.Fatal(err)
		}
	}
	scan()
	for i, body := range []string{"a", "bcd"} {
		if err := os.WriteFile(name, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
		f = f.advance(time.Minute)
		if i == 0 {
			scan()
		}
	}
	f.dispatch()
	j, err := claimAt(t.Context(), f.db, dir, f.now)
	if err != nil || j == nil || j.Status != "skipped" {
		t.Fatal(j, err)
	}
}

func TestMatchResetByReminderRemoval(t *testing.T) {
	f := flows(t)
	f.save(Workflow{Event: "matched", Conditions: []conditions.Condition{{Field: "waiting", Value: "true"}}})
	f.mail("id", f.now)
	const add = `INSERT INTO reply_reminders(message_id,due_at,days) VALUES('id',1,1)`
	f.exec(add)
	f.expect("matched")
	f.exec("DELETE FROM reply_reminders")
	f.exec(add)
	f.expect("matched")
	f.exec("UPDATE messages SET is_starred=1")
	f.expect("")
}
