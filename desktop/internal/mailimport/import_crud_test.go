package mailimport

import (
	"testing"
	"time"

	"omnimail/internal/mailfolders"
	"omnimail/internal/mailproto"
	"omnimail/internal/syncer"
)

func TestImportedMailAndFolderChanges(t *testing.T) {
	sess, user := imapImportSession(t)
	db := sess.DB
	root, err := mailfolders.CreateLocal(db, "a", "", "项目")
	if err != nil {
		t.Fatal(err)
	}
	inbox, err := mailfolders.CreateLocal(db, "a", root.ID, "往来")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = mailfolders.CreateLocal(db, "a", "", "Sent Items"); err == nil {
		t.Fatal("系统文件夹重复创建")
	}
	if _, err = mailfolders.CreateLocal(db, "a", root.ID, "往来"); err == nil {
		t.Fatal("创建了同名子文件夹")
	}
	if err = mailfolders.ManageLocal(db, "a", root.ID, "", true); err == nil {
		t.Fatal("误删了带子文件夹的目录")
	}
	raw := makeTestEML("<move@example.test>", "from@example.test", "test@example.test", "Test", "", "Body")
	file := putClientFile(t, t.TempDir(), "mail.eml", string(raw))
	deps := RunDeps{DB: db, Blobs: sess.Blobs}
	req := ImportRequest{AccountID: "a", Paths: []string{file}, TargetFolder: inbox.ID, SkipDuplicates: true}
	if j := RunImport(t.Context(), "files", req, deps); j.ImportedCount != 1 {
		t.Fatal(j)
	}
	var id string
	if err = db.QueryRow(`SELECT id FROM messages WHERE account_id='a' AND folder=? AND body_text LIKE '%Body%'`, inbox.ID).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if err = mailfolders.ManageLocal(db, "a", inbox.ID, "", true); err == nil {
		t.Fatal("误删了含邮件的文件夹")
	}
	if err = mailfolders.ManageLocal(db, "a", root.ID, "合同", false); err != nil {
		t.Fatal(err)
	}
	if child, err := mailfolders.Local(db, "a", inbox.ID); err != nil || child.Path != "合同/往来" {
		t.Fatal(child, err)
	}
	ids := []string{id}
	if _, err = syncer.ToggleStarLocalAndQueue(db, ids, true); err != nil {
		t.Fatal(err)
	}
	if _, err = syncer.MarkReadLocalAndQueue(db, ids, true); err != nil {
		t.Fatal(err)
	}
	if _, err = syncer.MoveFolderLocalAndQueue(db, ids, root.ID); err != nil {
		t.Fatal(err)
	}
	if err = mailfolders.ManageLocal(db, "a", inbox.ID, "", true); err != nil {
		t.Fatal(err)
	}
	if j := RunImport(t.Context(), "bad", req, deps); j.Status != StatusFailed {
		t.Fatal("指定的目录已删除", j)
	}
	var n int
	if err = db.QueryRow(`SELECT count(*) FROM messages WHERE folder=? AND is_unread=0 AND is_starred=1 AND NOT EXISTS(SELECT 1 FROM imap_op_queue)`, root.ID).Scan(&n); err != nil || n != 1 {
		t.Fatal(n, err)
	}
	plan, err := syncer.PreviewImportSync(t.Context(), sess, nil, "a", "files", "")
	if err != nil || plan.Total != 1 || len(plan.Missing) != 1 || plan.Missing[0] != "合同" {
		t.Fatal(plan, err)
	}
	if err = syncer.SyncImported(t.Context(), sess, nil, plan, true, nil); err != nil {
		t.Fatal(err)
	}
	assertServerCount(t, user, "合同", 1)
	assertServerCount(t, user, "项目", -1)
	assertServerCount(t, user, "合同/往来", -1)
	guard, err := mailfolders.CreateLocal(db, "a", "", "本机")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = syncer.MoveFolderLocalAndQueue(db, ids, guard.ID); err == nil {
		t.Fatal("把线上邮件移入未同步的本机目录")
	}
	if _, err = syncer.MoveFolderLocalAndQueue(db, ids, "archive"); err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRow(`SELECT count(*) FROM imap_op_queue WHERE message_id=? AND op_type='move' AND remote_uid>0 AND target_folder='archive'`, id).Scan(&n); err != nil || n != 1 {
		t.Fatal(n, err)
	}
}

func TestLocalImportIsolationAndDelete(t *testing.T) {
	sess, accounts := clientSession(t)
	db := sess.DB
	other, err := mailfolders.CreateLocal(db, accounts[1], "", "项目")
	if err != nil {
		t.Fatal(err)
	}
	if err = mailfolders.ManageLocal(db, accounts[0], other.ID, "误改", false); err == nil {
		t.Fatal("跨账号改名")
	}
	raw := makeTestEML("<test@example.test>", "sender@example.test", "one@example.test", "Test", "", "Body")
	file := putClientFile(t, t.TempDir(), "mail.eml", string(raw))
	deps := RunDeps{DB: db, Blobs: sess.Blobs}
	req := ImportRequest{AccountID: accounts[0], Paths: []string{file}, TargetFolder: other.ID, SkipDuplicates: true}
	if j := RunImport(t.Context(), "bad", req, deps); j.Status != StatusFailed {
		t.Fatal("跨账号写入", j)
	}
	req.TargetFolder = "inbox"
	if j := RunImport(t.Context(), "files", req, deps); j.ImportedCount != 1 {
		t.Fatal(j)
	}
	var id string
	if err = db.QueryRow(`SELECT id FROM messages WHERE account_id=? AND folder='inbox'`, accounts[0]).Scan(&id); err != nil {
		t.Fatal(err)
	}
	ids := []string{id}
	if _, err = syncer.MoveFolderLocalAndQueue(db, ids, other.ID); err == nil {
		t.Fatal("跨账号移动")
	}
	if _, err = db.Exec(`UPDATE pst_messages SET pending_box='pending' WHERE message_id=?`, id); err != nil {
		t.Fatal(err)
	}
	if _, err = syncer.DeletePermanentlyLocalAndQueue(db, ids); err == nil {
		t.Fatal("删除了上传结果待确认的邮件")
	}
	if _, err = db.Exec(`UPDATE pst_messages SET pending_box='' WHERE message_id=?`, id); err != nil {
		t.Fatal(err)
	}
	if _, err = syncer.MoveFolderLocalAndQueue(db, ids, "trash"); err != nil {
		t.Fatal(err)
	}
	if _, err = syncer.DeletePermanentlyLocalAndQueue(db, ids); err != nil {
		t.Fatal(err)
	}
	var n int
	if err = db.QueryRow(`SELECT (SELECT count(*) FROM messages)+(SELECT count(*) FROM messages_fts)+(SELECT count(*) FROM pst_messages)+(SELECT count(*) FROM imap_op_queue)`).Scan(&n); err != nil || n != 0 {
		t.Fatal(n, err)
	}
}

func TestSyncIntoExistingFolderAndNewChild(t *testing.T) {
	sess, user := imapImportSession(t)
	ctx := t.Context()
	if err := user.Create("客户", nil); err != nil {
		t.Fatal(err)
	}
	boxes := []mailproto.DiscoveredMailbox{{RemoteName: "客户", LocalFolder: "custom", Delimiter: "/"}}
	if err := mailfolders.Reconcile(ctx, sess.DB, "a", boxes, time.Now()); err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	for id, dir := range map[string]string{"one": "客户", "two": "客户/订单", "three": "客户二", "four": "Inbox"} {
		data := makeTestEML("<"+id+"@example.test>", "sender@example.test", "test@example.test", id, "", "Message")
		putClientFile(t, root, "test@example.test/"+dir+"/1.eml", string(data))
	}
	mgr := NewManager(nil)
	job := runAutomatic(t, sess, mgr, root)
	if job.ImportedCount != 4 || job.AccountID != "a" {
		t.Fatal(job)
	}
	var parent mailfolders.Folder
	folders, err := mailfolders.List(sess.DB)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range folders {
		if f.Path == "客户" {
			parent = f
		}
	}
	if !parent.Present || !parent.HasLocalImports {
		t.Fatal("没有显示待同步的导入邮件", parent)
	}
	p, err := mgr.PreviewSync(ctx, sess, nil, "a", "", parent.ID)
	if err != nil || p.Total != 2 || len(p.Missing) != 1 || p.Missing[0] != "客户/订单" || p.Matched != 1 {
		t.Fatal(p, err)
	}
	assertServerCount(t, user, "客户/订单", -1)
	if _, err = mgr.StartSync(sess, nil, p.ID, true); err != nil {
		t.Fatal(err)
	}
	if j := waitForClientJob(t, mgr); j.UploadedCount != 2 || j.UploadFailed != 0 {
		t.Fatal(j)
	}
	assertServerCount(t, user, "客户", 1)
	assertServerCount(t, user, "客户/订单", 1)
	assertServerCount(t, user, "客户二", -1)
	assertServerCount(t, user, "INBOX", 0)
	if _, err = mgr.PreviewSync(ctx, sess, nil, "a", "", parent.ID); err == nil {
		t.Fatal("空目录范围扩展到了整个邮箱")
	}
}
