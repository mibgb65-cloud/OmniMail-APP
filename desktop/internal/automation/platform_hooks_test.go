package automation

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"omnimail/internal/contacts"
	"omnimail/internal/storage"
)

func TestCalendarAndTodoEvents(t *testing.T) {
	f := flows(t)
	f.subscribe("meeting_changed meeting_cancelled meeting_before meeting_end rsvp todo_created todo_due todo_overdue todo_completed todo_reopened")
	start := f.now.Add(2 * time.Minute).UnixMilli()
	end := f.now.Add(3 * time.Minute).UnixMilli()
	f.exec(`INSERT INTO calendar_events(uid,account_id,source,method,start_at,end_at) VALUES('meeting','a','ics','REQUEST',?1,?2),('note','a','manual','PUBLISH',?1,?2)`, start, end)
	f.expect("todo_created")
	f.exec(`UPDATE calendar_events SET title='改名',rsvp_status='accepted' WHERE uid='meeting';UPDATE calendar_events SET completed_at=5 WHERE uid='note'`)
	f.expect("meeting_changed rsvp todo_completed")
	f.exec(`UPDATE calendar_events SET completed_at=0 WHERE uid='note'`)
	f.expect("todo_reopened")
	f = f.advance(time.Minute)
	f.expect("meeting_before todo_due todo_due")
	f = f.advance(2 * time.Minute)
	f.expect("meeting_end todo_overdue todo_overdue")
	f.exec(`UPDATE calendar_events SET method='CANCEL' WHERE uid='meeting'`)
	f.expect("meeting_cancelled")
	f.advance(time.Hour).expect("")
}

func TestContactsAndSyncEvents(t *testing.T) {
	f := flows(t)
	f.subscribe("contact_created contact_idle contact_changed group_join group_leave vip sync_error sync_recovered unlocked")
	f.exec(`INSERT INTO contacts(id,email,name,source_account_id,last_contact_at,updated_at) VALUES('c','contact@example.test','联系人','a',?,1);
 UPDATE accounts SET status='error'`, f.now.UnixMilli())
	f.expect("contact_created")
	f.exec(`UPDATE contacts SET groups_json='["客户"]',is_vip=1,company='测试',user_edited=1;
 UPDATE accounts SET status='syncing'; UPDATE accounts SET status='error'; UPDATE accounts SET status='error'`)
	f.expect("group_join vip contact_changed sync_error")
	f.exec(`UPDATE contacts SET groups_json='[]'; UPDATE accounts SET status='connected'; UPDATE accounts SET status='connected'`)
	if err := Unlocked(f.Context(), f.db, f.now); err != nil {
		t.Fatal(err)
	}
	f.expect("group_leave sync_recovered unlocked")
	f = f.advance(time.Minute)
	f.expect("contact_idle")
	f.advance(time.Minute).expect("")
}

func TestLegacyWorkflowTracksNormalizedGroup(t *testing.T) {
	f := flows(t)
	f.exec(`INSERT INTO contacts(id,email,name,source_account_id,updated_at) VALUES('c','contact@example.test','成员','a',1);
 INSERT INTO contact_groups(name) VALUES('Sales'),('SALES');
 DELETE FROM schema_migrations WHERE version=37`)
	f.save(Workflow{Event: "group_join", Target: "SALES", Delay: 1})
	f.save(Workflow{Event: "group_leave", Target: "SALES"})
	if err := storage.RunMigrations(f.db); err != nil {
		t.Fatal(err)
	}
	f.expect("")
	if err := contacts.EditGroup(f.db, "add", "", "Sales", []string{"c"}); err != nil {
		t.Fatal(err)
	}
	f.dispatch()
	if err := contacts.EditGroup(f.db, "rename", "Sales", "sales", nil); err != nil {
		t.Fatal(err)
	}
	f = f.advance(2 * time.Minute)
	f.expect("group_join")
	if err := contacts.EditGroup(f.db, "remove", "sales", "", []string{"c"}); err != nil {
		t.Fatal(err)
	}
	f.expect("group_leave")
}

func TestDraftEditsAndOutboxTransitions(t *testing.T) {
	f := flows(t)
	f.subscribe("draft_created draft_idle scheduled sent replied send_failed")
	f.exec(`INSERT INTO drafts(id,account_id,mode,updated_at) VALUES ('d','a','reply',?)`, f.now.UnixMilli())
	f.expect("draft_created")
	f.exec(`UPDATE drafts SET updated_at=updated_at+50000`)
	f = f.advance(time.Minute)
	f.expect("draft_idle/skipped")
	f = f.advance(time.Minute)
	f.expect("draft_idle")
	f.mail("m", f.now)
	f.exec(`UPDATE messages SET folder='scheduled';
 INSERT INTO outbox_jobs(id,account_id,draft_id,message_id,raw_mime_sha256,state,not_before_at,created_at,updated_at) VALUES ('job','a','d','m','x','scheduled',2,1,1)`)
	f.expect("scheduled")
	f.exec(`UPDATE outbox_jobs SET state='failed'`)
	f.expect("send_failed")
	f.exec(`UPDATE messages SET folder='sent'; UPDATE outbox_jobs SET state='sent'`)
	f.expect("sent replied")
	f.ingest("m", "sent")
	f.expect("")
}

func TestApprovalAndExternalClientEvents(t *testing.T) {
	f := flows(t)
	f.subscribe("approval_approved approval_rejected approval_expired")
	f.exec(`INSERT INTO mcp_clients(id,name,token_prefix,token_hash,scopes_json,allowed_account_ids_json,created_at,updated_at,transport) VALUES('c','工作流','x','x','["run_automation"]','["a"]',1,1,'mcp')`)
	for _, state := range []string{"approved", "rejected", "expired"} {
		f.exec(`INSERT INTO mcp_send_approvals(id,client_id,client_name,draft_id,account_id,from_email,to_json,subject,body_preview,state,created_at,expires_at) VALUES (?,'c','工作流','d','a','','[]','','','pending',1,2)`, state)
		f.exec(`UPDATE mcp_send_approvals SET state=?1 WHERE id=?1`, state)
		f.expect("approval_" + state)
	}
	f.mail("one", f.now)
	task := f.save(Workflow{Event: "external", Target: "c"})
	run := func() error {
		_, err := RunSelection(f.Context(), f.db, task.ID, 1, []string{"one"}, "c", f.now)
		return err
	}
	if err := run(); err != nil {
		t.Fatal(err)
	}
	f.expect("external")
	if err := run(); err != nil {
		t.Fatal(err)
	}
	f.exec("UPDATE mcp_clients SET revoked_at=1")
	f.expect("external/skipped")
	if run() == nil {
		t.Fatal("撤销后仍可触发")
	}
}

func TestLibraryOnlyChangesAfterBaseline(t *testing.T) {
	f := flows(t)
	f.subscribe("library_changed")
	root := t.TempDir()
	path := filepath.Join(root, "文档.txt")
	scan := func() {
		f.now = f.now.Add(time.Minute)
		if err := ScanLibrary(f.Context(), f.db, root, f.now); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(path, []byte("test"), 0600); err != nil {
		t.Fatal(err)
	}
	scan()
	f.expect("")
	if err := os.WriteFile(path, []byte("updated"), 0600); err != nil {
		t.Fatal(err)
	}
	scan()
	j, err := claimAt(f.Context(), f.db, root, f.now)
	if err != nil || j == nil || j.Status != "completed" || len(j.Refs) != 1 || j.Refs[0].ID != "文档.txt" {
		t.Fatal(j, err)
	}
	if err = os.Remove(path); err != nil {
		t.Fatal(err)
	}
	scan()
	j, err = claimAt(f.Context(), f.db, root, f.now)
	if err != nil || j == nil || j.Status != "completed" || len(j.Refs) != 0 {
		t.Fatal(j, err)
	}
	root = t.TempDir()
	scan()
	f.expect("")
}
