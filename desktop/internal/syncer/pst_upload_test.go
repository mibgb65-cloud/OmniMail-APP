package syncer

import (
	"strings"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"
	"omnimail/internal/accounts"
	"omnimail/internal/mailfolders"
	"omnimail/internal/mailproto"
	"omnimail/internal/storage"
)

func TestPSTUploadAndRebind(t *testing.T) {
	db := unreadFixture(t, 2)
	cli := folderServer(t, true)
	blobs := storage.NewBlobStore(t.TempDir())
	root := "客户"
	child := root + "/合同"
	for _, path := range []string{root, child, root + "/空目录"} {
		if _, err := db.Exec(`INSERT INTO pst_folders(id,account_id,path,job_id) VALUES(?,'a',?,'one')`, mailfolders.ID("a", path), path); err != nil {
			t.Fatal(err)
		}
	}
	local := mailfolders.ID("a", child)
	stamp := time.Date(2012, 3, 4, 5, 6, 7, 0, time.UTC)
	for _, id := range []string{"1", "2"} {
		raw := []byte("Message-ID: <pst" + id + "@example.test>\r\nSubject: Sample\r\nFrom: Test <test@example.test>\r\n\r\nBody")
		sha, err := blobs.PutRawEML(raw)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = db.Exec(`UPDATE messages SET remote_mailbox_id='',remote_uid=0,rfc_message_id=?,folder=?,raw_blob_sha256=?,received_at=?,is_unread=? WHERE id=?`, "pst"+id+"@example.test", local, sha, stamp.UnixMilli(), id == "2", id); err != nil {
			t.Fatal(err)
		}
		if _, err = db.Exec(`INSERT INTO pst_messages(message_id,folder_id,job_id,fingerprint) VALUES(?,?,'one',?)`, id, local, id); err != nil {
			t.Fatal(err)
		}
	}
	run := func() PSTProgress {
		tr := pstTransfer{db: db, cli: cli, account: "a", blobs: blobs, job: "one", report: func(p PSTProgress) {
			if p.Failure != "" {
				t.Error(p.Failure)
			}
		}}
		scope, err := tr.folders(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		boxes, err := listIMAPFolders(t.Context(), cli)
		if err != nil {
			t.Fatal(err)
		}
		plan := tr.plan(scope, boxes)
		plan.expires = time.Now().Add(time.Minute)
		tr.approval, tr.create = &plan, true
		if err := tr.run(t.Context()); err != nil {
			t.Fatal(err)
		}
		return tr.progress
	}
	if p := run(); p.Uploaded != 2 || p.Folders != 3 {
		t.Fatal(p)
	}
	checkCount(t, db, `SELECT COUNT(*) FROM messages WHERE remote_uid>0 AND folder LIKE 'imap:%'`, 2)
	folders, err := mailfolders.List(db)
	if err != nil || len(folders) != 3 {
		t.Fatal(err, len(folders))
	}
	sel, err := cli.Select(child, nil).Wait()
	if err != nil || sel.NumMessages != 2 {
		t.Fatal(err)
	}
	batch, err := cli.Fetch(imap.SeqSetNum(1, 2), &imap.FetchOptions{Flags: true, InternalDate: true, UID: true}).Collect()
	if err != nil || len(batch) != 2 || !batch[0].InternalDate.Equal(stamp) || len(batch[0].Flags) != 1 || len(batch[1].Flags) != 0 {
		t.Fatal("未保留读取状态和原始日期", err)
	}
	// 模拟 APPEND 成功后本地未收到响应。重试与普通收信都应重新绑定原记录。
	reset := func(id string) {
		if _, err := db.Exec(`UPDATE messages SET remote_uid=0,remote_mailbox_id='',folder=? WHERE id=?`, local, id); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`UPDATE pst_messages SET pending_box=? WHERE message_id=?`, "a:"+child, id); err != nil {
			t.Fatal(err)
		}
	}
	reset("1")
	if p := run(); p.Uploaded != 0 || p.Existing != 1 {
		t.Fatal(p)
	}
	reset("2")
	ids, err := syncSingleMailbox(cli, db, blobs, nil, nil, accounts.EmailAccountDTO{ID: "a", Email: "test@example.test"}, mailproto.DiscoveredMailbox{RemoteName: child, LocalFolder: mailfolders.ID("a", child)})
	if err != nil || len(ids) != 0 {
		t.Fatal("重复收信", len(ids), err)
	}
	checkCount(t, db, `SELECT COUNT(*) FROM messages WHERE remote_uid>0`, 2)
	checkCount(t, db, `SELECT COUNT(*) FROM pst_messages WHERE pending_box<>''`, 0)
	if p := run(); p.Total != 0 {
		t.Fatal(p)
	}
	if sel, err = cli.Select(child, nil).Wait(); err != nil || sel.NumMessages != 2 {
		t.Fatal("重复上传", err)
	}
	if !strings.Contains(pstRemotePath(root+"/A.B", "."), ".A．B") || pstRemotePath(child, "") != "" {
		t.Fatal("服务器分隔符处理错误")
	}
}
