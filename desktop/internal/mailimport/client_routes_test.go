package mailimport

import (
	"context"
	"os"
	"strings"
	"testing"

	"omnimail/internal/mailimport/clients"
	"omnimail/internal/syncer"
)

func TestAutomaticArchivesAreIsolatedAndReused(t *testing.T) {
	root := t.TempDir()
	raw := string(makeTestEML("<same@example.test>", "sender@example.test", "to@example.test", "test", "", "hello"))
	for _, name := range []string{"Foxmail/Storage/a@example.test/Inbox/one.eml", "Windows Live Mail/a@example.test/Inbox/one.eml", "b@example.test/mail.eml", "copy/unknown.eml", "more/unknown.eml"} {
		putClientFile(t, root, name, raw)
	}
	putClientFile(t, root, "corrupt/1.emlx", "-1\ninvalid")
	sess, _ := clientSession(t)
	mgr := NewManager(nil)
	var last string
	for i := range 2 {
		p, err := mgr.DiscoverClients(t.Context(), sess, last, []clients.Root{{Path: root}})
		if err != nil || len(p.Sources) != 6 {
			t.Fatal(p, err)
		}
		last = p.ID
		req := ClientRequest{PreviewID: p.ID}
		for _, src := range p.Sources {
			if !strings.HasPrefix(src.ArchiveID, "acc-import-") || src.ArchiveName == "" {
				t.Fatal(src)
			}
			req.Selections = append(req.Selections, ClientSelection{SourceID: src.ID, AccountID: src.ArchiveID})
		}
		if _, err := mgr.StartClients(sess, req); err != nil {
			t.Fatal(err)
		}
		res := waitForClientJob(t, mgr)
		if res.ImportedCount != 4-4*i || res.SkippedDuplicate != 1+4*i || res.FailedCount != 1 {
			t.Fatal(res)
		}
		var n int
		err = sess.DB.QueryRow(`SELECT count(*) FROM accounts WHERE protocol='local' AND id LIKE 'acc-import-%' AND email LIKE '%@omnimail.invalid' AND send_mode='receive-only'`).Scan(&n)
		if err != nil || n != 4 {
			t.Fatal("归档重复创建、邮箱地址被占用或空归档残留", n, err)
		}
	}
}

func TestClientFlagsAndOriginal(t *testing.T) {
	root := t.TempDir()
	raw := func(id string) string {
		return string(makeTestEML("<"+id+"@example.test>", "a@example.test", "b@example.test", "test", "", "body"))
	}
	const separator = "From - Sun Dec 27 10:10:00 2026\r\n"
	var mbox strings.Builder
	for _, flag := range []string{"0004", "0001", "0009", "0400", "0000\r\nX-Mozilla-Status2: 00200000"} {
		mbox.WriteString(separator + "X-Mozilla-Status: " + flag + "\r\n" + raw(strings.Fields(flag)[0]) + "\r\n")
	}
	mbox.WriteString(separator + "X-Mozilla-Status2: 00200000\r\n" + raw("removed2") + "\r\n")
	putClientFile(t, root, "Thunderbird/x/ImapMail/one@example.test/Inbox", mbox.String())
	putClientFile(t, root, "two@example.test/cur/11!2,FS", raw("seen"))
	putClientFile(t, root, "two@example.test/cur/12!2,T", raw("removed"))
	putClientFile(t, root, "two@example.test/new/13", raw("new"))
	sess, ids := clientSession(t)
	mgr := NewManager(nil)
	p, err := mgr.DiscoverClients(t.Context(), sess, "", []clients.Root{{Path: root}})
	if err != nil || len(p.Sources) != 2 {
		t.Fatal(p, err)
	}
	req := ClientRequest{PreviewID: p.ID}
	for _, src := range p.Sources {
		req.Selections = append(req.Selections, ClientSelection{SourceID: src.ID, AccountID: ids[0]})
	}
	if _, err = mgr.StartClients(sess, req); err != nil {
		t.Fatal(err)
	}
	res := waitForClientJob(t, mgr)
	if res.ImportedCount != 4 || res.ExcludedCount != 4 || res.FailedCount != 1 || res.ProcessedFiles != 4 {
		t.Fatal(res)
	}
	if len(res.Failures) != 1 || !strings.Contains(res.Failures[0].Reason, "Thunderbird") {
		t.Fatal("缺少客户端失败说明", res.Failures)
	}
	var unread, starred int
	err = sess.DB.QueryRow("SELECT sum(is_unread),sum(is_starred) FROM messages").Scan(&unread, &starred)
	if err != nil || unread != 2 || starred != 2 {
		t.Fatal(unread, starred, err)
	}
	var sha string
	err = sess.DB.QueryRow("SELECT raw_blob_sha256 FROM messages WHERE rfc_message_id='0004@example.test'").Scan(&sha)
	if err != nil {
		t.Fatal(err)
	}
	data, err := sess.Blobs.GetRawEML(sha)
	if err != nil || string(data) != strings.TrimRight("X-Mozilla-Status: 0004\r\n"+raw("0004"), "\r\n") {
		t.Fatal("MBOX 邮件原件不符")
	}
}

func TestRetryAfterRowFailureAndExpiredPreview(t *testing.T) {
	root := t.TempDir()
	sess, ids := clientSession(t)
	mgr := NewManager(nil)
	for _, name := range []string{"bad", "good"} {
		putClientFile(t, root, name+"/raw.eml", string(makeTestEML("<same@example.test>", "sender@example.test", "to@example.test", name, "", "body")))
	}
	_, err := sess.DB.Exec(`CREATE TRIGGER fail_first BEFORE INSERT ON messages WHEN NEW.subject='bad' BEGIN SELECT RAISE(FAIL,'injected'); END`)
	if err != nil {
		t.Fatal(err)
	}
	p, err := mgr.DiscoverClients(t.Context(), sess, "", []clients.Root{{Path: root}})
	if err != nil || len(p.Sources) != 2 {
		t.Fatal(err, p)
	}
	mgr.releaseClientFiles(p.ID)
	req := ClientRequest{p.ID, []ClientSelection{{SourceID: p.Sources[0].ID, AccountID: ids[0]}, {SourceID: p.Sources[1].ID, AccountID: ids[0]}}}
	if _, err = mgr.StartClients(sess, req); err != nil {
		t.Fatal(err)
	}
	res := waitForClientJob(t, mgr)
	mgr.releaseClientFiles(p.ID)
	if _, err := mgr.StartClients(sess, req); err == nil {
		t.Fatal("已消费的预览被重复使用")
	}
	if res.ImportedCount != 1 || res.FailedCount != 1 || res.SkippedDuplicate != 0 {
		t.Fatal(res)
	}
}

func TestClientJobKeepsPlanAcrossManualImport(t *testing.T) {
	sess, ids := clientSession(t)
	mgr := NewManager(nil)
	path := putClientFile(t, t.TempDir(), "one.eml", string(makeTestEML("<id@example.test>", "a@example.test", "b@example.test", "demo", "", "body")))
	preview, err := mgr.DiscoverClients(t.Context(), sess, "", []clients.Root{{Path: path}})
	if err != nil {
		t.Fatal(err)
	}
	mgr.OnSessionOpened(sess)
	job, err := mgr.Start(sess, "", ImportRequest{AccountID: ids[0], Paths: []string{path}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if res := waitForClientJob(t, mgr); res.ImportedCount != 1 {
		t.Fatal(res)
	}
	mgr.Reset()
	mgr.updateAndEmit(job)
	if mgr.State().Status != StatusIdle {
		t.Fatal("迟到的任务恢复了旧进度")
	}
	if _, err = mgr.StartClients(sess, ClientRequest{preview.ID, []ClientSelection{{SourceID: preview.Sources[0].ID, AccountID: ids[1]}}}); err != nil {
		t.Fatal(err)
	}
	if res := waitForClientJob(t, mgr); res.ImportedCount != 1 {
		t.Fatal(res)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err = mgr.DiscoverClients(ctx, sess, "", []clients.Root{{Path: os.TempDir()}}); err == nil {
		t.Fatal("已取消的扫描继续执行")
	}
}

func TestFirstSyncDuringClientImport(t *testing.T) {
	sess, ids := clientSession(t)
	index, err := loadDedupIndex(t.Context(), sess.DB, ids[0], true)
	if err != nil {
		t.Fatal(err)
	}
	deps := RunDeps{DB: sess.DB, Blobs: sess.Blobs, previous: &accountIndex{ids[0], index}}
	root := t.TempDir()
	for i, name := range []string{"local", "server", "different"} {
		raw := makeTestEML("<"+name+"@example.test>", "from@example.test", "one@example.test", name, "", "message")
		if i > 0 {
			if _, _, err := syncer.IngestMessage(sess.DB, sess.Blobs, nil, syncer.IngestInput{AccountID: ids[i-1], RemoteMailboxID: "inbox", RemoteUID: uint32(i), Folder: "inbox", RawBytes: raw}); err != nil {
				t.Fatal(err)
			}
		}
		putClientFile(t, root, name+".eml", string(raw))
	}
	result := RunImport(t.Context(), "batch", ImportRequest{AccountID: ids[0], Paths: []string{root}, SkipDuplicates: true}, deps)
	if result.ImportedCount != 2 || result.SkippedDuplicate != 1 || result.FailedCount != 0 {
		t.Fatal("同步的同账户新邮件重复导入或其他账户邮件漏导", result)
	}
}
