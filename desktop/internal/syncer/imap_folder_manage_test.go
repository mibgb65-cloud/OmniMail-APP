package syncer

import (
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"
	"omnimail/internal/accounts"
	"omnimail/internal/mailfolders"
	"omnimail/internal/mailproto"
)

func TestManageCloudFolder(t *testing.T) {
	ctx := t.Context()
	db := unreadFixture(t, 0)
	cli := folderServer(t, true)
	create := func(parent, name string) mailfolders.Folder {
		t.Helper()
		f, err := createIMAPFolder(ctx, db, cli, "a", parent, name)
		if err != nil {
			t.Fatal(err)
		}
		return f
	}
	root := create("", "Leads")
	child := create(root.ID, "UK")
	if err := changeIMAPFolder(ctx, db, cli, root, "", true); err == nil {
		t.Fatal("不可删除含子目录的文件夹")
	}
	if err := changeIMAPFolder(ctx, db, cli, root, "Clients", false); err != nil {
		t.Fatal(err)
	}
	list, err := listIMAPFolders(ctx, cli)
	if err != nil {
		t.Fatal(err)
	}
	if err = mailfolders.Reconcile(ctx, db, "a", list, time.Now()); err != nil {
		t.Fatal(err)
	}
	child, err = mailfolders.Lookup(db, "a", child.ID)
	if err != nil || child.Path != "Leads/UK" {
		t.Fatal("子目录标识或路径错误", child, err)
	}
	if err = changeIMAPFolder(ctx, db, cli, child, "", true); err != nil {
		t.Fatal(err)
	}
	next := create("", "Leads")
	if next.ID == root.ID {
		t.Fatal("旧位置复用了仍有引用的目录标识")
	}
	create(root.ID, "DE")
	if _, err = mailfolders.Lookup(db, "a", child.ID); err == nil {
		t.Fatal("已删除的目录仍可使用")
	}
}

func TestCloudFolderReadBackWithoutCopyUID(t *testing.T) {
	db := unreadFixture(t, 0)
	cli := folderServer(t, true)
	folder, err := createIMAPFolder(t.Context(), db, cli, "a", "", "Orders")
	if err != nil {
		t.Fatal(err)
	}
	acc := accounts.EmailAccountDTO{ID: "a"}
	inbox := mailproto.DiscoveredMailbox{RemoteName: "INBOX", LocalFolder: "inbox"}
	ids, err := syncSingleMailbox(cli, db, nil, nil, nil, acc, inbox)
	if err != nil || len(ids) != 2 {
		t.Fatal(ids, err)
	}
	if _, err = MoveFolderLocalAndQueue(db, ids, folder.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = MarkReadLocalAndQueue(db, ids, true); err != nil {
		t.Fatal(err)
	}
	var ops []queuedOp
	for _, id := range ids {
		op := queuedOp{mb: "INBOX", op: "move", target: folder.ID}
		if err = db.QueryRow(`SELECT id,remote_uid FROM imap_op_queue WHERE message_id=? AND op_type='move'`, id).Scan(&op.id, &op.uid); err != nil {
			t.Fatal(err)
		}
		ops = append(ops, op)
	}
	if _, err = cli.Select("INBOX", nil).Wait(); err != nil {
		t.Fatal(err)
	}
	if _, err = cli.Move(buildCompactUIDSet([]imap.UID{1, 2}), folder.Path).Wait(); err != nil {
		t.Fatal(err)
	}
	// 忽略内存服务器给出的映射，模拟只确认 MOVE 成功的服务端。
	if err = bindMovedUIDs(db, "a", folder.Path, ops, 0, nil, nil, false); err != nil {
		t.Fatal(err)
	}
	checkCount(t, db, `SELECT COUNT(*) FROM imap_op_queue WHERE remote_uid=0 AND remote_mailbox='Orders'`, 2)
	added, err := syncSingleMailbox(cli, db, nil, nil, nil, acc, mailproto.DiscoveredMailbox{RemoteName: folder.Path, LocalFolder: folder.ID})
	if err != nil || len(added) != 0 {
		t.Fatal(added, err)
	}
	checkCount(t, db, `SELECT COUNT(*) FROM messages WHERE remote_uid>0 AND remote_mailbox_id='a:Orders'`, 2)
	checkCount(t, db, `SELECT COUNT(*) FROM imap_op_queue WHERE remote_uid>0 AND remote_mailbox='Orders'`, 2)
	FlushOpQueue(db, cli, "a")
	checkCount(t, db, `SELECT COUNT(*) FROM imap_op_queue`, 0)
}
