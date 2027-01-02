package mailimport

import (
	"testing"

	"omnimail/internal/accounts"
	"omnimail/internal/mailimport/clients"
)

func TestReloadClientPreviewKeepsIdentity(t *testing.T) {
	sess, ids := clientSession(t)
	mgr := NewManager(nil)
	root := t.TempDir()
	roots := []clients.Root{{Path: root}}
	const config = "Windows Live Mail/Work/info.oeaccount"
	putClientFile(t, root, "Windows Live Mail/Work/Inbox/file.eml", "sample")
	putClientFile(t, root, config, "<Account><SMTP_Email_Address>one@example.test</SMTP_Email_Address></Account>")
	old, err := mgr.DiscoverClients(t.Context(), sess, "", roots)
	if err != nil {
		t.Fatal(err)
	}
	putClientFile(t, root, config, "<Account><SMTP_Email_Address>two@example.test</SMTP_Email_Address></Account>")
	mgr.releaseClientFiles(old.ID)
	fresh, err := clients.Scan(t.Context(), roots)
	if err != nil || len(old.Sources) != 1 || len(fresh.Preview.Sources) != 1 || fresh.Preview.Sources[0].ID == old.Sources[0].ID {
		t.Fatal(err, old, fresh)
	}
	for _, source := range []clients.Source{old.Sources[0], fresh.Preview.Sources[0]} {
		req := ClientRequest{old.ID, []ClientSelection{{SourceID: source.ID, AccountID: ids[0]}}}
		if _, err := mgr.StartClients(sess, req); err == nil || mgr.State().Status != StatusIdle {
			t.Fatal("重新扫描后将旧的映射应用到其他身份")
		}
	}
}

func TestArchiveRollsBackOnWriteFailure(t *testing.T) {
	sess, _ := clientSession(t)
	mgr := NewManager(nil)
	root := t.TempDir()
	raw := makeTestEML("<first@example.test>", "sender@example.test", "to@example.test", "test", "", "body")
	putClientFile(t, root, "test.eml", string(raw))
	if _, err := sess.DB.Exec(`CREATE TRIGGER fail_all BEFORE INSERT ON messages BEGIN SELECT RAISE(FAIL,'injected'); END`); err != nil {
		t.Fatal(err)
	}
	p, err := mgr.DiscoverClients(t.Context(), sess, "", []clients.Root{{Path: root}})
	if err != nil || len(p.Sources) != 1 {
		t.Fatal(err, p)
	}
	src := p.Sources[0]
	if _, err := mgr.StartClients(sess, ClientRequest{p.ID, []ClientSelection{{SourceID: src.ID, AccountID: src.ArchiveID}}}); err != nil {
		t.Fatal(err)
	}
	if result := waitForClientJob(t, mgr); result.FailedCount != 1 || result.ImportedCount != 0 {
		t.Fatal(result)
	}
	var count int
	if err := sess.DB.QueryRow("SELECT count(*) FROM accounts WHERE id=?", src.ArchiveID).Scan(&count); err != nil || count != 0 {
		t.Fatal("写入失败后残留空账户", err, count)
	}
}

func TestAutomaticRoutesUseCurrentAccounts(t *testing.T) {
	sess, ids := clientSession(t)
	mgr := NewManager(nil)
	root := t.TempDir()
	for _, name := range []string{"new", "one", "two", "unknown"} {
		raw := makeTestEML("<"+name+"@example.test>", "sender@example.test", "to@example.test", "test", "", "body")
		putClientFile(t, root, name+"@example.test/inbox.eml", string(raw))
	}
	p, err := mgr.DiscoverClients(t.Context(), sess, "", []clients.Root{{Path: root}})
	if err != nil || len(p.Sources) != 4 {
		t.Fatal(err, p)
	}
	added, err := accounts.CreateLocalArchive(sess.DB, nil, accounts.CreateLocalArchiveRequest{Name: "new", Email: "new@example.test"})
	if err != nil {
		t.Fatal(err)
	}
	req := ClientRequest{PreviewID: p.ID}
	var expected []string
	for _, src := range p.Sources {
		row := ClientSelection{SourceID: src.ID, AccountID: src.ArchiveID, Automatic: true}
		want := src.ArchiveID
		switch src.Email {
		case "new@example.test":
			want = added.ID
		case "one@example.test":
			row.Automatic = false
		case "two@example.test":
			row.AccountID = ids[0]
			if _, err := mgr.StartClients(sess, ClientRequest{p.ID, []ClientSelection{row}}); err == nil {
				t.Fatal("不匹配的自动分配目标应被拒绝")
			}
			row.AccountID, want = ids[1], ids[1]
		}
		expected = append(expected, want)
		req.Selections = append(req.Selections, row)
	}
	if _, err := mgr.StartClients(sess, req); err != nil {
		t.Fatal(err)
	}
	job := waitForClientJob(t, mgr)
	if job.ImportedCount != 4 || len(job.Sources) != 4 {
		t.Fatal(job)
	}
	for i, id := range expected {
		if job.Sources[i].AccountID != id {
			t.Fatal("邮箱接入后自动分配错误或覆盖了手动归档", job.Sources[i], id)
		}
	}
}
