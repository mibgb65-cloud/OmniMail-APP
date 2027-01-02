package clients

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func put(t *testing.T, root, name, data string) string {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestThunderbirdProfiles(t *testing.T) {
	root := t.TempDir()
	profile := filepath.Join(root, "Thunderbird", "Profiles", "test.default")
	put(t, profile, "prefs.js", `user_pref("mail.server.server1.directory-rel", "[ProfD]ImapMail/imap.test");
user_pref("mail.server.server1.userName", "One@example.test");
user_pref("mail.server.server2.directory-rel", "[ProfD]ImapMail/imap.test-1");
user_pref("mail.server.server2.userName", "name");
user_pref("mail.account.account2.server", "server2");
user_pref("mail.account.account2.identities", "id2");
user_pref("mail.identity.id2.useremail", "two@example.test");
user_pref("mail.server.server3.directory-rel", "[ProfD]../elsewhere");
user_pref("mail.server.server3.userName", "ignored@example.test");`)
	const mbox = "From - Sun Dec 27 10:14:00 2026\r\nSubject: example\r\n\r\ntext\r\n"
	first := put(t, profile, "ImapMail/imap.test/INBOX", mbox)
	put(t, profile, "ImapMail/imap.test/INBOX.msf", mbox)
	put(t, profile, "ImapMail/imap.test/INBOX.sbd/2025.11", mbox)
	put(t, profile, "ImapMail/imap.test/log", "unrelated text")
	put(t, profile, "ImapMail/imap.test-1/Sent", mbox)
	put(t, profile, "Mail/Local Folders/Inbox", mbox)
	put(t, profile, "cache/unrelated.eml", mbox)
	put(t, root, "Thunderbird/Profiles/other/ImapMail/imap.test/INBOX", mbox)
	result, err := Scan(t.Context(), []Root{{Path: root}, {Path: profile}, {Path: first}})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Preview.Sources) != 4 {
		t.Fatalf("来源应按配置和服务器分组：%+v", result.Preview)
	}
	got := map[string]int{}
	for _, src := range result.Preview.Sources {
		if src.Client != thunderbird || src.Format != "MBOX" || src.TotalBytes != int64(src.TotalFiles*len(mbox)) {
			t.Fatalf("错误来源：%+v", src)
		}
		got[src.Email] += src.TotalFiles
		if src.Email == "one@example.test" && result.Files[src.ID][1].SubdirName != "INBOX/2025.11" {
			t.Fatalf("子目录未保留：%+v", result.Files[src.ID])
		}
	}
	if got["one@example.test"] != 2 || got["two@example.test"] != 1 || got[""] != 2 {
		t.Fatalf("账户映射错误：%v", got)
	}
}

func TestLocalLayouts(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{
		"Outlook Files/one@example.test.pst", "Outlook Files/one@example.test (2).pst", "Outlook Files/archive.ost",
		"Foxmail 7.2/Storage/two@example.test/export/1.EML", "Foxmail 7.2/Storage/two@example.test/Mails/1.box",
		"Mail/V10/A/Inbox.mbox/AA/Data/0/Messages/1.emlx", "Mail/V10/B/Inbox.mbox/Messages/2.emlx",
		"Mail/V10/A/Inbox.mbox/AA/Data/0/Messages/1.partial.emlx", "Mail/V10/A/Inbox.mbox/Attachments/file.eml",
		"Windows Live Mail/three@example.test/Inbox/1.eml", "Inbox.mbox/mbox",
		"four@example.test/cur/001!2,S", "four@example.test/new/002", "four@example.test/tmp/003.eml", "four@example.test/.Sent/cur/004!2,S",
	} {
		put(t, root, name, "data")
	}
	result, err := Scan(t.Context(), []Root{{Path: root}})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]int{}
	for _, src := range result.Preview.Sources {
		got[src.Client+"/"+src.Email] += src.TotalFiles
	}
	if len(result.Preview.Sources) != 9 || got["Outlook/"] != 1 || got["Outlook/one@example.test"] != 2 || got["Apple Mail/"] != 3 || got["Foxmail/two@example.test"] != 1 || got["Windows Live Mail/three@example.test"] != 1 || got["Maildir/four@example.test"] != 3 {
		t.Fatalf("识别错误：%v %+v", got, result.Preview)
	}
	for _, notice := range []string{"partial", "foxmail"} {
		if !slices.Contains(result.Preview.Notices, notice) {
			t.Errorf("缺少提示 %s", notice)
		}
	}
}

func TestPreviewBoundary(t *testing.T) {
	root := t.TempDir()
	path := put(t, root, "one.eml", "sample")
	other := put(t, t.TempDir(), "outside.eml", "test")
	_ = os.Symlink(other, filepath.Join(root, "link.eml"))
	_ = os.Symlink(filepath.Dir(other), filepath.Join(root, "link-dir"))
	result, err := Scan(t.Context(), []Root{{Path: root}})
	if err != nil || len(result.Preview.Sources) != 1 || result.Preview.Sources[0].TotalFiles != 1 {
		t.Fatalf("越界来源：%+v %v", result, err)
	}
	file := result.Files[result.Preview.Sources[0].ID][0]
	fh, err := file.Open()
	if err != nil {
		t.Fatal(err)
	}
	fh.Close()
	if err := os.WriteFile(path, []byte("new"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := file.Open(); !errors.Is(err, errChanged) {
		t.Errorf("变更的文件应拒绝：%v", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Scan(ctx, []Root{{Path: root}}); !errors.Is(err, context.Canceled) {
		t.Error(err)
	}
}

func TestRecognizeMovedStore(t *testing.T) {
	root := t.TempDir()
	put(t, root, "Storage/one@example.test/Mails/0/1/32", "private")
	put(t, root, "Storage/one@example.test/Account.rec0", "ignored")
	put(t, root, "Storage/one@example.test/Mime/1/0/1.eml", "cache")
	put(t, root, "Storage/one@example.test/Attachments/file.eml", "ignored")
	put(t, root, "Storage/one@example.test/export/message.eml", "sample")
	put(t, root, "backup/name.oeaccount", `<InternetAccount><SMTP_Email_Address type="SZ">Two@example.test</SMTP_Email_Address></InternetAccount>`)
	put(t, root, "backup/Inbox/a.eml", "sample")
	result, err := Scan(t.Context(), []Root{{Path: root}})
	if err != nil || len(result.Preview.Sources) != 2 {
		t.Fatalf("%v %+v", err, result.Preview)
	}
	for _, source := range result.Preview.Sources {
		if source.TotalFiles != map[string]int{foxmail: 3, live: 1}[source.Client] || source.Email == "" || map[string]string{foxmail: "one@example.test", live: "two@example.test"}[source.Client] != source.Email {
			t.Fatalf("客户端或账户错误 %+v", source)
		}
	}
}

func TestDefaultRootsStayInClientDirectories(t *testing.T) {
	root := t.TempDir()
	for _, platform := range []string{"windows", "linux", "darwin"} {
		roots := defaultRoots(platform, root, func(string) string { return root })
		if len(roots) == 0 {
			t.Fatal(platform)
		}
		for _, r := range roots {
			if r.Client == "" || r.Path == root || r.Path == "" || strings.HasSuffix(r.Path, "Documents") {
				t.Fatalf("目录范围过大：%v", r)
			}
		}
	}
}
