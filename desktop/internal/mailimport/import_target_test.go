package mailimport

import (
	"testing"

	"omnimail/internal/mailfolders"
	"omnimail/internal/profilemgr"
	"omnimail/internal/syncer"
)

func syncFolderID(t *testing.T, plan syncer.ImportSyncPlan, name string) string {
	t.Helper()
	for _, f := range plan.Targets {
		if f.Path == name && f.Selectable {
			return f.ID
		}
	}
	t.Fatalf("预览缺少邮箱目录 %s", name)
	return ""
}

func selectedSync(t *testing.T, mgr *Manager, sess *profilemgr.Session, plan syncer.ImportSyncPlan, choice syncer.ImportSyncTarget) JobSnapshot {
	t.Helper()
	if _, err := mgr.StartSyncTo(sess, nil, plan.ID, choice); err != nil {
		t.Fatal(err)
	}
	return waitForClientJob(t, mgr)
}

func TestImportTargetOutlookEmpty(t *testing.T) {
	sess, user := imapImportSession(t)
	mgr := NewManager(nil)
	if err := user.Create("Listmonk", nil); err != nil {
		t.Fatal(err)
	}
	var folder mailfolders.Folder
	for _, name := range []string{"根目录 - 邮箱", "IPM_SUBTREE", "Listmonk"} {
		var err error
		folder, err = mailfolders.CreateLocal(sess.DB, "a", folder.ID, name)
		if err != nil {
			t.Fatal(err)
		}
	}
	plan, err := mgr.PreviewSync(t.Context(), sess, nil, "a", "", folder.ID)
	if err != nil || plan.Total != 0 || len(plan.Missing) != 3 || plan.SuggestedID != syncFolderID(t, plan, "Listmonk") || plan.SuggestedName != "Listmonk" {
		t.Fatal(plan, err)
	}
	done := selectedSync(t, mgr, sess, plan, syncer.ImportSyncTarget{FolderID: plan.SuggestedID})
	if done.Status != StatusCompleted || done.UploadFailed != 0 || done.CloudFolders != 1 || done.SyncDestination != "Listmonk" {
		t.Fatal(done)
	}
	assertServerCount(t, user, "Listmonk", 0)
	for _, name := range plan.Missing {
		assertServerCount(t, user, name, -1)
	}
	if _, err = mailfolders.Local(sess.DB, "a", folder.ID); err == nil {
		t.Fatal("合并后仍有重复的空目录")
	}
	if _, err = mgr.StartSyncTo(sess, nil, plan.ID, syncer.ImportSyncTarget{Create: true, Name: "其他"}); err == nil {
		t.Fatal("重复使用了旧预览")
	}
}

func TestImportTargetNewPath(t *testing.T) {
	for _, parent := range []string{"", "客户资料"} {
		t.Run("创建到"+parent, func(t *testing.T) {
			sess, user := imapImportSession(t)
			mgr := NewManager(nil)
			if err := user.Create("客户资料", nil); err != nil {
				t.Fatal(err)
			}
			local := runAutomatic(t, sess, mgr, popFixture(t))
			plan, err := mgr.PreviewSync(t.Context(), sess, nil, "a", local.JobID, "")
			if err != nil || plan.Total != 5 {
				t.Fatal(plan, err)
			}
			choice := syncer.ImportSyncTarget{Create: true, Name: " 订单备份 "}
			remote, display := "订单备份", "订单备份"
			if parent != "" {
				choice.FolderID = syncFolderID(t, plan, parent)
				remote = parent + "/" + remote
				display = parent + " / " + display
			}
			done := selectedSync(t, mgr, sess, plan, choice)
			if done.Status != StatusCompleted || done.UploadFailed != 0 || done.CloudFolders != 1 || done.UploadedCount != 5 || done.SyncDestination != display {
				t.Fatal(done)
			}
			assertServerCount(t, user, remote, 5)
			assertServerCount(t, user, "客户", -1)
			assertServerCount(t, user, "INBOX", 0)
			assertServerCount(t, user, "客户资料", 0)
			var count int
			err = sess.DB.QueryRow(`SELECT count(*) FROM messages m JOIN remote_mailboxes b ON b.id=m.remote_mailbox_id AND b.local_folder=m.folder
 JOIN pst_messages p ON p.message_id=m.id AND p.folder_id=m.folder WHERE b.remote_name=? AND m.remote_uid>0 AND p.pending_box=''`, remote).Scan(&count)
			if err != nil || count != 5 {
				t.Fatal(count, err)
			}
			if ids, err := syncer.PendingImportAccounts(t.Context(), sess.DB, ""); err != nil || len(ids) > 0 {
				t.Fatal(ids, err)
			}
		})
	}
}

func TestImportTargetKeepsOtherJob(t *testing.T) {
	sess, user := imapImportSession(t)
	mgr := NewManager(nil)
	if err := user.Create("项目", nil); err != nil {
		t.Fatal(err)
	}
	var jobs []string
	for _, n := range []string{"one", "two"} {
		root := t.TempDir()
		raw := makeTestEML("<"+n+"@example.test>", "from@example.test", "test@example.test", n, "", "Content")
		putClientFile(t, root, "test@example.test/历史邮件/"+n+".eml", string(raw))
		jobs = append(jobs, runAutomatic(t, sess, mgr, root).JobID)
	}
	plan, err := mgr.PreviewSync(t.Context(), sess, nil, "a", jobs[0], "")
	if err != nil || plan.Total != 1 {
		t.Fatal(plan, err)
	}
	done := selectedSync(t, mgr, sess, plan, syncer.ImportSyncTarget{FolderID: syncFolderID(t, plan, "项目")})
	if done.UploadedCount != 1 || done.UploadFailed > 0 {
		t.Fatal(done)
	}
	assertServerCount(t, user, "项目", 1)
	assertServerCount(t, user, "历史邮件", -1)
	next, err := mgr.PreviewSync(t.Context(), sess, nil, "a", jobs[1], "")
	if err != nil || next.Total != 1 || len(next.Missing) != 1 || next.Missing[0] != "历史邮件" {
		t.Fatal(next, err)
	}
	done = selectedSync(t, mgr, sess, next, syncer.ImportSyncTarget{FolderID: syncFolderID(t, next, "INBOX")})
	if done.UploadedCount != 1 || done.UploadFailed > 0 {
		t.Fatal(done)
	}
	assertServerCount(t, user, "INBOX", 1)
	assertServerCount(t, user, "项目", 1)
}

func TestImportTargetSubtreePartial(t *testing.T) {
	sess, user := imapImportSession(t)
	mgr := NewManager(nil)
	if err := user.Create("工作/待办", nil); err != nil {
		t.Fatal(err)
	}
	runAutomatic(t, sess, mgr, popFixture(t))
	var source, sha string
	if err := sess.DB.QueryRow("SELECT id FROM pst_folders WHERE path='客户'").Scan(&source); err != nil {
		t.Fatal(err)
	}
	if err := sess.DB.QueryRow("SELECT raw_blob_sha256 FROM messages WHERE subject='four'").Scan(&sha); err != nil {
		t.Fatal(err)
	}
	if _, err := sess.DB.Exec("UPDATE messages SET raw_blob_sha256='absent' WHERE subject='four'"); err != nil {
		t.Fatal(err)
	}
	sync := func() JobSnapshot {
		t.Helper()
		plan, err := mgr.PreviewSync(t.Context(), sess, nil, "a", "", source)
		if err != nil {
			t.Fatal(err)
		}
		return selectedSync(t, mgr, sess, plan, syncer.ImportSyncTarget{FolderID: syncFolderID(t, plan, "工作/待办")})
	}
	done := sync()
	if done.UploadedCount != 1 || done.UploadFailed != 1 || done.UploadTotal != 2 {
		t.Fatal(done)
	}
	var folder string
	if err := sess.DB.QueryRow("SELECT f.path FROM messages m JOIN pst_folders f ON m.folder=f.id WHERE subject='four' AND remote_uid=0").Scan(&folder); err != nil || folder != "客户/Sent" {
		t.Fatal(folder, err)
	}
	if _, err := sess.DB.Exec("UPDATE messages SET raw_blob_sha256=? WHERE subject='four'", sha); err != nil {
		t.Fatal(err)
	}
	done = sync()
	if done.UploadedCount != 1 || done.UploadFailed != 0 || done.UploadTotal != 1 {
		t.Fatal(done)
	}
	assertServerCount(t, user, "工作/待办", 2)
	assertServerCount(t, user, "客户", -1)
	assertServerCount(t, user, "INBOX", 0)
	if _, err := mgr.PreviewSync(t.Context(), sess, nil, "a", "", source); err == nil {
		t.Fatal("已同步的来源仍在待同步列表中")
	}
}
