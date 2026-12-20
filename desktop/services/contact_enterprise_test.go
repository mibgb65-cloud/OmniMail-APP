package services

import (
	"errors"
	"testing"

	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/contacts/enterprise"
	"omnimail/internal/outbox"
	"omnimail/internal/profilemgr"
)

func TestEnterpriseCachedDirectoryAndDraft(t *testing.T) {
	svc, sess := directoryFixture(t)
	mgr := svc.mgr
	profile := sess.Meta.ID
	seedDirectory(t, sess, "business")
	if _, err := svc.SyncEnterpriseDirectory("stale", "business", true); !errors.Is(err, enterprise.ErrChanged) {
		t.Fatalf("允许向其他空间写入：%v", err)
	}
	if _, err := svc.SyncEnterpriseDirectory(profile, "business", false); !errors.Is(err, enterprise.ErrDirectoryDisabled) {
		t.Fatalf("联网同步未封停：%v", err)
	}
	hits, err := svc.SuggestEnterpriseRecipients(profile, "business", "wm")
	if err != nil || len(hits) != 1 {
		t.Fatal("写信联想", err)
	}
	other, err := svc.SuggestEnterpriseRecipients(profile, "first", "wm")
	if err != nil || len(other) != 0 {
		t.Fatal("目录未按邮箱隔离", err)
	}
	draft, err := outbox.CreateDraft(sess.DB, config.AppSettings{DefaultSendAccountID: "first"}, outbox.CreateDraftRequest{Mode: "new", AccountID: "business", PrefillBcc: []string{hits[0].Email}})
	if err != nil || draft.AccountID != "business" || len(draft.To) != 0 || len(draft.Cc) != 0 || len(draft.Bcc) != 1 || !draft.ShowCcBcc {
		t.Fatal("密送预填或身份错误", err)
	}
	otherProfile, err := mgr.CreateProfile(profilemgr.CreateProfileRequest{Name: "隔离测试", PIN: "135791"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := mgr.SwitchProfile(otherProfile.ID, "135791"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.GetEnterpriseDirectory(profile, "business"); err == nil {
		t.Fatal("切换后仍可读取旧空间")
	}
	if err := mgr.LockProfile(otherProfile.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.GetEnterpriseDirectory(otherProfile.ID, "business"); apperr.CodeOf(err) != apperr.CodePinRequired {
		t.Fatal("锁定守卫失效", err)
	}
	if _, err := mgr.SwitchProfile(profile, ""); err != nil {
		t.Fatal(err)
	}
	if d, err := svc.GetEnterpriseDirectory(profile, "business"); err != nil || len(d.Members) != 1 {
		t.Fatal("切回空间后目录恢复失败", err)
	}
	mgr.Close()
	if _, err := svc.GetEnterpriseDirectory(profile, "business"); err == nil {
		t.Fatal("已关闭空间仍可访问")
	}
}
