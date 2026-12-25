package automation

import (
	"testing"
	"time"

	"omnimail/internal/conditions"
)

func TestSelectionReservesOnlyWhilePending(t *testing.T) {
	f := flows(t)
	task := f.save(Workflow{Event: "manual", Delay: 1, OncePerMail: true, Conditions: []conditions.Condition{{Field: "unread", Value: "true"}}})
	f.mail("one", f.now)
	f.mail("two", f.now)
	f.mail("copy", f.now)
	f.exec(`UPDATE messages SET rfc_message_id='<one>' WHERE id='copy'`)
	run := func(want int) {
		t.Helper()
		n, err := RunSelection(t.Context(), f.db, task.ID, task.Revision, []string{"one", "copy", "two"}, "", f.now)
		if n != want || (err != nil) != (want == 0) {
			t.Fatal(n, err)
		}
	}
	run(2)
	run(0)
	history, err := History(t.Context(), f.db)
	if err != nil || len(history) != 1 {
		t.Fatal(history, err)
	}
	if err = CancelPending(t.Context(), f.db, history[0].ID); err != nil {
		t.Fatal(err)
	}
	run(2)
	f.exec(`UPDATE messages SET is_unread=0 WHERE id='two'`)
	f = f.advance(time.Minute)
	f.expect("manual")
	f.exec(`UPDATE messages SET is_unread=1 WHERE id='two'`)
	run(1)
	f = f.advance(time.Minute)
	f.expect("manual")
	run(0)
}

func TestDelayedThresholdRechecksAndRearms(t *testing.T) {
	f := flows(t)
	f.save(Workflow{Event: "threshold", Count: 2, Delay: 2, Conditions: []conditions.Condition{{Field: "unread", Value: "true"}}})
	f.mail("id", f.now)
	f.mail("other", f.now)
	f = f.advance(time.Minute)
	f.expect("")
	f.exec(`UPDATE messages SET is_unread=0 WHERE id='id'`)
	f = f.advance(2 * time.Minute)
	f.expect("threshold/skipped")
	f.exec(`UPDATE messages SET is_unread=1 WHERE id='id'`)
	f = f.advance(time.Minute)
	f = f.advance(2 * time.Minute)
	f.expect("threshold")
	f.mail("third", f.now)
	f = f.advance(time.Minute)
	f.advance(2 * time.Minute).expect("")
}

func TestThresholdAcrossMailboxesUsesSeparateBatches(t *testing.T) {
	f := flows(t)
	f.exec(`INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at)
 VALUES('b','Another','B','another@example.test','imap','IMAP','imap','localhost',143,'none','localhost',25,'none',1);
 INSERT INTO threads(id,account_id,subject,last_msg_at) VALUES('other','b','测试',1)`)
	f.save(Workflow{Event: "threshold", Count: 2, OncePerMail: true, Conditions: []conditions.Condition{{Field: "unread", Value: "true"}}, Actions: []Action{{Type: "read"}}})
	for _, id := range []string{"id", "again"} {
		f.mail(id, f.now)
		f.exec(`INSERT INTO messages(id,account_id,thread_id,folder,sender_email,subject,sent_at,received_at,rfc_message_id)
 VALUES(?1,'b','other','inbox','peer@vendor.test','确认',?2,?2,?3)`, id+"b", f.now.UnixMilli(), id)
		f = f.advance(time.Minute)
		f.expect("threshold threshold")
		f.count("SELECT count(*) FROM messages WHERE is_unread=1", 0)
		f.exec(`UPDATE messages SET is_unread=1`)
		f = f.advance(time.Minute)
		f.expect("")
		f.exec(`UPDATE messages SET is_unread=0`)
	}
	f.count("SELECT count(*) FROM automation_context WHERE json_array_length(refs)=1", 4)
}

func TestRepeatedSenderHonorsAnswerBoundary(t *testing.T) {
	f := flows(t)
	f.save(Workflow{Event: "repeated_sender", Minutes: 60, Count: 2, OncePerMail: true})
	f.mail("before", f.now.Add(-2*time.Minute))
	f.mail("answered", f.now.Add(-time.Minute))
	f.exec(`INSERT INTO answered_messages VALUES('answered')`)
	f.mail("first", f.now)
	f.ingest("first", "inbox")
	f.expect("")
	f = f.advance(time.Minute)
	f.mail("next", f.now)
	f.ingest("next", "inbox")
	f.expect("repeated_sender")
	f.count("SELECT count(*) FROM automation_once", 2)
}

func TestFirstSenderAtSameTimestamp(t *testing.T) {
	f := flows(t)
	f.subscribe("first_sender first_domain")
	for _, id := range []string{"a1", "a2"} {
		f.mail(id, f.now)
		f.ingest(id, "inbox")
	}
	f.expect("first_sender first_domain")
}
