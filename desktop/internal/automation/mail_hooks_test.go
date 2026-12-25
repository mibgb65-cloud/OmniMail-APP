package automation

import (
	"omnimail/internal/conditions"
	"testing"
	"time"
)

func TestMailStateTransitions(t *testing.T) {
	f := flows(t)
	f.mail("a1", f.now)
	f.subscribe("read unread star unstar label_add label_remove folder_enter folder_leave archive snooze_due matched downloaded")
	f.exec(`UPDATE messages SET is_starred=1,is_unread=0;
 INSERT INTO message_labels VALUES ('a1','L');
 INSERT INTO attachments(id,message_id,filename,status) VALUES ('file','a1','报价.pdf','pending');
 UPDATE attachments SET status='ready',blob_sha256='x'`)
	f.expect("star matched read label_add downloaded")
	f.exec(`UPDATE messages SET is_starred=1,is_unread=0`)
	f.expect("")
	f.exec(`UPDATE messages SET is_starred=0,is_unread=1,folder='archive';DELETE FROM message_labels`)
	f.expect("unstar unread folder_enter folder_leave archive label_remove")
	f.exec(`UPDATE messages SET folder='snoozed',snooze_until=1;UPDATE messages SET folder='inbox',snooze_until=0,is_starred=1`)
	f.expect("snooze_due star matched")
}

func TestIngestFactsAndDedupe(t *testing.T) {
	f := flows(t)
	f.subscribe("received first_sender first_domain attachment many_files similar_file invite conflict automated bounce")
	f.mail("first", f.now)
	f.exec(`UPDATE messages SET meeting_invite_json='{"method":"REQUEST","conflictStatus":"conflict"}';
 INSERT INTO attachments(id,message_id,filename,ext) VALUES ('1','first','报价.pdf','pdf'),('2','first','合同.doc','doc')`)
	f.ingest("first", "inbox")
	f.ingest("first", "inbox")
	f.expect("received first_sender first_domain attachment many_files invite conflict")
	f = f.advance(time.Second)
	f.mail("second", f.now)
	f.exec(`INSERT INTO attachments(id,message_id,filename,ext) VALUES ('3','second','报价.pdf','pdf');
 UPDATE messages SET raw_headers='Auto-Submitted: auto-replied' WHERE id='second'`)
	f.ingest("second", "inbox")
	f.expect("received attachment similar_file automated")
	f.mail("returned", f.now)
	f.exec(`UPDATE messages SET sender_email='mailer-daemon@vendor.test' WHERE id='returned'`)
	f.ingest("returned", "inbox")
	f.expect("received first_sender bounce automated")
}

func TestHistoryAndWaitingHooks(t *testing.T) {
	f := flows(t)
	f.subscribe("sent replied reply_received await_reply await_me still_unread thread_return contact_return thread_burst repeated_sender participant_added reminder_due")
	f.mail("sent1", f.now)
	f.exec(`UPDATE messages SET folder='sent',sender_email='team@example.test',to_json='[{"email":"peer@vendor.test"}]',in_reply_to='older'`)
	f.ingest("sent1", "sent")
	f.expect("sent replied")
	f = f.advance(time.Minute)
	f.mail("reply", f.now)
	f.exec(`UPDATE messages SET in_reply_to='<sent1>',cc_json='[{"email":"other@vendor.test"}]' WHERE id='reply'`)
	f.ingest("reply", "inbox")
	f.expect("reply_received await_reply/skipped thread_return contact_return participant_added")
	f = f.advance(time.Second)
	f.mail("more", f.now)
	f.ingest("more", "inbox")
	f.expect("thread_burst repeated_sender")
	f.exec(`INSERT INTO answered_messages VALUES('reply'); UPDATE messages SET is_unread=0 WHERE id='reply';
 INSERT INTO reply_reminders(message_id,due_at,days) VALUES('more',?,1)`, f.now.Add(40*time.Second).UnixMilli())
	f = f.advance(time.Minute)
	f.expect("await_me/skipped still_unread/skipped await_me still_unread reminder_due")
	f.advance(time.Hour).expect("")
}

func TestDelayBatchCurrentStateAndCancel(t *testing.T) {
	f := flows(t)
	f.save(Workflow{Event: "received", Batch: 5, Delay: 2, Conditions: []conditions.Condition{{Field: "unread", Value: "true"}}})
	for _, id := range []string{"one", "two", "three"} {
		f.mail(id, f.now)
		f.ingest(id, "inbox")
	}
	f.expect("")
	f.exec(`UPDATE messages SET is_unread=0 WHERE id='one'`)
	f = f.advance(6 * time.Minute)
	f.expect("")
	f = f.advance(time.Minute)
	if j := f.claim(); j == nil || j.Status != "completed" || len(j.Refs) != 2 || j.MailID == "one" {
		t.Fatal(j)
	}
	f.expect("")
	f.mail("four", f.now)
	f.ingest("four", "inbox")
	f.dispatch()
	history, err := History(t.Context(), f.db)
	if err != nil || len(history) != 2 || history[0].Status != "delayed" {
		t.Fatal(history, err)
	}
	if err = CancelPending(t.Context(), f.db, history[0].ID); err != nil {
		t.Fatal(err)
	}
	f.advance(time.Hour).expect("")
}

func TestRuleHitFactsSurviveStatsCleanup(t *testing.T) {
	f := flows(t)
	f.exec(`INSERT INTO inbox_rules(id,name,conditions_json,actions_json,updated_at) VALUES ('r','业务','[]','[]',1)`)
	f.save(Workflow{Event: "rule_hit", Target: "r", Delay: 2, Conditions: []conditions.Condition{{Field: "rule", Value: "r"}}})
	f.mail("one", f.now)
	f.exec(`INSERT INTO rule_hit_logs(rule_id,message_id,hit_at) VALUES ('r','one',1)`)
	f.ingest("one", "inbox")
	f.expect("")
	f.exec("DELETE FROM rule_hit_logs")
	f.advance(2 * time.Minute).expect("rule_hit")
}

func TestArrivalBeforeImmediateManualChanges(t *testing.T) {
	f := flows(t)
	f.exec(`INSERT INTO inbox_rules(id,name,conditions_json,actions_json,updated_at) VALUES ('r','业务','[]','[]',1)`)
	f.save(Workflow{Event: "rule_hit", Target: "r"})
	f.subscribe("read star")
	f.mail("one", f.now)
	f.ingest("one", "inbox")
	f.exec(`UPDATE messages SET is_unread=0,is_starred=1 WHERE id='one';
 INSERT INTO rule_hit_logs(rule_id,message_id,hit_at) VALUES ('r','one',1);
 INSERT INTO automation_events(task_id,event,object_id,value,occurred) SELECT task_id,'rule_hit','one','r',1 FROM automation_specs WHERE event='rule_hit'`)
	f.expect("rule_hit read star")
}
