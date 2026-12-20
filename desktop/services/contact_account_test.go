package services

import (
	"errors"
	"testing"

	"omnimail/internal/accounts"
	"omnimail/internal/config"
	"omnimail/internal/contacts/enterprise"
	"omnimail/internal/events"
	"omnimail/internal/profilemgr"
)

func directoryFixture(t *testing.T) (*ContactService, *profilemgr.Session) {
	t.Helper()
	boot := &aiTestBootstrap{state: profilemgr.BootstrapState{DataDir: t.TempDir(), ActiveProfileID: "personal"}}
	mgr := profilemgr.NewManager(boot, events.NewBus())
	t.Cleanup(mgr.Close)
	if err := mgr.InitStartup(); err != nil {
		t.Fatal(err)
	}
	sess, err := mgr.ActiveSession()
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"first", "business"} {
		_, err = accounts.Create(sess.DB, sess.Vault, accounts.ConnectRequest{ID: id, Email: id + "@example.test", Provider: "mail263", Secret: "fixture-" + id})
		if err != nil {
			t.Fatal(err)
		}
	}
	return NewContactService(mgr), sess
}

func directorySample() enterprise.Snapshot {
	return enterprise.Snapshot{Members: []enterprise.Member{{Name: "王明", Email: "designer@example.test", Department: "公司 / 设计部"}}}
}

func seedDirectory(t *testing.T, sess *profilemgr.Session, id string) {
	t.Helper()
	mailbox, err := enterprise.LookupMailbox(sess.Ctx, sess.DB, id)
	if err != nil {
		t.Fatal(err)
	}
	if err := enterprise.Replace(sess.Ctx, sess.DB, mailbox, directorySample()); err != nil {
		t.Fatal(err)
	}
}

func TestDirectorySyncDisabledKeepsCacheAndDoesNotReadCredentials(t *testing.T) {
	svc, sess := directoryFixture(t)
	seedDirectory(t, sess, "business")
	profile := sess.Meta.ID
	if _, err := sess.DB.Exec(`UPDATE accounts SET imap_host='imap.263.net.example.test' WHERE id='first'`); err != nil {
		t.Fatal(err)
	}
	// 凭据库置空后调用所有入口：若读取凭据会直接 panic。
	vault := sess.Vault
	sess.Vault = nil
	defer func() { sess.Vault = vault }()
	svc.directory.OnSessionOpened(sess)
	svc.directory.OnSettingsChanged(sess, config.AppSettings{})
	for _, force := range []bool{false, true} {
		if _, err := svc.SyncEnterpriseDirectory(profile, "business", force); !errors.Is(err, enterprise.ErrDirectoryDisabled) {
			t.Fatalf("手动刷新未封停：%v", err)
		}
	}
	mail := &AccountService{directory: &svc.directory}
	mail.refreshDirectory(sess, "business")
	for _, id := range []string{"first", "missing"} {
		if _, err := svc.SyncEnterpriseDirectory(profile, id, true); !errors.Is(err, enterprise.ErrAccount) {
			t.Fatalf("无效邮箱未返回账户错误：%v", err)
		}
	}
	if _, err := svc.SyncEnterpriseDirectory("stale", "business", true); !errors.Is(err, enterprise.ErrChanged) {
		t.Fatalf("跨空间刷新未拒绝：%v", err)
	}
	state, err := svc.GetEnterpriseDirectory(profile, "business")
	if err != nil || state.Revision != 1 || len(state.Members) != 1 || state.Members[0].Email != "designer@example.test" {
		t.Fatalf("本地目录缓存丢失：%+v %v", state, err)
	}
	hits, err := svc.SuggestEnterpriseRecipients(profile, "business", "wm")
	if err != nil || len(hits) != 1 || hits[0].Email != "designer@example.test" {
		t.Fatalf("本地目录联想失效：%+v %v", hits, err)
	}
}

func TestDirectoryAttachKeepsContactSyncAndMailLogin(t *testing.T) {
	svc, sess := directoryFixture(t)
	mail := &AccountService{mgr: svc.mgr, tokenMgr: svc.tokenMgr}
	AttachDirectorySync(svc, mail)
	if mail.directory == nil || svc.auto.exchange == nil || svc.tokenMgr == nil {
		t.Fatal("联系人同步或凭据管理器未接入")
	}
	vault := sess.Vault
	sess.Vault = nil
	defer func() { sess.Vault = vault }()
	mail.refreshDirectory(sess, "business")
	svc.directory.OnSessionOpened(sess)
	state, err := svc.GetEnterpriseDirectory(sess.Meta.ID, "business")
	if err != nil || state.Revision != 0 || len(state.Members) != 0 {
		t.Fatalf("账户接入刷新仍写入了目录：%+v %v", state, err)
	}
	// 普通邮箱账号仍保留，独立联系人同步状态可正常读取。
	list, err := accounts.List(sess.DB, vault)
	if err != nil || len(list) != 2 {
		t.Fatalf("普通邮箱账号受影响：%d %v", len(list), err)
	}
	status, err := svc.GetContactSync(sess.Meta.ID)
	if err != nil || status.AccountID != "" || status.Busy {
		t.Fatalf("独立联系人同步状态异常：%+v %v", status, err)
	}
}
