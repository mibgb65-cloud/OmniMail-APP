package services

import (
	"context"
	"database/sql"
	"fmt"
	"omnimail/internal/config"
	"omnimail/internal/mailproto"
	"omnimail/internal/outbox"
	"omnimail/internal/profilemgr"
	"omnimail/internal/search"
	"omnimail/internal/syncer"
	"testing"
)

type ruleReadHook struct {
	*MailPipelineCoordinator
	read bool
}

func (h ruleReadHook) BeforeMessageInsert(_ *sql.Tx, _, _ string, _ *mailproto.ParsedEmail, _ string, _ syncer.IngestSource) syncer.PreIngestDecision {
	return syncer.PreIngestDecision{MarkRead: h.read}
}

type mockSyncDriver struct {
	refreshes int
	synced    []string
}

func (d *mockSyncDriver) RefreshUnreadCount()         { d.refreshes++ }
func (d *mockSyncDriver) StartAccount(string)         {}
func (d *mockSyncDriver) StopAccount(string)          {}
func (d *mockSyncDriver) TriggerSync(id string) error { d.synced = append(d.synced, id); return nil }
func (d *mockSyncDriver) ReconnectSync(string) error  { return nil }
func (d *mockSyncDriver) LoadOlderMessages(context.Context, string, string, int) (syncer.LoadOlderResult, error) {
	return syncer.LoadOlderResult{}, nil
}
func (d *mockSyncDriver) GetFullSyncStates() ([]syncer.FullSyncStateDTO, error) { return nil, nil }
func (d *mockSyncDriver) StartFullHistorySync(string, bool) ([]syncer.FullSyncStateDTO, error) {
	return nil, nil
}
func (d *mockSyncDriver) PauseFullHistorySync(string) ([]syncer.FullSyncStateDTO, error) {
	return nil, nil
}
func (d *mockSyncDriver) CancelFullHistorySync(string) ([]syncer.FullSyncStateDTO, error) {
	return nil, nil
}
func (d *mockSyncDriver) BackfillContactHistory(context.Context, []string, []string) (syncer.ContactBackfillResult, error) {
	return syncer.ContactBackfillResult{}, nil
}

func TestPipelineSourceAndFinalUnread(t *testing.T) {
	m := profilemgr.NewManager(&aiTestBootstrap{state: profilemgr.BootstrapState{DataDir: t.TempDir(), ActiveProfileID: "personal"}}, nil)
	defer m.Close()
	if err := m.InitStartup(); err != nil {
		t.Fatal(err)
	}
	s, err := m.ActiveSession()
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.DefaultAppSettings()
	cfg.ShowDesktopNotifications = true
	cfg.AutoReply = config.AutoReplyConfig{Enabled: true, Body: "测试回复"}
	if err = config.SaveProfileSettings(s.ProfileDir, cfg); err != nil {
		t.Fatal(err)
	}
	_, err = s.DB.Exec(`INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at)
	VALUES('a','Test','T','me@example.test','imap','IMAP','imap','localhost',143,'none','localhost',25,'none',1)`)
	if err != nil {
		t.Fatal(err)
	}
	sched := outbox.NewScheduler(nil, nil)
	sched.SetTransportOverride(func(_ context.Context, _ mailproto.EndpointConfig, _ string, _ []string, _ []byte) error {
		return nil
	})
	p := NewMailPipelineCoordinator(m, sched)
	notifications := 0
	p.SetNotifier(func(ev NotifyMailEvent) {
		notifications++
		if ev.ProfileID != s.Meta.ID || ev.AccountTag != "T" || ev.AccountID != "a" || ev.MailID == "" {
			t.Error("通知元数据丢失")
		}
	})
	for i, tc := range []struct {
		src             syncer.IngestSource
		unread, rule    bool
		notify, replies int
	}{
		{syncer.IngestSourceInitial, true, false, 0, 0}, {syncer.IngestSourceBackfill, true, false, 0, 0},
		{syncer.IngestSourceIncremental, false, false, 0, 1}, {syncer.IngestSourceIncremental, true, true, 0, 2}, {"", true, false, 1, 3},
	} {
		_, _, err := syncer.IngestMessage(s.DB, s.Blobs, ruleReadHook{p, tc.rule}, syncer.IngestInput{Source: tc.src, AccountID: "a", AccountEmail: "me@example.test", RemoteMailboxID: "a:INBOX", RemoteUID: uint32(i + 1), Folder: "inbox", IsUnread: tc.unread, Parsed: &mailproto.ParsedEmail{RFCMessageID: fmt.Sprintf("m%d@test", i), Subject: "Test", Sender: mailproto.EmailAddress{Email: fmt.Sprintf("person%d@example.test", i)}}})
		if err != nil {
			t.Fatal(err)
		}
		var sent int
		if err = s.DB.QueryRow("SELECT count(*) FROM auto_reply_sent_log").Scan(&sent); err != nil || sent != tc.replies || notifications != tc.notify {
			t.Fatalf("场景 %d：通知=%d 回复=%d err=%v", i, notifications, sent, err)
		}
	}

	// 验证 MailService.MarkAllRead 即时联动 toastCleaner 与托盘未读数刷新
	svc := NewMailService(m, nil, nil)
	driver := &mockSyncDriver{}
	AttachMailRuntime(svc, nil, nil, driver, nil)
	var cleaned []string
	AttachToastCleaner(svc, func(accID string) { cleaned = append(cleaned, accID) })

	res, err := svc.MarkAllRead(search.MarkAllReadScope{AccountID: "a", Folder: "inbox"})
	if err != nil || res.UpdatedCount != 3 {
		t.Fatalf("MarkAllRead 失败: res=%+v err=%v", res, err)
	}
	if len(cleaned) != 1 || cleaned[0] != "a" || driver.refreshes != 1 {
		t.Fatalf("托盘或通知清理联动异常: cleaned=%v refreshes=%d", cleaned, driver.refreshes)
	}
	if err := svc.MarkRead(res.MailIDs, false); err != nil || driver.refreshes != 2 {
		t.Fatalf("撤销未读刷新托盘异常: err=%v refreshes=%d", err, driver.refreshes)
	}
}
