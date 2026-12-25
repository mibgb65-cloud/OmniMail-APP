package automation

import (
	"omnimail/internal/conditions"
	"omnimail/internal/search"
	"testing"
	"time"
)

func TestNativeAtomicActionsAndChaining(t *testing.T) {
	f := flows(t)
	f.mail("id", f.now)
	f.subscribe("read star label_add archive todo_created")
	task := f.save(Workflow{Event: "received", Actions: []Action{{Type: "read"}, {Type: "star"}, {Type: "archive"}, {Type: "add_label", Target: "L"}, {Type: "todo", Target: "检查合同", Days: 3}, {Type: "remind", Days: 1}, {Type: "notify", Target: "已整理"}}})
	follow := f.save(Workflow{Event: "task_completed", Target: task.ID})
	f.ingest("id", "inbox")
	j := f.claim()
	if j == nil || j.Notification != "已整理" || !j.Calendar || !j.Reminder || !j.ChangedMail || len(j.MailIDs) != 1 {
		t.Fatal(j)
	}
	f.expect("task_completed")
	f.count(`SELECT count(*) FROM messages WHERE is_unread=0 AND is_starred=1 AND folder='archive'`, 1)
	f.count("SELECT count(*) FROM message_labels", 1)
	f.count("SELECT count(*) FROM imap_op_queue", 3)
	f.count("SELECT count(*) FROM calendar_events WHERE message_id='id' AND title='检查合同'", 1)
	f.count("SELECT count(*) FROM reply_reminders", 1)
	f.count("SELECT count(*) FROM agent_sessions", 0)
	f.count("SELECT count(*) FROM automation_quiet", 0)
	task.Workflow = &Workflow{Event: "task_failed", Target: follow.ID, Actions: []Action{{Type: "notify"}}}
	if _, err := Save(t.Context(), f.db, task, f.now); err == nil {
		t.Fatal("允许任务互相触发")
	}
}

func TestNativeFailureRollsBackAndNotifiesDependent(t *testing.T) {
	f := flows(t)
	f.mail("id", f.now)
	task := f.save(Workflow{Event: "received", Actions: []Action{{Type: "star"}, {Type: "notify"}, {Type: "todo", Target: "处理"}, {Type: "add_label", Target: "L"}}})
	f.save(Workflow{Event: "task_failed", Target: task.ID})
	f.ingest("id", "inbox")
	f.dispatch()
	f.exec("DELETE FROM labels WHERE id='L'")
	f.expect("received/failed task_failed")
	f.count("SELECT count(*) FROM messages WHERE is_starred=1", 0)
	f.count("SELECT count(*) FROM imap_op_queue", 0)
	f.count("SELECT count(*) FROM calendar_events", 0)
	f.count("SELECT count(*) FROM automation_quiet", 0)
}

func TestAgentBeforeActions(t *testing.T) {
	f := flows(t)
	task := f.save(Workflow{Event: "received", Actions: []Action{{Type: "agent"}, {Type: "star"}}})
	for _, event := range []string{"task_completed", "task_waiting", "task_failed"} {
		f.save(Workflow{Event: event, Target: task.ID})
	}
	for _, state := range []string{"failed", "completed"} {
		f.mail(state, f.now)
		f.ingest(state, "inbox")
		j := f.claim()
		if j == nil || j.TurnID == "" || j.Status != "" {
			t.Fatal(j)
		}
		if err := Finish(t.Context(), f.db, j.ID, "waiting_permission", nil); err != nil {
			t.Fatal(err)
		}
		f.expect("task_waiting")
		tx, err := f.db.Begin()
		if err != nil {
			t.Fatal(err)
		}
		if err = AgentState(tx, j.TurnID, state, false); err != nil {
			tx.Rollback()
			t.Fatal(err)
		}
		if err = tx.Commit(); err != nil {
			t.Fatal(err)
		}
		f.count("SELECT count(*) FROM messages WHERE is_starred=1", 0)
		if state == "completed" {
			f.expect("received task_completed")
			f.count("SELECT count(*) FROM messages WHERE is_starred=1", 1)
		} else {
			f.expect("task_failed")
		}
	}
	f.count("SELECT count(*) FROM agent_sessions", 2)
}

func TestManualFilteredViewAndPreview(t *testing.T) {
	f := flows(t)
	f.mail("a1", f.now)
	f.mail("a2", f.now)
	f.mail("a3", f.now)
	f.exec(`UPDATE messages SET folder='archive' WHERE id='a1';UPDATE messages SET subject='内部' WHERE id='a2'`)
	w := Workflow{Event: "manual", View: &search.MailSearchQuery{Folder: "inbox"}, Accounts: []string{"a"}, OncePerMail: true,
		Conditions: []conditions.Condition{{Mode: "OR", Children: []conditions.Condition{{Field: "direct", Value: "true"}, {Field: "vip", Value: "true"}}}},
		Exclude:    []conditions.Condition{{Field: "subject", Value: "内部"}}}
	task := f.save(w)
	result, err := Preview(t.Context(), f.db, w, f.now)
	if err != nil || result.HitCount != 1 || result.Samples[0].ID != "a3" {
		t.Fatal(result, err)
	}
	f.count("SELECT count(*) FROM agent_automation_runs", 0)
	n, err := RunView(t.Context(), f.db, task.ID, 1, search.MailSearchQuery{}, "a2", f.now)
	if err != nil || n != 1 {
		t.Fatal(n, err)
	}
	f.expect("manual")
	if _, err = RunSelection(t.Context(), f.db, task.ID, 1, []string{"a3"}, "", f.now); err == nil {
		t.Fatal("对同一邮件重复执行")
	}
}

func TestMonthlyWorkdayAndScheduleFilters(t *testing.T) {
	f := flows(t)
	f.now = time.Date(2026, 2, 1, 12, 0, 0, 0, time.Local)
	for day, want := range map[int]string{-1: "02-28", -2: "02-27", 31: "03-31"} {
		task := Task{Cadence: "monthly", Workflow: &Workflow{MonthDay: day}, LocalTime: "09:00"}
		got, err := task.next(f.now)
		if err != nil || got.Format("01-02") != want {
			t.Fatal(got, err)
		}
	}
	if got := time.UnixMilli((&Workflow{Workdays: 1}).after(f.now.AddDate(0, 0, 5).UnixMilli())); got.Weekday() != time.Monday {
		t.Fatal(got)
	}
	f.subscribe("threshold")
	f.save(Workflow{Event: "schedule", FilterMail: true, Conditions: []conditions.Condition{{Field: "starred", Value: "true"}}})
	f.save(Workflow{Event: "matched", Conditions: []conditions.Condition{{Field: "age_hours", Operator: "gte", Value: "1"}}})
	f.mail("first", f.now)
	f = f.advance(time.Minute)
	f.expect("")
	f.mail("second", f.now)
	f = f.advance(time.Minute)
	f.expect("threshold")
	f = f.advance(time.Hour)
	f.expect("matched matched")
	f.exec("UPDATE messages SET is_starred=1 WHERE id='second'")
	f = f.advance(24 * time.Hour)
	if _, err := Schedule(t.Context(), f.db, f.now); err != nil {
		t.Fatal(err)
	}
	j := f.claim()
	if j == nil || j.MailID != "second" || len(j.Refs) != 1 {
		t.Fatal(j)
	}
	f.expect("")
}
