package clients

import (
	"encoding/binary"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf16"

	"howett.net/plist"
)

func TestAppleMailAccountMetadata(t *testing.T) {
	root := t.TempDir()
	put(t, root, "Mail/V10/MailData/Accounts.plist", "<plist version='1.0'><dict><key>MailAccounts</key><array>"+
		"<dict><key>UniqueID</key><string>box-a</string><key>EmailAddresses</key><array><string>A@example.test</string></array></dict>"+
		"<dict><key>AccountPath</key><string>/var/mail/box-b</string><key>UserName</key><string>b@example.test</string></dict>"+
		"<dict><key>AccountUUID</key><string>box-e</string><key>EmailAddresses</key><array><string>a@example.test</string><string>b@example.test</string></array></dict>"+
		"</array></dict></plist>")
	data, err := plist.Marshal(map[string]map[string]string{
		"BOX-B": {"AccountURL": "imap://other%40example.test@imap.example.test/"},
		"box-c": {"AccountURL": "imap://c%2Balias%40example.test@imap.example.test/"},
		"box-d": {"AccountURL": "imap://local@imap.example.test/"},
	}, plist.BinaryFormat)
	if err != nil {
		t.Fatal(err)
	}
	put(t, root, "Mail/V10/MailData/Signatures/AccountsMap.plist", string(data))
	expect := map[string]string{"box-a": "a@example.test", "box-b": "", "box-c": "c+alias@example.test", "box-d": "", "box-e": ""}
	for box := range expect {
		put(t, root, "Mail/V10/"+box+"/Inbox.mbox/Messages/1.emlx", "sample")
	}
	cat, err := Scan(t.Context(), []Root{{Path: root}})
	if err != nil || len(cat.Preview.Sources) != len(expect) {
		t.Fatal(err, cat.Preview)
	}
	for _, src := range cat.Preview.Sources {
		if src.Client != apple || src.Email != expect[filepath.Base(src.Path)] || cat.Files[src.ID][0].SubdirName != "Inbox" {
			t.Fatal(src)
		}
	}
}

func TestWindowsLiveAccountUTF16(t *testing.T) {
	root := t.TempDir()
	xml := "<?xml version='1.0' encoding='utf-16'?><Account><SMTP_Email_Address>Me@example.test</SMTP_Email_Address></Account>"
	data := []byte{255, 254}
	for _, v := range utf16.Encode([]rune(xml)) {
		data = binary.LittleEndian.AppendUint16(data, v)
	}
	put(t, root, "账户/one.oeaccount", string(data))
	put(t, root, "账户/Inbox/mail.eml", "test")
	cat, err := Scan(t.Context(), []Root{{Path: root}})
	if err != nil || len(cat.Preview.Sources) != 1 || cat.Preview.Sources[0].Email != "me@example.test" {
		t.Fatal(err, cat.Preview)
	}
}

func TestProfilesAndIdenticalArchiveNames(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "Thunderbird")
	for _, profile := range []string{"alpha", "beta"} {
		put(t, dir, profile+"/prefs.js", "empty")
		put(t, dir, profile+"/Mail/Local Folders/Inbox", "From - Sun Dec 27 10:14:00 2026\nSubject: Hi\n\nbody")
	}
	put(t, dir, "profiles.ini", "[General]\nPath=bogus\n[Profile0]\nPath=alpha\n[Profile1]\nPath="+filepath.Join(dir, "beta")+"\n[Profile2]\nPath=../outside")
	put(t, root, "outside/prefs.js", "sample")
	put(t, root, "outside/Mail/Inbox", "sample")
	profiles := profileRoots([]Root{{filepath.Join(dir, "Profiles"), thunderbird}})
	if len(profiles) != 2 {
		t.Fatal(profiles)
	}
	cat, err := Scan(t.Context(), profiles)
	if err != nil || len(cat.Preview.Sources) != 2 {
		t.Fatal(err, cat.Preview)
	}
	a, b := cat.Preview.Sources[0], cat.Preview.Sources[1]
	if a.Name == b.Name || a.ArchiveID == b.ArchiveID || !strings.Contains(a.Name, "alpha") || !strings.Contains(b.Name, "beta") {
		t.Fatal("同名配置混合", a, b)
	}
}

func TestRedirectedFoxmailAccounts(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	install := filepath.Join(root, "Foxmail 7.2")
	other := filepath.Join(root, "邮件备份", "second@example.test")
	put(t, install, "Storage/first@example.test/Mails/0/1/1", "test")
	put(t, other, "Mime/2.eml", "test")
	put(t, root, "skip@example.test/Mails/1", "test")
	put(t, root, "unrelated@example.test/other/1.eml", "test")
	list := "Storage\\first@example.test\\\r\n" + other + "\r\n..\\skip@example.test\\\r\n" + filepath.Join(root, "unrelated@example.test") + "\r\n"
	put(t, install, "FMStorage.list", list)
	initial := []Root{{filepath.Join(install, "Storage"), foxmail}}
	extra := foxmailRoots(initial)
	if len(extra) != 2 {
		t.Fatal(extra)
	}
	cat, err := Scan(t.Context(), append(initial, extra...))
	if err != nil || len(cat.Preview.Sources) != 2 {
		t.Fatal(err, cat.Preview)
	}
	for _, src := range cat.Preview.Sources {
		if src.Client != foxmail || src.Format != "MIME" || src.TotalFiles != 1 || src.Email != "first@example.test" && src.Email != "second@example.test" {
			t.Fatal(src)
		}
	}
}
