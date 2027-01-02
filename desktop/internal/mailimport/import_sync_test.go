package mailimport

import (
	"slices"
	"testing"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapserver/imapmemserver"
	"omnimail/internal/mailfolders"
	"omnimail/internal/mailimport/clients"
	"omnimail/internal/profilemgr"
	"omnimail/internal/syncer"
)

func assertServerCount(t *testing.T, user *imapmemserver.User, name string, count int) {
	t.Helper()
	status, err := user.Status(name, &imap.StatusOptions{NumMessages: true})
	if count < 0 {
		if err == nil {
			t.Fatalf("线上不应创建 %s", name)
		}
		return
	}
	if err != nil || status.NumMessages == nil || int(*status.NumMessages) != count {
		t.Fatalf("%s 应有 %d 封邮件，得到 %v %v", name, count, status, err)
	}
}

func runAutomatic(t *testing.T, sess *profilemgr.Session, mgr *Manager, root string) JobSnapshot {
	t.Helper()
	p, err := mgr.DiscoverClients(t.Context(), sess, "", []clients.Root{{Path: root}})
	if err != nil || len(p.Sources) == 0 {
		t.Fatal(p, err)
	}
	req := ClientRequest{PreviewID: p.ID}
	for _, src := range p.Sources {
		req.Selections = append(req.Selections, ClientSelection{SourceID: src.ID, AccountID: src.ArchiveID, Automatic: true})
	}
	if _, err = mgr.StartClients(sess, req); err != nil {
		t.Fatal(err)
	}
	return waitForClientJob(t, mgr)
}

func popFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	putClientFile(t, root, "Thunderbird/profile/prefs.js", `user_pref("mail.server.server1.directory-rel", "[ProfD]Mail/pop.example.test");
user_pref("mail.server.server1.userName", "test@example.test");`)
	for id, folder := range map[string]string{"one": "Inbox", "two": "Sent", "three": "客户.sbd/订单", "four": "客户.sbd/Sent", "five": "Drafts"} {
		raw := makeTestEML("<"+id+"@example.test>", "from@example.test", "test@example.test", id, "", "Body")
		putClientFile(t, root, "Thunderbird/profile/Mail/pop.example.test/"+folder, "From - Sun Dec 27 10:10:00 2026\r\n"+string(raw))
	}
	return root
}

func TestPOPImportSyncConsent(t *testing.T) {
	sess, user := imapImportSession(t)
	if err := user.Create("已发送", nil); err != nil {
		t.Fatal(err)
	}
	mgr := NewManager(nil)
	root := popFixture(t)
	local := runAutomatic(t, sess, mgr, root)
	if local.AccountID != "a" || local.ImportedCount != 5 || local.FailedCount != 0 {
		t.Fatal(local)
	}
	folders, err := mailfolders.List(sess.DB)
	if err != nil || len(folders) != 3 {
		t.Fatal(folders, err)
	}
	pending, err := syncer.PendingImportAccounts(t.Context(), sess.DB, local.JobID)
	if err != nil || !slices.Equal(pending, []string{"a"}) {
		t.Fatal(pending, err)
	}
	review := func() syncer.ImportSyncPlan {
		t.Helper()
		plan, err := mgr.PreviewSync(t.Context(), sess, nil, "a", local.JobID, "")
		if err != nil {
			t.Fatal(err)
		}
		return plan
	}
	initial := review()
	if initial.Total != 5 || initial.Matched != 2 || !slices.Equal(initial.Missing, []string{"Drafts", "客户", "客户/Sent", "客户/订单"}) {
		t.Fatal(initial)
	}
	assertServerCount(t, user, "INBOX", 0)
	assertServerCount(t, user, "客户", -1)
	if err = mailfolders.ManageLocal(sess.DB, "a", folders[0].ID, "往来", false); err != nil {
		t.Fatal(err)
	}
	if _, err = mgr.StartSync(sess, nil, initial.ID, true); err != nil {
		t.Fatal(err)
	}
	if j := waitForClientJob(t, mgr); j.Status != StatusFailed || j.UploadedCount != 0 {
		t.Fatal("文件夹更名后沿用了旧确认", j)
	}
	assertServerCount(t, user, "客户", -1)
	assertServerCount(t, user, "往来", -1)
	assertServerCount(t, user, "INBOX", 0)
	existing := review()
	if _, err = mgr.StartSync(sess, nil, initial.ID, true); err == nil {
		t.Fatal("已失效的确认被重复使用")
	}
	if _, err = mgr.StartSync(sess, nil, existing.ID, false); err != nil {
		t.Fatal(err)
	}
	if j := waitForClientJob(t, mgr); j.Status != StatusCompleted || j.UploadedCount != 2 || j.UploadSkipped != 3 || j.UploadFailed != 0 {
		t.Fatal(j)
	}
	assertServerCount(t, user, "INBOX", 1)
	assertServerCount(t, user, "已发送", 1)
	assertServerCount(t, user, "Sent", -1)
	assertServerCount(t, user, "往来", -1)
	assertServerCount(t, user, "Drafts", -1)
	create := review()
	if create.Total != 3 || create.Matched != 0 || len(create.Missing) != 4 {
		t.Fatal(create)
	}
	if _, err = mgr.StartSync(sess, nil, create.ID, true); err != nil {
		t.Fatal(err)
	}
	if j := waitForClientJob(t, mgr); j.Status != StatusCompleted || j.UploadedCount != 3 || j.CloudFolders != 4 || j.UploadFailed != 0 {
		t.Fatal(j)
	}
	assertServerCount(t, user, "往来", 0)
	assertServerCount(t, user, "往来/订单", 1)
	assertServerCount(t, user, "往来/Sent", 1)
	assertServerCount(t, user, "Drafts", 1)
	if err = mailfolders.ManageLocal(sess.DB, "a", folders[0].ID, "过期", false); err == nil {
		t.Fatal("已上线的目录仍能按本机目录改名")
	}
	folders, err = mailfolders.List(sess.DB)
	if err != nil || len(folders) != 3 {
		t.Fatal(folders, err)
	}
	for _, f := range folders {
		if f.LocalOnly || !f.Present || !f.Selectable {
			t.Fatal(f)
		}
	}
	if pending, err = syncer.PendingImportAccounts(t.Context(), sess.DB, ""); err != nil || len(pending) != 0 {
		t.Fatal(pending, err)
	}
	if j := runAutomatic(t, sess, mgr, root); j.ImportedCount != 0 || j.SkippedDuplicate != 5 {
		t.Fatal(j)
	}
	if _, err = mgr.PreviewSync(t.Context(), sess, nil, "a", "", ""); err == nil {
		t.Fatal("复导产生了新目录或待同步邮件")
	}
}

func TestImportSyncSingleBranch(t *testing.T) {
	sess, user := imapImportSession(t)
	mgr := NewManager(nil)
	job := runAutomatic(t, sess, mgr, popFixture(t))
	var root string
	if err := sess.DB.QueryRow("SELECT id FROM pst_folders WHERE path='客户'").Scan(&root); err != nil {
		t.Fatal(err)
	}
	if _, err := mgr.PreviewSync(t.Context(), sess, nil, "a", job.JobID, root); err == nil {
		t.Fatal("混用了批次和文件夹范围")
	}
	plan, err := mgr.PreviewSync(t.Context(), sess, nil, "a", "", root)
	if err != nil || plan.Folders != 3 || plan.Total != 2 || len(plan.Missing) != 3 {
		t.Fatal(plan, err)
	}
	if _, err = mgr.StartSync(sess, nil, plan.ID, true); err != nil {
		t.Fatal(err)
	}
	if j := waitForClientJob(t, mgr); j.Status != StatusCompleted || j.TargetFolder != root || j.UploadedCount != 2 || j.UploadFailed != 0 {
		t.Fatal(j)
	}
	assertServerCount(t, user, "INBOX", 0)
	assertServerCount(t, user, "Sent", -1)
	assertServerCount(t, user, "客户/Sent", 1)
	assertServerCount(t, user, "客户/订单", 1)
	if _, err = mgr.PreviewSync(t.Context(), sess, nil, "a", "", root); err == nil {
		t.Fatal("已同步的目录扩大到了整个邮箱")
	}
	left, err := mgr.PreviewSync(t.Context(), sess, nil, "a", job.JobID, "")
	if err != nil || left.Total != 3 || left.Matched != 1 {
		t.Fatal(left, err)
	}
}
