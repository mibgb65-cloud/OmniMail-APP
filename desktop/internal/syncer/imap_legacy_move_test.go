package syncer

import (
	"io"
	"testing"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapserver"

	"omnimail/internal/accounts"
	"omnimail/internal/mailproto"
	"omnimail/internal/search"
	"omnimail/internal/storage"
)

// 内存服务器默认总是返回 COPYUID，基础协议只应返回命令结果。
type legacyCopySession struct{ imapserver.Session }

func (s legacyCopySession) Copy(set imap.NumSet, dest string) (*imap.CopyData, error) {
	_, err := s.Session.Copy(set, dest)
	return nil, err
}

func TestJunkMoveIMAP4rev1(t *testing.T) {
	db := unreadFixture(t, 0)
	cli := folderServerWithCaps(t, imap.CapSet{imap.CapIMAP4rev1: {}})
	if err := cli.Create("垃圾箱", nil).Wait(); err != nil {
		t.Fatal(err)
	}
	if _, err := cli.Select("INBOX", nil).Wait(); err != nil {
		t.Fatal(err)
	}
	if _, err := cli.Copy(imap.UIDSetNum(1, 2), "垃圾箱").Wait(); err != nil {
		t.Fatal(err)
	}
	folder, err := createIMAPFolder(t.Context(), db, cli, "a", "", "客户")
	if err != nil {
		t.Fatal(err)
	}
	junk := mailproto.DiscoveredMailbox{RemoteName: "垃圾箱", LocalFolder: "spam"}
	target := mailproto.DiscoveredMailbox{RemoteName: folder.Path, LocalFolder: folder.ID}
	sync := func(box mailproto.DiscoveredMailbox) []string {
		t.Helper()
		ids, err := syncSingleMailbox(cli, db, nil, nil, nil, accounts.EmailAccountDTO{ID: "a"}, box)
		if err != nil {
			t.Fatal(err)
		}
		return ids
	}
	if ids := sync(junk); len(ids) != 2 {
		t.Fatal(ids)
	}
	sync(target)
	if _, err = cli.Select(junk.RemoteName, nil).Wait(); err != nil {
		t.Fatal(err)
	}
	// 另一客户端已标记 UID 2 待删除，普通 EXPUNGE 会一并清除它。
	if err = cli.Store(imap.UIDSetNum(2), &imap.StoreFlags{Op: imap.StoreFlagsAdd, Flags: []imap.Flag{imap.FlagDeleted}}, nil).Close(); err != nil {
		t.Fatal(err)
	}
	var id string
	if err := db.QueryRow("SELECT id FROM messages WHERE folder='spam' AND remote_uid=1").Scan(&id); err != nil {
		t.Fatal(err)
	}
	if _, err := MoveFolderLocalAndQueue(db, []string{id}, folder.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := MarkReadLocalAndQueue(db, []string{id}, true); err != nil {
		t.Fatal(err)
	}
	FlushOpQueue(db, cli, "a")
	checkCount(t, db, "SELECT COUNT(*) FROM messages WHERE folder LIKE 'imap:%' AND remote_uid=0", 1)
	if _, err = ToggleStarLocalAndQueue(db, []string{id}, true); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		FlushOpQueue(db, cli, "a")
		sync(junk)
		sync(target)
	}
	checkCount(t, db, "SELECT COUNT(*) FROM messages WHERE folder='spam'", 0)
	checkCount(t, db, "SELECT COUNT(*) FROM messages WHERE folder LIKE 'imap:%' AND remote_uid>0 AND is_unread=0", 1)
	checkCount(t, db, "SELECT COUNT(*) FROM imap_op_queue", 0)
	for _, box := range []mailproto.DiscoveredMailbox{junk, target} {
		page, err := search.ListMessages(db, search.MailSearchQuery{Folder: box.LocalFolder, Tab: "starred"}, true)
		if err != nil || (box.LocalFolder == "spam" && len(page.Items) != 0) || (box.LocalFolder == folder.ID && len(page.Items) != 1) {
			t.Fatalf("%s 的星标筛选返回了 %d 封: %v", box.RemoteName, len(page.Items), err)
		}
	}
	if sel, err := cli.Select(folder.Path, nil).Wait(); err != nil || sel.NumMessages != 1 {
		t.Fatal("目标目录应只有一封", sel, err)
	}
	flags, err := cli.UIDSearch(&imap.SearchCriteria{Flag: []imap.Flag{imap.FlagSeen, imap.FlagFlagged}}, nil).Wait()
	if err != nil || len(flags.AllUIDs()) != 1 {
		t.Fatal("已读及星标应跟随新 UID", flags, err)
	}
	if sel, err := cli.Select(junk.RemoteName, nil).Wait(); err != nil || sel.NumMessages != 2 {
		t.Fatal("不能清空其他客户端的待删除邮件", sel, err)
	}
	deleted, err := cli.UIDSearch(&imap.SearchCriteria{Flag: []imap.Flag{imap.FlagDeleted}}, nil).Wait()
	if err != nil || len(deleted.AllUIDs()) != 2 {
		t.Fatal("应仅给移动的源 UID 补上删除标志", deleted, err)
	}
	mustHistoryExec(t, db, "UPDATE remote_mailboxes SET last_uid=0,oldest_uid=0,history_exhausted=0 WHERE local_folder='spam'")
	if ids := sync(junk); len(ids) != 0 {
		t.Fatal("重新同步不应读回标记删除的源邮件", ids)
	}
}

func TestJunkCopyCleanupRetry(t *testing.T) {
	db := unreadFixture(t, 0)
	cli := folderServerWithCaps(t, imap.CapSet{imap.CapIMAP4rev1: {}})
	f, err := createIMAPFolder(t.Context(), db, cli, "a", "", "Orders")
	if err != nil {
		t.Fatal(err)
	}
	ids, err := syncSingleMailbox(cli, db, nil, nil, nil, accounts.EmailAccountDTO{ID: "a"}, mailproto.DiscoveredMailbox{RemoteName: "INBOX", LocalFolder: "inbox"})
	if err != nil || len(ids) != 2 {
		t.Fatal(ids, err)
	}
	if _, err = MoveFolderLocalAndQueue(db, ids, f.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = cli.Select("INBOX", nil).Wait(); err != nil {
		t.Fatal(err)
	}
	var ops []queuedOp
	for _, id := range ids {
		op := queuedOp{mb: "INBOX", op: "move", target: f.ID}
		if err = db.QueryRow("SELECT id,remote_uid FROM imap_op_queue WHERE message_id=?", id).Scan(&op.id, &op.uid); err != nil {
			t.Fatal(err)
		}
		ops = append(ops, op)
	}
	if cleanup, err := moveUIDs(db, cli, "a", ops, imap.UIDSetNum(1, 2)); err != nil || !cleanup {
		t.Fatal(cleanup, err)
	}
	// 复制确认后、STORE 发出前断线，下一次写回应继续标记原 UID。
	finishFlush(db, ops, io.ErrUnexpectedEOF)
	FlushOpQueue(db, cli, "a")
	checkCount(t, db, "SELECT COUNT(*) FROM imap_op_queue", 0)
	if deleted, err := cli.UIDSearch(&imap.SearchCriteria{Flag: []imap.Flag{imap.FlagDeleted}}, nil).Wait(); err != nil || len(deleted.AllUIDs()) != 2 {
		t.Fatal("断线重试应完成源邮件标记", deleted, err)
	}
	if sel, err := cli.Select(f.Path, nil).Wait(); err != nil || sel.NumMessages != 2 {
		t.Fatal("断线重试不应重复复制", sel, err)
	}
}

func TestJunkMoveWithoutMessageID(t *testing.T) {
	db := unreadFixture(t, 0)
	blobs := storage.NewBlobStore(t.TempDir())
	cli := folderServerWithCaps(t, imap.CapSet{imap.CapIMAP4rev1: {}})
	if err := cli.Create("Junk", nil).Wait(); err != nil {
		t.Fatal(err)
	}
	raw := "From: sender@example.test\r\nSubject: sample\r\n\r\nno message id"
	cmd := cli.Append("Junk", int64(len(raw)), nil)
	if _, err := cmd.Write([]byte(raw)); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := cmd.Wait(); err != nil {
		t.Fatal(err)
	}
	folder, err := createIMAPFolder(t.Context(), db, cli, "a", "", "Orders")
	if err != nil {
		t.Fatal(err)
	}
	acc := accounts.EmailAccountDTO{ID: "a"}
	ids, err := syncSingleMailbox(cli, db, blobs, nil, nil, acc, mailproto.DiscoveredMailbox{RemoteName: "Junk", LocalFolder: "spam"})
	if err != nil || len(ids) != 1 {
		t.Fatal(ids, err)
	}
	if _, err := MoveFolderLocalAndQueue(db, ids, folder.ID); err != nil {
		t.Fatal(err)
	}
	FlushOpQueue(db, cli, "a")
	if _, err := ToggleStarLocalAndQueue(db, ids, true); err != nil {
		t.Fatal(err)
	}
	added, err := syncSingleMailbox(cli, db, blobs, nil, nil, acc, mailproto.DiscoveredMailbox{RemoteName: folder.Path, LocalFolder: folder.ID})
	if err != nil || len(added) != 0 {
		t.Fatal("无 Message-ID 的移动产生了重复副本", added, err)
	}
	checkCount(t, db, "SELECT COUNT(*) FROM messages WHERE remote_uid>0 AND remote_mailbox_id='a:Orders'", 1)
	checkCount(t, db, "SELECT COUNT(*) FROM imap_op_queue WHERE op_type='star' AND remote_mailbox='Orders' AND remote_uid>0", 1)
}
