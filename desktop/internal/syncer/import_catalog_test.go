package syncer

import (
	"slices"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"
	"omnimail/internal/mailfolders"
	"omnimail/internal/mailproto"
)

func TestImportCatalogMatchesExactCloudPaths(t *testing.T) {
	catalog := newImportCatalog([]mailproto.DiscoveredMailbox{
		{RemoteName: "INBOX", LocalFolder: "inbox", Delimiter: "."},
		{RemoteName: "已发送邮件", LocalFolder: "sent", Delimiter: "."},
		{RemoteName: "Sent", LocalFolder: "custom", Delimiter: "."},
		{RemoteName: "客户", LocalFolder: "custom", Delimiter: "."},
		{RemoteName: "客户.Sent", LocalFolder: "custom", Delimiter: "."},
		{RemoteName: "空目录", LocalFolder: "custom", Delimiter: ".", NoSelect: true},
		{RemoteName: "只读", LocalFolder: "custom", Delimiter: ".", Attrs: []imap.MailboxAttr{imap.MailboxAttrNoInferiors}},
	})
	for _, tt := range []struct {
		path, bound, remote string
		missing             []string
	}{
		{"Sent", "", "已发送邮件", nil},
		{"Sent", "Sent", "Sent", nil},
		{"Sent/报价", "", "已发送邮件.报价", []string{"已发送邮件.报价"}},
		{"客户/Sent", "", "客户.Sent", nil},
		{"客户/A.B/订单", "", "客户.A．B.订单", []string{"客户.A．B", "客户.A．B.订单"}},
		{"空目录", "", "", nil},
		{"只读/新建", "", "", nil},
		{"客户/../越界", "", "", nil},
	} {
		remote, missing := catalog.match(&pstFolder{path: tt.path, bound: tt.bound})
		if remote != tt.remote || !slices.Equal(missing, tt.missing) {
			t.Errorf("%s %s: %q %q", tt.path, tt.bound, remote, missing)
		}
	}
}

func TestIMAPParentWithLocalChildren(t *testing.T) {
	db := unreadFixture(t, 1)
	cli := folderServer(t, true)
	ctx := t.Context()
	parent, err := createIMAPFolder(ctx, db, cli, "a", "", "项目")
	if err != nil {
		t.Fatal(err)
	}
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	tree := mailfolders.ImportTree{Account: "a", Job: "one"}
	child, err := tree.Resolve(tx, "项目/合同", "mail")
	if err != nil {
		t.Fatal(err)
	}
	if err = tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if _, err = mailfolders.CreateLocal(db, "a", "", "已存在"); err != nil {
		t.Fatal(err)
	}
	if err = changeIMAPFolder(ctx, db, cli, parent, "", true); err == nil {
		t.Fatal("删除了仍有子目录的父目录")
	}
	if err = changeIMAPFolder(ctx, db, cli, parent, "已存在", false); err == nil {
		t.Fatal("线上父目录与本机目录重名")
	}
	if _, err = createIMAPFolder(ctx, db, cli, "a", "", "已存在"); err == nil {
		t.Fatal("允许新建同名线上目录")
	}
	if _, err = db.Exec(`UPDATE messages SET remote_uid=0,remote_mailbox_id='',folder=? WHERE id='1'`, parent.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`INSERT INTO pst_messages(message_id,folder_id,fingerprint,job_id,pending_box) VALUES('1',?,'test','job','a:项目')`, parent.ID); err != nil {
		t.Fatal(err)
	}
	if err = changeIMAPFolder(ctx, db, cli, parent, "客户", false); err != nil {
		t.Fatal(err)
	}
	moved, err := mailfolders.Local(db, "a", child)
	if err != nil || moved.Path != "客户/合同" {
		t.Fatal(moved, err)
	}
	checkCount(t, db, `SELECT count(*) FROM pst_messages WHERE pending_box='a:客户'`, 1)
	if _, err := cli.Status("客户/合同", &imap.StatusOptions{NumMessages: true}).Wait(); err == nil {
		t.Fatal("新建了未经确认的子目录")
	}
	if err = mailfolders.ManageLocal(db, "a", child, "", true); err != nil {
		t.Fatal(err)
	}
}

func TestImportRecognizesExistingSystemFoldersBeforeCreating(t *testing.T) {
	ctx := t.Context()
	db := unreadFixture(t, 1)
	cli := folderServer(t, true)
	for _, name := range []string{"Posta inviata", "已删除邮件", "草稿箱", "客户/Sent", "发件箱"} {
		if err := cli.Create(name, nil).Wait(); err != nil {
			t.Fatal(err)
		}
	}
	// 模拟升级前以普通文件夹保存的已发送目录和其中的导入邮件。
	old := []mailproto.DiscoveredMailbox{{RemoteName: "Posta inviata", LocalFolder: "custom", Delimiter: "/"}}
	if err := mailfolders.Reconcile(ctx, db, "a", old, time.Now()); err != nil {
		t.Fatal(err)
	}
	previous := old[0].LocalFolder
	mustHistoryExec(t, db, `UPDATE messages SET folder=?,remote_uid=0,remote_mailbox_id='' WHERE id='1'`, previous)
	mustHistoryExec(t, db, `INSERT INTO pst_messages(message_id,folder_id,job_id,fingerprint,kind) VALUES ('1',?,'j','f','mail')`, previous)
	boxes, err := listIMAPFolders(ctx, cli)
	if err != nil {
		t.Fatal(err)
	}
	catalog := newImportCatalog(boxes)
	for path, want := range map[string]string{"Sent": "Posta inviata", "Trash": "已删除邮件", "Drafts": "草稿箱", "客户/Sent": "客户/Sent"} {
		remote, missing := catalog.match(&pstFolder{path: path})
		if remote != want || len(missing) != 0 {
			t.Fatal(path, remote, missing)
		}
	}
	if catalog.names["发件箱"].LocalFolder != "custom" || catalog.names["客户/Sent"].LocalFolder != "custom" {
		t.Fatal("将发件箱或嵌套目录识别成了系统目标")
	}
	if err = mailfolders.Reconcile(ctx, db, "a", boxes, time.Now()); err != nil {
		t.Fatal(err)
	}
	checkCount(t, db, `SELECT count(*) FROM messages m JOIN pst_messages p ON p.message_id=m.id WHERE m.folder='sent' AND p.folder_id='sent'`, 1)
}

func TestImportSystemNamespaces(t *testing.T) {
	cli := folderServer(t, true)
	for _, name := range []string{"INBOX.Posta inviata", "INBOX/已删除邮件", "[Gmail]/Bozze", "客户/已发出", "客户.回收站", "INBOX/客户/Sent"} {
		if err := cli.Create(name, nil).Wait(); err != nil {
			t.Fatal(err)
		}
	}
	boxes, err := listIMAPFolders(t.Context(), cli)
	if err != nil {
		t.Fatal(err)
	}
	catalog := newImportCatalog(boxes)
	for path, want := range map[string]string{"Sent": "INBOX.Posta inviata", "Trash": "INBOX/已删除邮件", "Drafts": "[Gmail]/Bozze"} {
		name, missing := catalog.match(&pstFolder{path: path})
		if name != want || len(missing) != 0 {
			t.Fatal(path, name, missing)
		}
	}
	for _, name := range []string{"客户/已发出", "客户.回收站", "INBOX/客户/Sent"} {
		if catalog.names[name].LocalFolder != "custom" {
			t.Fatal("误用自定义子文件夹", name)
		}
	}
	conflict := newImportCatalog([]mailproto.DiscoveredMailbox{
		{RemoteName: "INBOX", LocalFolder: "inbox", Delimiter: "/"},
		{RemoteName: "Sent", LocalFolder: "trash", Delimiter: "/"},
	})
	for _, path := range []string{"Sent", "Sent/客户"} {
		if name, missing := conflict.match(&pstFolder{path: path}); name != "" || len(missing) != 0 {
			t.Fatal("同名目录与服务器声明的用途冲突", name, missing)
		}
	}
}
