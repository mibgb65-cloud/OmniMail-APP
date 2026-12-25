package automation

import (
	"database/sql"
	"slices"
	"strings"
	"testing"
	"time"

	"omnimail/internal/conditions"
)

type flowTest struct {
	*testing.T
	db  *sql.DB
	now time.Time
}

func flows(t *testing.T) flowTest {
	f := flowTest{t, automationDB(t), time.Now().Truncate(time.Millisecond)}
	f.exec(`INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at)
 VALUES('a','Test','T','team@example.test','imap','IMAP','imap','localhost',143,'none','localhost',25,'none',1);
 INSERT INTO threads(id,account_id,subject,last_msg_at) VALUES('thread','a','测试',1);
 INSERT INTO remote_mailboxes(id,account_id,remote_name,local_folder,updated_at) VALUES ('mb','a','INBOX','inbox',1);
 INSERT INTO labels(id,name,color) VALUES ('L','业务','#123456')`)
	return f
}

func (f flowTest) exec(query string, args ...any) {
	f.Helper()
	if _, err := f.db.Exec(query, args...); err != nil {
		f.Fatal(err)
	}
}
func (f flowTest) count(query string, want int) {
	f.Helper()
	var got int
	if err := f.db.QueryRow(query).Scan(&got); err != nil || got != want {
		f.Fatalf("%s: got %d want %d, %v", query, got, want, err)
	}
}
func (f flowTest) mail(id string, at time.Time) {
	f.Helper()
	f.exec(`INSERT INTO messages(id,account_id,thread_id,folder,sender_email,subject,sent_at,received_at,remote_mailbox_id,remote_uid,rfc_message_id,to_json)
 VALUES (?1,'a','thread','inbox','peer@vendor.test','报价',?2,?2,'mb',(SELECT count(*)+1 FROM messages),?1,'[{"email":"team@example.test"}]')`, id, at.UnixMilli())
}
func (f flowTest) ingest(id, folder string) {
	f.Helper()
	tx, err := f.db.Begin()
	if err != nil {
		f.Fatal(err)
	}
	defer tx.Rollback()
	if _, err = Ingest(tx, "a", id, id, "peer@vendor.test", "报价", folder, folder, f.now.UnixMilli()); err != nil {
		f.Fatal(err)
	}
	if err = tx.Commit(); err != nil {
		f.Fatal(err)
	}
}
func (f flowTest) save(w Workflow) Task {
	f.Helper()
	if w.Actions == nil {
		w.Actions = []Action{{Type: "notify"}}
	}
	task, err := Save(f.Context(), f.db, Task{Name: w.Event, Enabled: true, Workflow: &w, Prompt: "汇总", Cadence: "daily", LocalTime: "10:00"}, f.now)
	if err != nil {
		f.Fatal(w.Event, err)
	}
	return task
}
func (f flowTest) subscribe(names string) {
	f.Helper()
	for _, name := range strings.Fields(names) {
		w := Workflow{Event: name}
		if w.timed() {
			w.Minutes = 1
		}
		switch name {
		case "label_add", "label_remove":
			w.Target = "L"
		case "folder_enter":
			w.Target = "archive"
		case "folder_leave":
			w.Target = "inbox"
		case "group_join", "group_leave":
			w.Target = "客户"
		case "thread_burst", "repeated_sender", "threshold", "sync_error":
			w.Count = 2
		case "matched":
			w.Conditions = []conditions.Condition{{Field: "starred", Operator: "equals", Value: "true"}}
		}
		f.save(w)
	}
}
func (f flowTest) dispatch() {
	f.Helper()
	for range 20 {
		more, err := Dispatch(f.Context(), f.db, f.now)
		if err != nil {
			f.Fatal(err)
		}
		if !more {
			return
		}
	}
	f.Fatal("事件队列未清空")
}
func (f flowTest) claim() *Job {
	f.Helper()
	f.dispatch()
	job, err := claimAt(f.Context(), f.db, "", f.now)
	if err != nil {
		f.Fatal(err)
	}
	return job
}
func (f flowTest) expect(expected string) {
	f.Helper()
	var got []string
	for j := f.claim(); j != nil; j = f.claim() {
		name := j.Name
		if j.Status != "completed" {
			name += "/" + j.Status
		}
		got = append(got, name)
		if len(got) > 100 {
			f.Fatal("任务重复触发", got)
		}
	}
	want := strings.Fields(expected)
	slices.Sort(want)
	slices.Sort(got)
	if !slices.Equal(got, want) {
		f.Fatalf("got %v, want %v", got, want)
	}
	f.count("SELECT count(*) FROM agent_automation_runs WHERE reason='event'", 0)
}
func (f flowTest) advance(d time.Duration) flowTest {
	f.Helper()
	f.now = f.now.Add(d)
	if err := ScanDue(f.Context(), f.db, f.now); err != nil {
		f.Fatal(err)
	}
	return f
}
