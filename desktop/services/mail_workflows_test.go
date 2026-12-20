package services

import (
	"testing"
	"time"

	"omnimail/internal/accounts"
	"omnimail/internal/mailfolders"
	"omnimail/internal/mailproto"
)

func TestSmartFilingSwitchesScopedToCurrentProfileAndImap(t *testing.T) {
	contacts, sess := directoryFixture(t)
	profile := sess.Meta.ID
	mail := NewMailService(contacts.mgr, nil, nil)
	archive, err := accounts.CreateLocalArchive(sess.DB, sess.Vault, accounts.CreateLocalArchiveRequest{Name: "本地归档"})
	if err != nil {
		t.Fatal(err)
	}
	// 切换空间后旧请求被拒绝，不能修改新空间的收发归类开关。
	if _, err := mail.GetSmartFiling("other"); err == nil {
		t.Fatal("跨空间读取智能归类")
	}
	if err := mail.SetSmartFiling("other", "first", true, false); err == nil {
		t.Fatal("跨空间修改智能归类")
	}

	prefs, err := mail.GetSmartFiling(profile)
	if err != nil {
		t.Fatal(err)
	}
	if len(prefs) != 2 {
		t.Fatalf("仅应列出 IMAP 邮箱：%+v", prefs)
	}
	for _, pref := range prefs {
		if pref.AccountID == archive.ID || pref.Incoming || pref.Outgoing || pref.Count != 0 {
			t.Fatalf("初始智能归类状态错误：%+v", pref)
		}
	}
	// 没有云端文件夹时不能开启写入开关。
	if err := mail.SetSmartFiling(profile, "first", true, false); err == nil {
		t.Fatal("空目录允许开启智能归类")
	}
	boxes := []mailproto.DiscoveredMailbox{
		{LocalFolder: "custom", RemoteName: "客户/报价", Delimiter: "/"},
		{LocalFolder: "custom", RemoteName: "客户/Atlas", Delimiter: "/"},
	}
	if err := mailfolders.Reconcile(sess.Ctx, sess.DB, "first", boxes, time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := mail.SetSmartFiling(profile, "first", true, false); err != nil {
		t.Fatal(err)
	}
	prefs, err = mail.GetSmartFiling(profile)
	if err != nil {
		t.Fatal(err)
	}
	first := prefs[0]
	if first.AccountID != "first" || !first.Incoming || first.Outgoing || first.Count != 2 {
		t.Fatalf("开启新收邮件后状态错误：%+v", first)
	}
	if prefs[1].AccountID != "business" || prefs[1].Incoming || prefs[1].Outgoing || prefs[1].Count != 0 {
		t.Fatalf("修改波及了其他邮箱：%+v", prefs[1])
	}
	// 分方向切换：只开启已发邮件。
	if err := mail.SetSmartFiling(profile, "first", false, true); err != nil {
		t.Fatal(err)
	}
	if prefs, err = mail.GetSmartFiling(profile); err != nil || prefs[0].Incoming || !prefs[0].Outgoing {
		t.Fatalf("切换为仅已发邮件失败：%+v %v", prefs, err)
	}
	// 两个方向均关闭时保留配置，允许再次开启。
	if err := mail.SetSmartFiling(profile, "first", false, false); err != nil {
		t.Fatal(err)
	}
	if prefs, err = mail.GetSmartFiling(profile); err != nil || prefs[0].Incoming || prefs[0].Outgoing || prefs[0].Count != 2 {
		t.Fatalf("关闭两个方向后状态错误：%+v %v", prefs, err)
	}
	// 预览只读取本机最近邮件，不产生 IMAP 写入。
	examples, err := mail.PreviewSmartFiling(profile, "first")
	if err != nil || len(examples) != 0 {
		t.Fatalf("空邮箱预览错误：%+v %v", examples, err)
	}
	// 本地归档与不存在的邮箱不能开启智能归类。
	if err := mail.SetSmartFiling(profile, archive.ID, true, false); err == nil {
		t.Fatal("本地归档允许开启智能归类")
	}
	if err := mail.SetSmartFiling(profile, "missing", true, false); err == nil {
		t.Fatal("不存在的邮箱允许开启智能归类")
	}
}
