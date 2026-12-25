package services

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"omnimail/internal/accounts"
	"omnimail/internal/contacts/enterprise"
)

func stubDirectoryFetch(svc *ContactService, fn func(email, secret string) (enterprise.Snapshot, error)) {
	svc.directory.fetch = func(_ context.Context, addr, email, secret string) (enterprise.Snapshot, error) {
		if addr != eaDirectoryAddr {
			return enterprise.Snapshot{}, enterprise.ErrSource
		}
		return fn(email, secret)
	}
}

func TestDirectoryAutoSyncUsesStoredCredential(t *testing.T) {
	svc, sess := directoryFixture(t)
	secret, _ := sess.Vault.Get(accounts.VaultImapPassKey("business"))
	var calls atomic.Int32
	stubDirectoryFetch(svc, func(email, got string) (enterprise.Snapshot, error) {
		calls.Add(1)
		if email != "business@example.test" || got != secret || got == "" {
			return enterprise.Snapshot{}, enterprise.ErrEAAuth
		}
		return directorySample(), nil
	})
	if _, err := sess.DB.Exec(`UPDATE accounts SET imap_host='imap.263.net.example.test' WHERE id='first'`); err != nil {
		t.Fatal(err)
	}
	profile := sess.Meta.ID
	svc.mgr.RegisterHook(&svc.directory)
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
		t.Fatalf("新鲜目录被重复请求：%d", calls.Load())
	}
	if _, err := svc.SyncEnterpriseDirectory(profile, "business", true); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 2 {
		t.Fatal("手动刷新未强制请求")
	}
}

func TestDirectoryFailureKeepsCacheAndBacksOff(t *testing.T) {
	svc, sess := directoryFixture(t)
	var calls atomic.Int32
	stubDirectoryFetch(svc, func(_, _ string) (enterprise.Snapshot, error) {
		if calls.Add(1) == 1 {
			return directorySample(), nil
		}
		return enterprise.Snapshot{}, enterprise.ErrEAAuth
	})
	profile := sess.Meta.ID
	if _, err := svc.SyncEnterpriseDirectory(profile, "business", true); err != nil {
		t.Fatal(err)
	}
	for _, force := range []bool{true, false, false} {
		if _, err := svc.SyncEnterpriseDirectory(profile, "business", force); !errors.Is(err, enterprise.ErrEAAuth) {
			t.Fatal("认证失败未返回对应错误", force, err)
		}
	}
	state, err := svc.GetEnterpriseDirectory(profile, "business")
	if err != nil || state.Revision != 1 || len(state.Members) != 1 || calls.Load() != 2 {
		t.Fatalf("失败后旧目录丢失或未退避：%d %v", calls.Load(), err)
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
	go func() {
		_, err := svc.SyncEnterpriseDirectory(sess.Meta.ID, "business", true)
		stopped <- err
	}()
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
