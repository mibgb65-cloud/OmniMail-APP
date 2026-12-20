package services

import (
	"omnimail/internal/syncer"
	"testing"
)

func TestContactBackupScope(t *testing.T) {
	svc, sess := directoryFixture(t)
	profile := sess.Meta.ID
	if _, err := svc.backupSession(profile, "first"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ListContactBackups("other", "first"); err == nil {
		t.Fatal("跨空间访问")
	}
	if _, err := svc.BackupContacts(profile, "missing", "fixture-password"); err == nil {
		t.Fatal("访问无效邮箱")
	}
	if _, err := svc.BackupContacts(profile, "first", "short"); err == nil {
		t.Fatal("短密码")
	}
	if _, err := svc.RestoreContacts(profile, "first", "fixture-password", syncer.ContactBackup{}); err == nil {
		t.Fatal("空版本")
	}
	if _, err := sess.DB.Exec("UPDATE accounts SET protocol='jmap' WHERE id='first'"); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ListContactBackups(profile, "first"); err == nil {
		t.Fatal("非 IMAP 邮箱")
	}
}
