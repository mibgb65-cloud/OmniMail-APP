package mailimport

import (
	"encoding/binary"
	"path/filepath"
	"testing"
	"time"

	"omnimail/internal/mailfolders"
	"omnimail/internal/mailproto"
	"omnimail/internal/syncer"
)

func foxWithBox(t *testing.T, root, name string) {
	t.Helper()
	base := foxFixture(t, root, name)
	put := func(path, contents string) { putClientFile(t, base, path, contents) }
	put("Boxes/all.box", boxFile(32, 33, 34, 35))
	put("Boxes/sent.box", boxFile())
	var boxes, uids [][]uint32
	for i := uint32(32); i <= 35; i++ {
		boxes = append(boxes, []uint32{i, 20})
		uids = append(uids, []uint32{i, 100 + i})
	}
	put("Boxes/mId_bId.map", kvFile(1, boxes...))
	put("sync/1/mid_bid.map", kvFile(1, boxes...))
	put("sync/1/imapuid.map", kvFile(1, uids...))
	put("sync/1/box_sync.map", kvFile(2, []uint32{20, 128, 106}))
	buf := make([]byte, 256)
	copy(buf, "RECF")
	copy(buf[128:], []byte{0xf4, 0xea, 7, 106})
	copy(buf[140+87:], "UIDValidity")
	binary.LittleEndian.PutUint32(buf[140+102:], 12)
	put("sync/1/box_sync.rec0", string(buf))
}

func TestMatchFoxFoldersByUIDAndMessage(t *testing.T) {
	for _, tc := range []struct {
		label, owner, box, want string
		validity, lastUID       int
	}{
		{"一致", "one", "a", "客户/订单", 12, 134},
		{"分批导入", "one", "a", "客户/订单", 12, 134},
		{"无目录版本", "one", "a", "客户/订单", 0, 134},
		{"其他邮箱", "two", "a", "inbox", 12, 134},
		{"版本变化", "one", "a", "inbox", 13, 134},
		{"归属冲突", "one", "b", "inbox", 12, 134},
		{"证据不足", "one", "a", "inbox", 12, 777},
	} {
		t.Run(tc.label, func(t *testing.T) {
			sess, _ := clientSession(t)
			root := t.TempDir()
			foxWithBox(t, root, "one")
			split := tc.label == "分批导入"
			if split {
				first := runAutomatic(t, sess, NewManager(nil), root)
				var id string
				err := sess.DB.QueryRow(`SELECT id FROM messages WHERE folder='inbox' AND rfc_message_id='shared@example.test'`).Scan(&id)
				if err != nil || first.ImportedCount != 3 {
					t.Fatal("单独导入 Foxmail 失败", err, first.ImportedCount)
				}
				if _, err = syncer.MoveFolderLocalAndQueue(sess.DB, []string{id}, "archive"); err != nil {
					t.Fatal(err)
				}
			}
			base := filepath.Join(root, "MailMasterData", tc.owner+"@example.test_1")
			putClientFile(t, base, "parts/ignore", "none")
			meta := openCache(t, base, "mail.db", `CREATE TABLE MailMeta(LocalId INTEGER PRIMARY KEY,OrigDate,ReceivedDate,Subject,Froms,Sender,Tos,Ccs,MessageId,Mailbox,Unread,Starred,Deleted,HasAttachments,RemoteId);
 CREATE TABLE Mailbox(Id,DisplayName,Parent,Type,UidValid);
 INSERT INTO Mailbox VALUES ('a','订单','p',20,0),('b','收件箱','',1,0),('p','客户','',20,0);`)
			if _, err := meta.Exec(`UPDATE Mailbox SET UidValid=?`, tc.validity); err != nil {
				t.Fatal(err)
			}
			for i, mid := range []string{"shared", "missing", "other"} {
				uid, path := 132+i, "a"
				if i == 2 {
					uid, path = tc.lastUID, tc.box
				}
				if _, err := meta.Exec(`INSERT INTO MailMeta VALUES(?,1,0,'test','','','','',?,?,0,0,0,0,?)`, i+1, mid+"@example.test", path, uid); err != nil {
					t.Fatal(err)
				}
			}
			openCache(t, base, "content.db", `CREATE TABLE MailContent(LocalId INTEGER PRIMARY KEY,MailId,ContentType,OrigBody,CompressType)`)
			j := runAutomatic(t, sess, NewManager(nil), root)
			var got string
			err := sess.DB.QueryRow(`SELECT coalesce(f.path,m.folder) FROM messages m LEFT JOIN pst_folders f ON f.id=m.folder WHERE rfc_message_id='deleted@example.test'`).Scan(&got)
			if err != nil || got != tc.want || j.FailedCount != 0 {
				t.Fatal(got, tc.want, err, j)
			}
			if split {
				var kept int
				err = sess.DB.QueryRow(`SELECT count(*) FROM messages WHERE folder='archive' AND rfc_message_id='shared@example.test'`).Scan(&kept)
				if err != nil || kept != 1 || j.ImportedCount != 0 || j.UpdatedCount != 1 {
					t.Fatal("位置恢复错误", err, kept, j.ImportedCount, j.UpdatedCount)
				}
				again := runAutomatic(t, sess, NewManager(nil), root)
				if again.ImportedCount != 0 || again.UpdatedCount != 0 {
					t.Fatal("重复整理", again)
				}
			}
		})
	}
}

func TestExistingIMAPFolderIdentifiesFoxDirectory(t *testing.T) {
	sess, _ := imapImportSession(t)
	boxes := []mailproto.DiscoveredMailbox{{RemoteName: "客户.订单", LocalFolder: "custom", Delimiter: "."}}
	if err := mailfolders.Reconcile(t.Context(), sess.DB, "a", boxes, time.Now()); err != nil {
		t.Fatal(err)
	}
	if _, err := sess.DB.Exec(`UPDATE remote_mailboxes SET uid_validity=12;
 INSERT INTO threads(id,account_id,subject,last_msg_at) VALUES('thread','a','test',1);`); err != nil {
		t.Fatal(err)
	}
	for i, mid := range []string{"shared", "missing", "other"} {
		if _, err := sess.DB.Exec(`INSERT INTO messages(id,account_id,thread_id,remote_mailbox_id,remote_uid,rfc_message_id,folder,sent_at,received_at)
 VALUES(?,'a','thread','a:客户.订单',?,?,?,1,1)`, mid, 132+i, mid+"@example.test", boxes[0].LocalFolder); err != nil {
			t.Fatal(err)
		}
	}
	root := t.TempDir()
	foxWithBox(t, root, "test")
	job := runAutomatic(t, sess, NewManager(nil), root)
	var n int
	err := sess.DB.QueryRow(`SELECT count(*) FROM messages WHERE folder=?`, boxes[0].LocalFolder).Scan(&n)
	if err != nil || n != 4 || job.ImportedCount != 1 || job.FailedCount != 0 {
		t.Fatal(err, n, job)
	}
}

func TestMissingBodyPathRequiresSameOwner(t *testing.T) {
	hints := missingCopies{owner: "first@example.test", source: make(map[string]missingCopy)}
	hints.remember("one@example.test", "客户/合同", false)
	for _, tc := range []struct{ owner, path string }{
		{"first@example.test", "客户/合同"}, {"second@example.test", ""}, {"", ""},
	} {
		hints.owner = tc.owner
		if got := hints.folder("<one@example.test>"); got != tc.path {
			t.Fatal(tc, got)
		}
	}
}
