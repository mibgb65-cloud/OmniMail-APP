package services

import (
	"fmt"
	"testing"
	"time"

	"omnimail/internal/automation"
	"omnimail/internal/conditions"
	"omnimail/internal/config"
	"omnimail/internal/mailfolders"
	"omnimail/internal/mailproto"
	"omnimail/internal/rules"
	"omnimail/internal/syncer"
)

func TestIncomingFilingNotifications(t *testing.T) {
	svc, sess, _ := testAutomations(t)
	pipeline := NewMailPipelineCoordinator(svc.mgr, nil)
	AttachAutomationRuntime(pipeline, svc)
	notices := make(chan NotifyMailEvent, 16)
	pipeline.SetNotifier(func(ev NotifyMailEvent) { notices <- ev })
	_, err := sess.DB.Exec(`INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at)
 VALUES ('a','Test','工作','team@example.test','imap','IMAP','imap','localhost',143,'none','localhost',25,'none',1);
 INSERT INTO remote_mailboxes(id,account_id,remote_name,local_folder,updated_at) VALUES ('mb','a','INBOX','inbox',1)`)
	if err != nil {
		t.Fatal(err)
	}
	const path = "客户/Europe"
	boxes := []mailproto.DiscoveredMailbox{{RemoteName: path, LocalFolder: "custom", Delimiter: "/"}}
	if err = mailfolders.Reconcile(t.Context(), sess.DB, "a", boxes, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err = mailfolders.Configure(t.Context(), sess.DB, "a", true, false); err != nil {
		t.Fatal(err)
	}
	folder := boxes[0].LocalFolder
	move := rules.RuleAction{Type: "move", Target: folder}
	for subject, actions := range map[string][]rules.RuleAction{
		"rule": {move}, "archive": {{Type: "archive"}}, "junk": {{Type: "spam"}},
		"silent": {move, {Type: "read"}}, "deleted": {{Type: "trash"}},
	} {
		_, err = rules.SaveRule(sess.DB, rules.InboxRuleDTO{Name: subject, Enabled: true, AccountScope: "a",
			Conditions: []conditions.Condition{{Field: "subject", Value: subject}}, Actions: actions})
		if err != nil {
			t.Fatal(err)
		}
	}
	const fresh = syncer.IngestSourceIncremental
	var uid uint32
	ingest := func(subject, sourceFolder string, source syncer.IngestSource, unread bool) string {
		t.Helper()
		uid++
		in := syncer.IngestInput{Source: source, Folder: sourceFolder, AccountID: "a", AccountEmail: "team@example.test",
			RemoteMailboxID: "mb", RemoteUID: uid, IsUnread: unread, ReceivedAt: time.Now(),
			Parsed: &mailproto.ParsedEmail{Subject: subject, RFCMessageID: fmt.Sprintf("msg-%d@test", uid),
				Sender: mailproto.EmailAddress{Email: "sender@example.test"}}}
		id, created, err := syncer.IngestMessage(sess.DB, sess.Blobs, pipeline, in)
		if err != nil || !created {
			t.Fatal(created, err)
		}
		if _, again, err := syncer.IngestMessage(sess.DB, sess.Blobs, pipeline, in); err != nil || again {
			t.Fatal("重复入库", err)
		}
		return id
	}
	expect := func(id, destination string, uiOnly bool) {
		t.Helper()
		select {
		case ev := <-notices:
			if ev.MailID != id || ev.ProfileID != sess.Meta.ID || ev.AccountTag != "工作" || ev.FiledTo != destination || ev.InAppOnly != uiOnly || ev.Subject != "" || ev.Sender != "" {
				t.Fatalf("归类提示不匹配 %+v", ev)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("未收到归类提醒")
		}
	}
	ingest("archive", "inbox", syncer.IngestSourceInitial, true)
	ingest("rule", "inbox", syncer.IngestSourceBackfill, true)
	ingest("Europe", "sent", fresh, true)
	ingest("direct", folder, fresh, true)
	ingest("rule", "inbox", fresh, false)
	for _, subject := range []string{"silent", "junk", "deleted"} {
		ingest(subject, "inbox", fresh, true)
	}
	expect(ingest("rule", "inbox", fresh, true), path, false)
	expect(ingest("Europe", "inbox", fresh, true), path, false)
	expect(ingest("archive", "inbox", fresh, true), "归档", false)
	settings := config.DefaultAppSettings()
	settings.ShowDesktopNotifications = false
	if err = config.SaveProfileSettings(sess.ProfileDir, settings); err != nil {
		t.Fatal(err)
	}
	expect(ingest("rule", "inbox", fresh, true), path, true)
	settings.ShowDesktopNotifications, settings.NotificationPermission = true, "denied"
	if err = config.SaveProfileSettings(sess.ProfileDir, settings); err != nil {
		t.Fatal(err)
	}
	expect(ingest("rule", "inbox", fresh, true), path, true)
	settings.ShowDesktopNotifications = false
	if err = config.SaveProfileSettings(sess.ProfileDir, settings); err != nil {
		t.Fatal(err)
	}
	_, err = svc.SaveAutomation(sess.Meta.ID, automation.Task{Name: "整理", Enabled: true, Workflow: &automation.Workflow{
		Event: "received", Accounts: []string{"a"}, Actions: []automation.Action{{Type: "move", Target: folder}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	expect(ingest("workflow", "inbox", fresh, true), path, true)
	if len(notices) != 0 {
		t.Fatal("重复提醒")
	}
}
