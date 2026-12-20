package syncer

import (
	"io"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"

	"omnimail/internal/accounts"
	"omnimail/internal/mailfolders"
	"omnimail/internal/mailproto"
	"omnimail/internal/profilemgr"
	"omnimail/internal/storage"
)

func TestJunkFolderDiscoveryAndCachedMail(t *testing.T) {
	db := unreadFixture(t, 1)
	cli := folderServer(t, true)
	for _, name := range []string{"垃圾箱", "已删除", "客户/垃圾箱"} {
		if err := cli.Create(name, nil).Wait(); err != nil {
			t.Fatal(err)
		}
	}
	old := []mailproto.DiscoveredMailbox{{RemoteName: "垃圾箱", LocalFolder: "custom", Delimiter: "/"}}
	if err := mailfolders.Reconcile(t.Context(), db, "a", old, time.Now()); err != nil {
		t.Fatal(err)
	}
	mustHistoryExec(t, db, "UPDATE messages SET remote_mailbox_id='a:垃圾箱',folder=? WHERE id='1'", old[0].LocalFolder)
	bus, deltas := recordMailDeltas()
	w := SyncWorker{accountID: "a", sess: &profilemgr.Session{DB: db}, bus: bus}
	boxes, err := w.resolveCycleMailboxes(t.Context(), cli, triggerModeFull)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = w.resolveCycleMailboxes(t.Context(), cli, triggerModeFull); err != nil {
		t.Fatal(err)
	}
	if len(*deltas) != 1 || len((*deltas)[0].UpdatedIDs) != 1 || (*deltas)[0].FolderCounts["spam"] != 1 {
		t.Fatalf("缓存迁移应刷新一次垃圾邮件未读数 %v", *deltas)
	}
	for _, box := range boxes {
		if box.RemoteName == "垃圾箱" && box.LocalFolder != "spam" {
			t.Errorf("垃圾箱被识别为 %s", box.LocalFolder)
		}
		if box.RemoteName == "客户/垃圾箱" && !mailfolders.IsCustom(box.LocalFolder) {
			t.Error("客户子目录被识别为系统目录")
		}
	}
	checkCount(t, db, "SELECT count(*) FROM messages WHERE folder='spam' AND remote_mailbox_id='a:垃圾箱'", 1)
}

func TestJunkMoveLostReply(t *testing.T) {
	for _, order := range []string{"empty", "source-first", "target-first", "retry-first"} {
		t.Run(order, func(t *testing.T) { testJunkMoveLostReply(t, order) })
	}
}

func testJunkMoveLostReply(t *testing.T, order string) {
	db := unreadFixture(t, 0)
	blobs := storage.NewBlobStore(t.TempDir())
	cli := folderServer(t, true)
	if err := cli.Create("Junk", nil).Wait(); err != nil {
		t.Fatal(err)
	}
	f, err := createIMAPFolder(t.Context(), db, cli, "a", "", "Orders")
	if err != nil {
		t.Fatal(err)
	}
	move := func(from, to string, uid imap.UID) {
		t.Helper()
		if _, err := cli.Select(from, nil).Wait(); err != nil {
			t.Fatal(err)
		}
		if _, err := cli.Move(imap.UIDSetNum(uid), to).Wait(); err != nil {
			t.Fatal(err)
		}
	}
	sync := func(path, folder string) []string {
		t.Helper()
		ids, err := syncSingleMailbox(cli, db, blobs, nil, nil, accounts.EmailAccountDTO{ID: "a"}, mailproto.DiscoveredMailbox{RemoteName: path, LocalFolder: folder})
		if err != nil {
			t.Fatal(err)
		}
		return ids
	}
	move("INBOX", "Junk", 1)
	want := 1
	if order != "empty" {
		move("INBOX", "Junk", 2)
		want++
	}
	sync("Junk", "spam")
	var id string
	if err = db.QueryRow("SELECT id FROM messages WHERE remote_uid=1").Scan(&id); err != nil {
		t.Fatal(err)
	}
	ids := []string{id}
	sync(f.Path, f.ID)
	if _, err := MoveFolderLocalAndQueue(db, ids, f.ID); err != nil {
		t.Fatal(err)
	}
	// 服务器已经执行移动，连接在客户端处理确认前断开。
	move("Junk", f.Path, 1)
	if _, err = ToggleStarLocalAndQueue(db, ids, true); err != nil {
		t.Fatal(err)
	}
	if order == "target-first" {
		sync(f.Path, f.ID)
	}
	if order == "retry-first" {
		var op queuedOp
		if err := db.QueryRow("SELECT id FROM imap_op_queue WHERE op_type='move'").Scan(&op.id); err != nil {
			t.Fatal(err)
		}
		finishFlush(db, []queuedOp{op}, io.ErrUnexpectedEOF)
		FlushOpQueue(db, cli, "a")
	}
	sync("Junk", "spam")
	sync(f.Path, f.ID)
	checkCount(t, db, "SELECT count(*) FROM messages WHERE folder='spam'", want-1)
	checkCount(t, db, "SELECT count(*) FROM messages", want)
	var got string
	if err := db.QueryRow("SELECT id FROM messages WHERE remote_mailbox_id='a:Orders' AND remote_uid>0").Scan(&got); err != nil || got != ids[0] {
		t.Fatal("移动后未复用原始记录", err)
	}
	checkCount(t, db, "SELECT count(*) FROM imap_op_queue WHERE op_type='move'", 0)
	checkCount(t, db, "SELECT count(*) FROM imap_op_queue WHERE op_type='star' AND remote_mailbox='Orders' AND remote_uid=1", 1)
}

func TestJunkMoveRoundTrip(t *testing.T) {
	for _, src := range []mailproto.DiscoveredMailbox{
		{RemoteName: "Junk", LocalFolder: "spam"},
		{RemoteName: "Trash", LocalFolder: "trash"},
	} {
		for _, move := range []bool{true, false} {
			name := "UIDPLUS"
			if move {
				name = "MOVE"
			}
			t.Run(src.RemoteName+"/"+name, func(t *testing.T) {
				db := unreadFixture(t, 0)
				cli := folderServer(t, move)
				if err := cli.Create(src.RemoteName, nil).Wait(); err != nil {
					t.Fatal(err)
				}
				if _, err := cli.Select("INBOX", nil).Wait(); err != nil {
					t.Fatal(err)
				}
				if _, err := cli.Move(imap.UIDSetNum(1, 2), src.RemoteName).Wait(); err != nil {
					t.Fatal(err)
				}
				folder, err := createIMAPFolder(t.Context(), db, cli, "a", "", "Orders")
				if err != nil {
					t.Fatal(err)
				}
				dest := mailproto.DiscoveredMailbox{RemoteName: folder.Path, LocalFolder: folder.ID}
				syncBox := func(box mailproto.DiscoveredMailbox, want int) []string {
					t.Helper()
					ids, err := syncSingleMailbox(cli, db, nil, nil, nil, accounts.EmailAccountDTO{ID: "a"}, box)
					if err != nil || len(ids) != want {
						t.Fatalf("%s 新增 %d，期望 %d: %v", box.RemoteName, len(ids), want, err)
					}
					return ids
				}
				ids := syncBox(src, 2)
				syncBox(dest, 0)
				if _, err := MoveFolderLocalAndQueue(db, ids[:1], folder.ID); err != nil {
					t.Fatal(err)
				}
				checkCount(t, db, "SELECT COUNT(*) FROM messages WHERE folder IN ('trash','spam')", 1)
				FlushOpQueue(db, cli, "a")
				for _, box := range []mailproto.DiscoveredMailbox{dest, src} {
					syncBox(box, 0)
					if sel, err := cli.Select(box.RemoteName, nil).Wait(); err != nil || sel.NumMessages != 1 {
						t.Fatal(box.RemoteName, sel, err)
					}
				}
				checkCount(t, db, "SELECT COUNT(*) FROM messages WHERE folder IN ('trash','spam')", 1)
				checkCount(t, db, "SELECT COUNT(*) FROM messages WHERE folder LIKE 'imap:%' AND remote_mailbox_id='a:Orders'", 1)
				checkCount(t, db, "SELECT COUNT(*) FROM imap_op_queue", 0)
			})
		}
	}
}
