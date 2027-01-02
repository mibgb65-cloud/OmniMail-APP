package syncer

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/emersion/go-imap/v2"
	"omnimail/internal/mailproto"
	"omnimail/internal/storage"
)

func TestImportUploadCopyKeepsBodyAndOneIdentifier(t *testing.T) {
	id := importedRFC(strings.Repeat("a", 64))
	body := "Subject: 内文\r\nMessage-ID: <body@example.test>\r\n"
	for _, header := range []string{"", "Message-Id: <bad@odd@example.test>\r\n", "mEsSaGe-Id:\r\n <test@a@b>\r\nMessage-ID: invalid\r\n"} {
		original := "Subject: 测试\r\n" + header + "From: sender@example.test\r\n\r\n" + body
		raw := []byte(original)
		uploaded := importUploadCopy(raw, id)
		got := mailproto.ExtractRawHeaderValues(mailproto.ExtractRawHeaderBlock(uploaded), "Message-ID")
		if string(raw) != original || !slices.Equal(got, []string{"<" + id + ">"}) || !bytes.HasSuffix(uploaded, []byte("\r\n\r\n"+body)) {
			t.Fatal("修改了本机原件或正文，或新增了重复的邮件编号")
		}
		if !bytes.Equal(importUploadCopy(uploaded, id), uploaded) {
			t.Fatal("重复处理改变了邮件")
		}
	}
}

func TestReceiveMatchesOnlySameImportedMessage(t *testing.T) {
	for _, test := range []struct {
		name, folder, remote, localBody string
		reuse                           bool
	}{
		{"收件箱相同原件", "inbox", "inbox", "Sample", true},
		{"已发送相同原件", "sent", "sent", "Sample", true},
		{"已发送编号相同正文有别", "sent", "sent", "Other", false},
		{"不同目录", "archive", "inbox", "Sample", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			db := unreadFixture(t, 1)
			blobs := storage.NewBlobStore(t.TempDir())
			header := "From: send@example.test\r\nMessage-ID: <one@example.test>\r\nSubject: Test\r\n\r\n"
			sha, err := blobs.PutRawEML([]byte(header + test.localBody))
			if err != nil {
				t.Fatal(err)
			}
			if _, err = db.Exec(`UPDATE messages SET remote_uid=0,remote_mailbox_id='',folder=?,rfc_message_id='one@example.test',raw_blob_sha256=? WHERE id='1'`, test.folder, sha); err != nil {
				t.Fatal(err)
			}
			if _, err = db.Exec(`INSERT INTO pst_messages(message_id,folder_id,fingerprint,job_id,kind) VALUES('1','inbox','test','job','mail')`); err != nil {
				t.Fatal(err)
			}
			if _, err = db.Exec(`INSERT INTO remote_mailboxes(id,account_id,local_folder,remote_name,uid_validity,updated_at) VALUES('a:Mailbox','a',?,'Mailbox',3,1)`, test.remote); err != nil {
				t.Fatal(err)
			}
			var updated string
			in := IngestInput{AccountID: "a", RemoteMailboxID: "a:Mailbox", RemoteUID: 19, Folder: test.remote, RawBytes: []byte(header + "Sample"), onUpdated: func(id string) { updated = id }}
			id, created, err := IngestMessage(db, blobs, nil, in)
			if err != nil || created == test.reuse || (id == "1") != test.reuse || (updated == "1") != test.reuse {
				t.Fatal(id, created, updated, err)
			}
			if again, created, err := IngestMessage(db, blobs, nil, in); err != nil || id != again || created {
				t.Fatal("二次收信重复写入", err)
			}
			checkCount(t, db, `SELECT count(*) FROM messages WHERE remote_uid=19 AND remote_mailbox_id='a:Mailbox'`, 1)
		})
	}
}

func TestImportSyncContinuesAfterUnavailableCopy(t *testing.T) {
	db := unreadFixture(t, 4)
	cli := folderServer(t, true)
	blobs := storage.NewBlobStore(t.TempDir())
	raw := []byte("From: send@example.test\r\nSubject: Historical\r\nMessage-ID: <invalid@odd@example.test>\r\n\r\nImported")
	sha, err := blobs.PutRawEML(raw)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`UPDATE messages SET remote_uid=0,remote_mailbox_id='',raw_blob_sha256=? WHERE id<>'1'`, sha); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec(`UPDATE messages SET rfc_message_id='one@example.test' WHERE id IN ('1','2');
 UPDATE messages SET raw_blob_sha256='absent' WHERE id='3';
 INSERT INTO pst_messages(message_id,folder_id,fingerprint,job_id,kind) SELECT id,folder,id,'job','mail' FROM messages WHERE id<>'1'`); err != nil {
		t.Fatal(err)
	}
	failures := 0
	tr := pstTransfer{db: db, cli: cli, account: "a", blobs: blobs, job: "job", allKinds: true, report: func(p PSTProgress) {
		if p.Failure != "" {
			failures++
		}
	}}
	if err = tr.run(t.Context()); err != nil || tr.progress.Uploaded != 1 || failures != 2 {
		t.Fatal(err, tr.progress, failures)
	}
	checkCount(t, db, `SELECT count(*) FROM messages WHERE id='4' AND remote_uid>0 AND rfc_message_id LIKE 'local.%'`, 1)
	checkCount(t, db, `SELECT count(*) FROM messages WHERE id IN ('2','3') AND remote_uid=0`, 2)
	checkCount(t, db, `SELECT count(*) FROM pst_messages WHERE pending_box<>''`, 0)
	if _, err = db.Exec(`UPDATE messages SET remote_uid=0,remote_mailbox_id='' WHERE id='4';UPDATE pst_messages SET pending_box='a:INBOX' WHERE message_id='4'`); err != nil {
		t.Fatal(err)
	}
	tr.progress = PSTProgress{}
	if err = tr.run(t.Context()); err != nil || tr.progress.Uploaded != 0 || tr.progress.Existing != 1 {
		t.Fatal("编号修复后重复上传", err, tr.progress)
	}
	status, err := cli.Status("INBOX", &imap.StatusOptions{NumMessages: true}).Wait()
	if err != nil || *status.NumMessages != 3 {
		t.Fatal(err, status)
	}
}

func TestPendingImportTracksNewFlagsAndSkipsSnoozed(t *testing.T) {
	db := unreadFixture(t, 2)
	ctx := t.Context()
	if _, err := db.Exec(`UPDATE messages SET remote_uid=0, remote_mailbox_id='',raw_blob_sha256=id,is_unread=1,rfc_message_id=id || '@example.test';
 INSERT INTO pst_messages(message_id,folder_id,job_id,fingerprint,kind) SELECT id,folder,'job',id,'mail' FROM messages;
 INSERT INTO remote_mailboxes(id,account_id,local_folder,remote_name,uid_validity,updated_at) VALUES('a:INBOX','a','inbox','INBOX',5,1)`); err != nil {
		t.Fatal(err)
	}
	if err := SnoozeLocal(db, []string{"2"}, 12345); err != nil {
		t.Fatal(err)
	}
	tr := pstTransfer{db: db, account: "a", job: "job", allKinds: true}
	folders, err := tr.folders(ctx)
	if err != nil || len(folders) != 1 || len(folders[0].messages) != 1 || folders[0].messages[0].id != "1" {
		t.Fatal("稍后处理的邮件影响了其他邮件", err)
	}
	f := *folders[0]
	f.cloud, f.remote = "inbox", "INBOX"
	mail := f.messages[0]
	ids := []string{mail.id}
	if err = tr.markPending(ctx, f, mail); err != nil {
		t.Fatal(err)
	}
	if err = SnoozeLocal(db, ids, 12345); err == nil {
		t.Fatal("同步结果待确认时移走了邮件")
	}
	if _, err = MarkReadLocalAndQueue(db, ids, true); err != nil {
		t.Fatal(err)
	}
	if _, err = ToggleStarLocalAndQueue(db, ids, true); err != nil {
		t.Fatal(err)
	}
	checkCount(t, db, `SELECT count(*) FROM imap_op_queue`, 0)
	if err = tr.bind(ctx, mail, f, 9, 5, false); err != nil {
		t.Fatal(err)
	}
	checkCount(t, db, `SELECT count(*) FROM imap_op_queue WHERE message_id='1' AND remote_uid=9 AND op_type IN ('star','mark_read')`, 2)
	if err = SnoozeLocal(db, []string{"2"}, 0); err != nil {
		t.Fatal(err)
	}
	folders, err = tr.folders(ctx)
	if err != nil || len(folders) != 1 || len(folders[0].messages) != 1 || folders[0].messages[0].id != "2" {
		t.Fatal("恢复邮件后没有重新加入同步范围", err)
	}
}
