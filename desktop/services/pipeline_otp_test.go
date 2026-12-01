package services

import (
	"database/sql"
	"testing"
	"time"

	"omnimail/internal/config"
	"omnimail/internal/events"
	"omnimail/internal/mailproto"
	"omnimail/internal/outbox"
	"omnimail/internal/profilemgr"
	"omnimail/internal/syncer"
)

func TestOtpPipelineOneNotificationAndCopy(t *testing.T) {
	manager := profilemgr.NewManager(&aiTestBootstrap{state: profilemgr.BootstrapState{DataDir: t.TempDir(), ActiveProfileID: "personal"}}, nil)
	defer manager.Close()
	if err := manager.InitStartup(); err != nil {
		t.Fatal(err)
	}
	sess, err := manager.ActiveSession()
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.DefaultAppSettings()
	cfg.OtpExtractEnabled, cfg.OtpShowCodeInSystemToast = true, false
	cfg.OtpEngine = config.OtpEngineLocal
	if err := config.SaveProfileSettings(sess.ProfileDir, cfg); err != nil {
		t.Fatal(err)
	}
	_, err = sess.DB.Exec(`INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at)
		VALUES('a','Test','T','me@example.test','imap','IMAP','imap','localhost',143,'none','localhost',25,'none',1)`)
	if err != nil {
		t.Fatal(err)
	}
	bus := events.NewBus()
	p := NewMailPipelineCoordinator(manager, outbox.NewScheduler(nil, bus))
	received := make(chan events.MailOtpDetectedPayload, 2)
	bus.Subscribe(func(name string, payload any) {
		if name == events.MailOtpDetected {
			received <- payload.(events.MailOtpDetectedPayload)
		}
	})
	AttachOtpRuntime(p, bus, func(string) bool { t.Error("关闭时不得自动复制"); return false })
	notified := make(chan NotifyMailEvent, 2)
	p.SetNotifier(func(ev NotifyMailEvent) { notified <- ev })
	input := syncer.IngestInput{
		Source: syncer.IngestSourceIncremental, AccountID: "a", AccountEmail: "me@example.test",
		RemoteMailboxID: "a:INBOX", RemoteUID: 52, Folder: "inbox", IsUnread: true, ReceivedAt: time.Now(),
		Parsed: &mailproto.ParsedEmail{
			RFCMessageID: "otp@example.test", Subject: "验证码：482 910",
			Sender:   mailproto.EmailAddress{Name: "示例", Email: "noreply@example.test"},
			BodyText: "您的验证码：482 910，有效期 5 分钟。",
		},
	}
	for range 2 {
		if _, _, err := syncer.IngestMessage(sess.DB, sess.Blobs, p, input); err != nil {
			t.Fatal(err)
		}
	}
	var target events.OpenMailIntent
	select {
	case ev := <-received:
		if ev.ShowInToast || ev.AutoCopied || ev.Otp.Source != "local" {
			t.Fatal("事件未尊重隐私设置或来源不正确")
		}
		target = ev.OpenMailIntent
	case <-time.After(3 * time.Second):
		t.Fatal("未收到验证码事件")
	}
	select {
	case ev := <-notified:
		if ev.MailID != target.MailID || ev.Otp == nil || ev.ShowOtpCode {
			t.Fatal("应分流为一条隐藏明文的验证码通知")
		}
	case <-time.After(time.Second):
		t.Fatal("未收到验证码通知")
	}
	select {
	case <-notified:
		t.Fatal("同一封邮件重复通知")
	case <-time.After(40 * time.Millisecond):
	}
	copyCalls := 0
	service := NewOtpService(NewMailService(manager, bus, nil), func(value string) bool {
		copyCalls++
		return value == "482910"
	})
	if result, err := service.CopyOtpCode(target); err != nil || !result.MarkedRead || copyCalls != 1 {
		t.Fatal("复制未清除显示分组空格或未标为已读", err)
	}
	var unread bool
	err = sess.DB.QueryRow(`SELECT is_unread FROM messages WHERE id=?`, target.MailID).Scan(&unread)
	if err != nil || unread {
		t.Fatal("已读状态未落库", err)
	}
	expireOTP(t, sess.DB, target.MailID)
	if _, err := service.CopyOtpCode(target); err == nil || copyCalls != 1 {
		t.Fatal("过期验证码不应写入剪贴板")
	}
}

func expireOTP(t *testing.T, db *sql.DB, mailID string) {
	t.Helper()
	if _, err := db.Exec(`UPDATE messages SET otp_json=json_set(otp_json,'$.expiresAtUnixMs',1) WHERE id=?`, mailID); err != nil {
		t.Fatal(err)
	}
}
