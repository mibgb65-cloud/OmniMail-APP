package mailimport

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
)

func TestStreamMBOXAndUnescape(t *testing.T) {
	mbox := strings.Join([]string{
		"From alice@example.com Mon Jan 02 15:04:05 2023",
		"Message-ID: <m1@example.com>",
		"From: Alice <alice@example.com>",
		"To: Bob <bob@example.com>",
		"Subject: First MBOX Mail",
		"Date: Mon, 02 Jan 2023 15:04:05 +0800",
		"",
		"Hello first body.",
		">From quoted line should unescape",
		"",
		"From carol@example.com Tue Jan 03 16:05:06 2023",
		"Message-ID: <m2@example.com>",
		"From: Carol <carol@example.com>",
		"To: Bob <bob@example.com>",
		"Subject: Second MBOX Mail",
		"Date: Tue, 03 Jan 2023 16:05:06 +0800",
		"",
		"Second body content.",
		"",
	}, "\r\n")

	var msgs [][]byte
	err := StreamMBOX(context.Background(), strings.NewReader(mbox), MaxSingleMessageBytes, func(_ int, raw []byte) error {
		msgs = append(msgs, raw)
		return nil
	})
	if err != nil {
		t.Fatalf("StreamMBOX failed: %v", err)
	}
	if len(msgs) != 2 {
		t.Fatalf("expected 2 messages, got %d", len(msgs))
	}
	if !strings.Contains(string(msgs[0]), "\nFrom quoted line should unescape") {
		t.Fatalf("expected >From to be unescaped, got: %s", string(msgs[0]))
	}
	if !strings.Contains(string(msgs[1]), "Second body content.") {
		t.Fatalf("unexpected second message: %s", string(msgs[1]))
	}
}

func TestStreamMBOXLongLineRecovery(t *testing.T) {
	const separator = "From - Sun Dec 27 10:10:00 2026\r\n"
	input := separator + "Subject: large\r\n\r\n" + strings.Repeat("a", 256*1024-18) + separator + strings.Repeat("a", 1<<20) + "\r\n" + separator + "Subject: valid\r\n\r\nbody"
	var messages [][]byte
	err := StreamMBOX(t.Context(), strings.NewReader(input), 256, func(_ int, raw []byte) error {
		messages = append(messages, raw)
		return nil
	})
	if err != nil || len(messages) != 2 || messages[0] != nil || string(messages[1]) != "Subject: valid\r\n\r\nbody" {
		t.Fatalf("超长单行导致后续邮件切分错误：%v %d", err, len(messages))
	}
}

func TestManualPOPSystemAndNestedFolders(t *testing.T) {
	sess, accounts := clientSession(t)
	root := t.TempDir()
	sources := map[string]string{
		"日常.mbox": "日常", "POP3/跟进.mbx": "跟进", "INBOX/Sent Messages.mbox": "sent",
		"POP3/Inbox.mbx": "inbox", "POP3/Sent Items.mbox": "sent", "日常.sbd/客户.sbd/Sent.mbox": "日常/客户/Sent",
		"日常.sbd/收据.mbox": "日常/收据", "已发送/Sent.mbox": "sent", "待发送/mail.eml": "drafts",
	}
	for path := range sources {
		raw := string(makeTestEML("", "from@example.test", "one@example.test", "Test", "", path))
		if filepath.Ext(path) != ".eml" {
			raw = "From - Sun Dec 27 10:10:00 2026\r\n" + raw
		}
		putClientFile(t, root, path, raw)
	}
	req := ImportRequest{AccountID: accounts[0], Paths: []string{root}, KeepFolders: true, TargetFolder: "inbox"}
	deps := RunDeps{DB: sess.DB, Blobs: sess.Blobs}
	if job := RunImport(t.Context(), "manual", req, deps); job.ImportedCount != len(sources) {
		t.Fatal(job)
	}
	for path, want := range sources {
		var got string
		err := sess.DB.QueryRow(`SELECT coalesce(f.path,m.folder) FROM messages m LEFT JOIN pst_folders f ON m.folder=f.id WHERE instr(m.body_text,?)>0`, path).Scan(&got)
		if err != nil || got != want {
			t.Errorf("%s: %q, want %q (%v)", path, got, want, err)
		}
	}
	sent := filepath.Join(root, "已发送")
	if dir := resolveRelativeSubdir(sent, filepath.Join(sent, "original.eml")); dir != "已发送" {
		t.Fatal("单独选择已发送目录时丢失位置", dir)
	}
}
