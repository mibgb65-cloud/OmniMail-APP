package services

import (
	"bytes"
	"errors"
	"testing"
	"time"

	"omnimail/internal/contacts/backup"
	"omnimail/internal/events"
	"omnimail/internal/profilemgr"
)

func TestContactSyncLifecycle(t *testing.T) {
	svc, sess := directoryFixture(t)
	profile := sess.Meta.ID
	password := "contact-test-passphrase"
	if _, err := svc.EnableContactSync("other", "first", password); err == nil {
		t.Fatal("跨空间开启同步")
	}
	if _, err := svc.EnableContactSync(profile, "first", "short"); err == nil {
		t.Fatal("同步密码过短")
	}
	if _, err := svc.EnableContactSync(profile, "first", password); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.EnableContactSync(profile, "business", password); err == nil {
		t.Fatal("覆盖了其他邮箱的同步")
	}
	c, err := backup.Cursor(sess.Ctx, sess.DB)
	if err != nil {
		t.Fatal(err)
	}
	want, err := backup.SyncKey("first@example.test", password)
	if err != nil {
		t.Fatal(err)
	}
	received := make(chan bool, 4)
	svc.auto.bus = events.NewBus()
	svc.auto.bus.Subscribe(func(event string, data any) {
		if event == contactSyncEvent {
			info := data.(map[string]any)
			received <- info["profileId"] == profile && info["changed"] == true
		}
	})
	svc.auto.exchange = func(current *profilemgr.Session, cur backup.SyncCursor, key []byte) (bool, error) {
		if current != sess || cur.Account != "first" || !bytes.Equal(want, key) {
			return false, backup.ErrSyncPassword
		}
		return true, nil
	}
	// 先有设置再打开工作空间，验证凭据和后台任务能自动恢复。
	svc.mgr.RegisterHook(&svc.auto)
	select {
	case ok := <-received:
		if !ok {
			t.Fatal("同步事件或读取的密钥有误")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("打开空间未自动同步")
	}
	if err = svc.DisableContactSync(profile, "business"); err == nil {
		t.Fatal("关闭了错误邮箱")
	}
	if err = svc.DisableContactSync(profile, "first"); err != nil {
		t.Fatal(err)
	}
	if _, ok := sess.Vault.Get(syncSecret(c)); ok {
		t.Fatal("关闭后仍保留同步密钥")
	}
	if err = svc.auto.step(sess, c); !errors.Is(err, backup.ErrChanged) {
		t.Fatal("停用后仍执行旧任务", err)
	}
	status, err := svc.GetContactSync(profile)
	if err != nil || status.AccountID != "" || status.Busy || status.Pending {
		t.Fatal("同步状态未清除", err)
	}
}
