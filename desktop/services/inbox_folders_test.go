package services

import (
	"testing"
	"time"

	"omnimail/internal/mailfolders"
	"omnimail/internal/mailproto"
	"omnimail/internal/outbox"
	"omnimail/internal/profilemgr"
	"omnimail/internal/rules"
	"omnimail/internal/search"
	"omnimail/internal/syncer"
)

func TestIncomingFilingAndExplicitExistingMail(t *testing.T) {
	mgr := profilemgr.NewManager(&aiTestBootstrap{state: profilemgr.BootstrapState{DataDir: t.TempDir(), ActiveProfileID: "personal"}}, nil)
	defer mgr.Close()
	if err := mgr.InitStartup(); err != nil {
		t.Fatal(err)
	}
	sess, err := mgr.ActiveSession()
	if err != nil {
		t.Fatal(err)
	}
	db := sess.DB
	if _, err = db.Exec(`INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at)
 VALUES('a','Test','T','me@example.test','imap','IMAP','imap','localhost',143,'none','localhost',25,'none',1)`); err != nil {
		t.Fatal(err)
	}
	boxes := []mailproto.DiscoveredMailbox{{RemoteName: "商业/报价", LocalFolder: "custom", Delimiter: "/"}}
	if err = mailfolders.Reconcile(t.Context(), db, "a", boxes, time.Now()); err != nil {
		t.Fatal(err)
	}
	folder := boxes[0].LocalFolder
	svc := NewRuleService(mgr, nil, &mockSyncDriver{})
	rule := rules.InboxRuleDTO{Name: "报价", Enabled: true, ConditionField: "sender_email", ConditionValue: "buyer@example.test", ActionType: "move", ActionTarget: folder, StopMatching: true}
	if _, err = svc.SaveRule(rule); err == nil {
		t.Fatal("跨账户规则未拒绝")
	}
	rule.AccountScope = "a"
	saved, err := svc.SaveRule(rule)
	if err != nil {
		t.Fatal(err)
	}
	pipeline := NewMailPipelineCoordinator(mgr, outbox.NewScheduler(nil, nil))
	for i, src := range []syncer.IngestSource{syncer.IngestSourceInitial, syncer.IngestSourceBackfill, syncer.IngestSourceIncremental, syncer.IngestSourceIncremental} {
		email := "Buyer@EXAMPLE.test"
		if i == 3 {
			email = "other@example.test"
		}
		_, created, err := syncer.IngestMessage(db, sess.Blobs, pipeline, syncer.IngestInput{Source: src, AccountID: "a", AccountEmail: "me@example.test", RemoteMailboxID: "a:INBOX", RemoteUID: uint32(i + 1), Folder: "inbox", IsUnread: true, Parsed: &mailproto.ParsedEmail{Sender: mailproto.EmailAddress{Email: email, Name: "buyer@example.test"}, Subject: "sample"}})
		if err != nil || !created {
			t.Fatal(i, created, err)
		}
	}
	assertCount := func(want int) {
		t.Helper()
		counts, err := search.GetFolderCounts(db, "a")
		if err != nil || counts.Counts[folder] != want || counts.Counts["inbox"] != 4-want {
			t.Fatal(counts, err)
		}
		var n int
		if err = db.QueryRow(`SELECT COUNT(*) FROM imap_op_queue WHERE remote_mailbox='INBOX' AND op_type='move' AND target_folder=?`, folder).Scan(&n); err != nil || n != want {
			t.Fatal("待同步", n, err)
		}
		if err = db.QueryRow(`SELECT COUNT(*) FROM rule_hit_logs WHERE rule_id=?`, saved.ID).Scan(&n); err != nil || n != want {
			t.Fatal("命中", n, err)
		}
	}
	assertCount(1)
	preview, err := svc.PreviewRule(saved)
	if err != nil || preview.HitCount != 2 {
		t.Fatal(preview, err)
	}
	assertCount(1)
	n, err := svc.RunRuleNow(saved.ID)
	if err != nil || n != 2 {
		t.Fatal(n, err)
	}
	assertCount(3)
	if n, err = svc.RunRuleNow(saved.ID); err != nil || n != 0 {
		t.Fatal(n, err)
	}
	if err = mailfolders.Reconcile(t.Context(), db, "a", nil, time.Now()); err != nil {
		t.Fatal(err)
	}
	if _, err = svc.RunRuleNow(saved.ID); err == nil {
		t.Fatal("目标消失后应提示重选")
	}
	list, err := mailfolders.List(db)
	if err != nil || len(list) != 1 || list[0].Present || list[0].Selectable {
		t.Fatal(list, err)
	}
}
