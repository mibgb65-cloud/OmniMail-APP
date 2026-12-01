package services

import (
	"testing"

	"omnimail/internal/apperr"
	"omnimail/internal/events"
	"omnimail/internal/profilemgr"
)

func TestNotificationMailBoundToActiveProfileAndAccount(t *testing.T) {
	boot := &aiTestBootstrap{state: profilemgr.BootstrapState{DataDir: t.TempDir(), ActiveProfileID: "personal"}}
	mgr := profilemgr.NewManager(boot, nil)
	defer mgr.Close()
	if err := mgr.InitStartup(); err != nil {
		t.Fatal(err)
	}
	sess, err := mgr.ActiveSession()
	if err != nil {
		t.Fatal(err)
	}
	_, err = sess.DB.Exec(`
		INSERT INTO accounts(id,name,short_tag,email,provider,provider_label,auth_mode,imap_host,imap_port,imap_security,smtp_host,smtp_port,smtp_security,created_at)
		VALUES('acc-a','Test','T','test@example.test','imap','IMAP','imap','localhost',143,'none','localhost',25,'none',1);
		INSERT INTO threads(id,account_id,subject,last_msg_at) VALUES('thread-a','acc-a','测试',1);
		INSERT INTO messages(id,account_id,thread_id,folder,subject,sent_at,received_at,is_unread)
		VALUES('msg-a','acc-a','thread-a','archive','测试',1,1,1);`)
	if err != nil {
		t.Fatal(err)
	}
	svc := NewMailService(mgr, nil, nil)
	valid := events.OpenMailIntent{ProfileID: sess.Meta.ID, AccountID: "acc-a", MailID: "msg-a"}
	wrongSpace, wrongAccount := valid, valid
	wrongSpace.ProfileID = "other-space"
	wrongAccount.AccountID = "other-account"
	for _, invalid := range []events.OpenMailIntent{wrongSpace, wrongAccount} {
		if detail, err := svc.GetNotificationMail(invalid); apperr.CodeOf(err) != apperr.CodeNotFound || detail.ID != "" {
			t.Fatal("错误空间或账户不能读到邮件")
		}
		if err := svc.MarkNotificationRead(invalid); apperr.CodeOf(err) != apperr.CodeNotFound {
			t.Fatal("错误空间或账户不能标记邮件")
		}
	}
	detail, err := svc.GetNotificationMail(valid)
	if err != nil || detail.ID != valid.MailID || detail.Folder != "archive" || !detail.Unread {
		t.Fatal("同空间同账号应得到原邮件", err)
	}
	var cleaned string
	AttachToastCleaner(svc, func(account string) { cleaned = account })
	if err := svc.MarkNotificationRead(valid); err != nil {
		t.Fatal(err)
	}
	detail, err = svc.GetNotificationMail(valid)
	if err != nil || detail.Unread || cleaned != valid.AccountID {
		t.Fatal("打开通知后未标已读或未清理通知队列", err)
	}
	pin := "123456"
	if _, err := mgr.UpdateProfile(profilemgr.UpdateProfileRequest{ID: valid.ProfileID, NewPIN: &pin}); err != nil {
		t.Fatal(err)
	}
	if err := mgr.LockProfile(valid.ProfileID); err != nil {
		t.Fatal(err)
	}
	if detail, err := svc.GetNotificationMail(valid); apperr.CodeOf(err) != apperr.CodePinRequired || detail.ID != "" {
		t.Fatal("锁屏不能读到通知邮件", err)
	}
	if err := svc.MarkNotificationRead(valid); apperr.CodeOf(err) != apperr.CodePinRequired {
		t.Fatal("锁屏不能修改通知邮件", err)
	}
	if _, err := mgr.SwitchProfile(valid.ProfileID, pin); err != nil {
		t.Fatal(err)
	}
	if detail, err := svc.GetNotificationMail(valid); err != nil || detail.ID != valid.MailID {
		t.Fatal("PIN 验证后未恢复通知读取", err)
	}
}
