package services

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"omnimail/internal/accounts"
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

func TestExistingMailboxAutomaticDirectory(t *testing.T) {
	svc, sess := directoryFixture(t)
	var calls atomic.Int32
	svc.directory.fetch = func(ctx context.Context, addr, email, secret string) (enterprise.Snapshot, error) {
		calls.Add(1)
		if addr != "ea.263.net:443" || email != "business@example.test" || secret != "fixture-business" {
			return enterprise.Snapshot{}, enterprise.ErrEAAuth
		}
		return directorySample(), nil
	}
	if _, err := sess.DB.Exec(`UPDATE accounts SET imap_host='imap.263.net.example.test' WHERE id='first'`); err != nil {
		t.Fatal(err)
	}
	svc.mgr.RegisterHook(&svc.directory)
	profile := sess.Meta.ID
	deadline := time.Now().Add(5 * time.Second)
	for {
		state, err := svc.GetEnterpriseDirectory(profile, "business")
		if err != nil {
			t.Fatal(err)
		}
		if state.Revision == 1 && len(state.Members) == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("打开空间后未自动更新目录")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if _, err := svc.SyncEnterpriseDirectory(profile, "business", false); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"first", "missing"} {
		if _, err := svc.SyncEnterpriseDirectory(profile, id, true); !errors.Is(err, enterprise.ErrAccount) {
			t.Fatal("访问了无效或非 263 邮箱", err)
		}
	}
	if calls.Load() != 1 {
		t.Fatal("重复请求或访问了其他邮箱")
	}
}

func TestDirectoryRetainsCacheOnError(t *testing.T) {
	svc, sess := directoryFixture(t)
	attempts := 0
	svc.directory.fetch = func(context.Context, string, string, string) (enterprise.Snapshot, error) {
		attempts++
		if attempts == 1 {
			return directorySample(), nil
		}
		return enterprise.Snapshot{}, enterprise.ErrEAAuth
	}
	profile := sess.Meta.ID
	if _, err := svc.SyncEnterpriseDirectory(profile, "business", false); err != nil {
		t.Fatal(err)
	}
	for _, force := range []bool{true, false, false} {
		if _, err := svc.SyncEnterpriseDirectory(profile, "business", force); !errors.Is(err, enterprise.ErrEAAuth) {
			t.Fatal(err)
		}
	}
	state, err := svc.GetEnterpriseDirectory(profile, "business")
	if err != nil || state.Revision != 1 || len(state.Members) != 1 || attempts != 2 {
		t.Fatal("失败后旧目录丢失或连续重试", err)
	}
}

func TestDirectoryCancelOnSwitch(t *testing.T) {
	svc, sess := directoryFixture(t)
	started := make(chan struct{})
	stopped := make(chan error, 1)
	svc.directory.fetch = func(ctx context.Context, addr, email, secret string) (enterprise.Snapshot, error) {
		close(started)
		<-ctx.Done()
		return directorySample(), nil
	}
	go func() { _, err := svc.SyncEnterpriseDirectory(sess.Meta.ID, "business", false); stopped <- err }()
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("未启动刷新")
	}
	svc.mgr.Close()
	select {
	case err := <-stopped:
		if err == nil {
			t.Fatal("关闭后写入目录")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("关闭后仍在等待响应")
	}
}
