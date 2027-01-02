package mailimport

import (
	"os"
	"strings"
	"testing"
)

func TestFoxmailEncryptedCacheImport(t *testing.T) {
	sess, ids := clientSession(t)
	mgr := NewManager(nil)
	root := t.TempDir()
	base := foxFixture(t, root, "one")
	first, second := foxOriginal(false), foxOriginal(true)
	material := []byte("0123456789abcdef")
	putClientFile(t, base, "Mails/0/1/32", string(foxTestCache([]byte(first), material)))
	putClientFile(t, base, "Mails/1/1/33", string(foxTestCache([]byte(second), material)))

	legacy := runAutomatic(t, sess, mgr, root)
	if legacy.ImportedCount != 2 || legacy.TextOnlyCount != 1 || legacy.MissingBodyCount != 1 || legacy.UnavailableCount != 1 || legacy.FailedCount != 0 {
		t.Fatalf("缺少密钥时应回退文字索引 %+v", legacy)
	}
	putClientFile(t, base, "Mails/Index.key", string(material))
	upgraded := runAutomatic(t, sess, mgr, root)
	if upgraded.UpdatedCount != 1 || upgraded.ImportedCount != 1 || upgraded.MissingBodyCount+upgraded.IncompleteCount+upgraded.TextOnlyCount+upgraded.FailedCount != 0 || upgraded.UnavailableCount != 1 {
		t.Fatalf("加密原件未补齐旧记录 %+v", upgraded)
	}
	for i, tc := range []struct{ rfc, raw, part, html string }{
		{"shared@example.test", first, "PDF data", ""},
		{"missing@example.test", second, "Picture", "omnimail-cid"},
	} {
		var sha, local, html string
		err := sess.DB.QueryRow(`SELECT m.raw_blob_sha256,a.local_path,coalesce(m.body_html_sanitized,'')
 FROM messages m JOIN pst_messages p ON p.message_id=m.id JOIN attachments a ON a.message_id=m.id
 WHERE m.account_id=? AND m.rfc_message_id=? AND NOT p.text_only AND NOT p.incomplete AND a.status='ready' AND a.is_inline=?`,
			ids[0], tc.rfc, i == 1).Scan(&sha, &local, &html)
		if err != nil {
			t.Fatal(err)
		}
		got, err := sess.Blobs.GetRawEML(sha)
		if err != nil || string(got) != tc.raw {
			t.Fatal("保存原件错误", i, err)
		}
		data, err := os.ReadFile(local)
		if err != nil || string(data) != tc.part || tc.html != "" && !strings.Contains(html, tc.html) {
			t.Fatal("附件或正文错误", i, err)
		}
	}
	again := runAutomatic(t, sess, mgr, root)
	if again.UpdatedCount+again.ImportedCount+again.MissingBodyCount+again.IncompleteCount != 0 || again.UnavailableCount != 1 {
		t.Fatalf("重复导入产生变化 %+v", again)
	}
}
