package mailimport

import (
	"os"
	"strings"
	"testing"

	"omnimail/internal/config"
	"omnimail/internal/mailproto"
	"omnimail/internal/outbox"
	"omnimail/internal/syncer"
)

func TestImportedDraftOpensEditableCopy(t *testing.T) {
	sess, _ := imapImportSession(t)
	raw := strings.ReplaceAll(`Message-ID: <draft@example.test>
From: test@example.test
To: buyer@example.test
Cc: team@example.test
Bcc: private@example.test
Subject: Offer
MIME-Version: 1.0
Content-Type: multipart/mixed; boundary=part

--part
Content-Type: text/html; charset=utf-8

<p>Notes<img src="cid:pic"><img src="/omnimail-cid/unrelated"></p>
--part
Content-Type: image/png
Content-Disposition: inline; filename=pic.png
Content-ID: <pic>
Content-Transfer-Encoding: base64

aW1hZ2U=
--part
Content-Type: text/plain; name=terms.txt
Content-Disposition: attachment; filename=terms.txt

Terms
--part--
`, "\n", "\r\n")
	root := t.TempDir()
	putClientFile(t, root, "test@example.test/Drafts/offer.eml", raw)
	job := runAutomatic(t, sess, NewManager(nil), root)
	if job.ImportedCount != 1 {
		t.Fatal(job)
	}
	var id string
	if err := sess.DB.QueryRow(`SELECT id FROM messages WHERE folder='drafts'`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	req := outbox.CreateDraftRequest{Mode: "draft-copy", ReplyToMailID: id}
	draft, err := outbox.CreateDraft(sess.DB, config.AppSettings{AutoAppendSignature: true}, req)
	if err != nil {
		t.Fatal(err)
	}
	matches := func(list []string, want string) bool {
		addresses := mailproto.ParseValidRecipients(list)
		return len(addresses) == 1 && addresses[0].Address == want
	}
	if draft.ID == id || draft.AccountID != "a" || draft.Mode != "new" || draft.Subject != "Offer" || !draft.ShowCcBcc ||
		!matches(draft.To, "buyer@example.test") || !matches(draft.Cc, "team@example.test") || !matches(draft.Bcc, "private@example.test") {
		t.Fatal("草稿的收发件人或主题错误", draft)
	}
	if !strings.Contains(draft.BodyHTML, "Notes") || strings.Contains(draft.BodyHTML, "unrelated") || len(draft.Attachments) != 1 || draft.Attachments[0].Name != "terms.txt" {
		t.Fatal("正文或附件错误", draft)
	}
	draft.Subject = "Edited"
	if _, err = outbox.SaveDraft(sess.DB, draft); err != nil {
		t.Fatal(err)
	}
	var original string
	if err = sess.DB.QueryRow(`SELECT subject FROM messages WHERE id=?`, id).Scan(&original); err != nil || original != "Offer" {
		t.Fatal("改写了原始草稿", original, err)
	}
	plan, err := syncer.PreviewImportSync(t.Context(), sess, nil, "a", "", "")
	if err != nil || plan.Total != 1 {
		t.Fatal("把编辑中的草稿加入了导入同步", plan, err)
	}
	if _, err = syncer.MoveFolderLocalAndQueue(sess.DB, []string{id}, "trash"); err != nil {
		t.Fatal(err)
	}
	if _, err = outbox.CreateDraft(sess.DB, config.AppSettings{}, req); err == nil {
		t.Fatal("移动原稿后沿用了旧操作")
	}
	if _, err = syncer.DeletePermanentlyLocalAndQueue(sess.DB, []string{id}); err != nil {
		t.Fatal(err)
	}
	loaded, err := outbox.GetDraft(sess.DB, draft.ID)
	if err != nil || loaded.Subject != "Edited" || len(loaded.Attachments) != 1 {
		t.Fatal(loaded, err)
	}
	if src, err := os.ReadFile(loaded.Attachments[0].FilePath); err != nil || strings.TrimSpace(string(src)) != "Terms" {
		t.Fatal("草稿附件丢失", err)
	}
	if images, err := outbox.LoadDraftInlineImages(sess, loaded.BodyHTML); err != nil || len(images) != 1 || string(images[0].Data) != "image" {
		t.Fatal("正文图片丢失", err)
	}
}
