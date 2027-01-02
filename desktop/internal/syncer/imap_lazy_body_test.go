package syncer

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapserver"
	"omnimail/internal/storage"
)

func TestIMAPLargeMailFetchesBodyBeforeAttachment(t *testing.T) {
	const mainHeader = "From: sender@example.test\r\nTo: recipient@example.test\r\nSubject: fixture\r\nMessage-ID: <large@example.test>\r\nMIME-Version: 1.0\r\n"
	raw := mainHeader + "Content-Type: multipart/mixed; boundary=outer\r\n\r\n" +
		"--outer\r\nContent-Type: multipart/alternative; boundary=inner\r\n\r\n" +
		"--inner\r\nContent-Type: text/plain; charset=utf-8\r\n\r\nplain text\r\n" +
		"--inner\r\nContent-Type: text/html; charset=utf-8\r\n\r\n<b>HTML</b>\r\n--inner--\r\n" +
		"--outer\r\nContent-Type: application/pdf; name=report.pdf\r\nContent-Disposition: attachment; filename=report.pdf\r\n" +
		"Content-Transfer-Encoding: base64\r\n\r\n" + strings.Repeat("YWJj", lazyMessageSize/4) + "\r\n--outer--\r\n"
	var full, attachment atomic.Int32
	sess, mb := newHistorySession(t, 2, 2)
	dial := newHistoryIMAP(t, 2, historyIMAPBehavior{profile: sess, raw: func(i int) string {
		if i == 1 {
			return raw
		}
		return mainHeader + "\r\nSmall"
	}, fetch: func(_ *imapserver.Conn, w *imapserver.FetchWriter, s imapserver.Session, set imap.NumSet, opts *imap.FetchOptions) error {
		for _, part := range opts.BodySection {
			if !part.Peek {
				t.Error("打开附件或收信不应标记已读")
			}
			if part.Specifier == imap.PartSpecifierNone {
				if len(part.Part) == 0 {
					full.Add(1)
				} else if part.Part[0] == 2 {
					attachment.Add(1)
				}
			}
		}
		return s.Fetch(w, set, opts)
	}})
	sess.Blobs = storage.NewBlobStore(sess.ProfileDir)
	var step backfillStep
	err := runHistoryFixture(sess, mb, dialHistoryFixture(t, dial), dial, nil, step.merge)
	if err != nil || step.created != 1 || attachment.Load() != 0 || full.Load() != 0 {
		t.Fatalf("应仅下载正文：%+v full=%d attachment=%d err=%v", step, full.Load(), attachment.Load(), err)
	}
	var plain, html, sha, name, status, remote string
	var size int64
	err = sess.DB.QueryRow(`SELECT m.body_text,m.body_html_sanitized,m.raw_blob_sha256,a.filename,a.status,a.remote_blob_id,a.size_bytes
        FROM messages m JOIN attachments a ON a.message_id=m.id WHERE m.remote_uid=1`).Scan(&plain, &html, &sha, &name, &status, &remote, &size)
	if err != nil || !strings.Contains(plain, "plain text") || !strings.Contains(html, "HTML") || sha != "" || name != "report.pdf" || status != "remote" || remote != "imap-part:2" || size != lazyMessageSize*3/4 {
		t.Fatalf("邮件或附件信息不完整：%v %q %q %q %d %q %q", err, plain, html, status, size, name, remote)
	}
	var attID, msgID string
	if err := sess.DB.QueryRow("SELECT id,message_id FROM attachments").Scan(&attID, &msgID); err != nil {
		t.Fatal(err)
	}
	part, err := DownloadAttachment(sess.Ctx, sess.DB, sess.Vault, sess.Blobs, nil, nil, attID, 0)
	if err != nil || part.SizeBytes != size || part.Status != "ready" || full.Load() != 0 || attachment.Load() != 1 {
		t.Fatalf("按需下载错误：%v", err)
	}
	var cachedPath, cachedSHA string
	if err := sess.DB.QueryRow(`SELECT local_path, blob_sha256 FROM attachments WHERE id=?`, attID).Scan(&cachedPath, &cachedSHA); err != nil {
		t.Fatal(err)
	}
	cached, err := os.Open(cachedPath)
	if err != nil {
		t.Fatal(err)
	}
	want := sha256.Sum256([]byte(strings.Repeat("abc", lazyMessageSize/4)))
	hash := sha256.New()
	read, err := io.Copy(hash, cached)
	_ = cached.Close()
	if digest := hex.EncodeToString(hash.Sum(nil)); err != nil || read != size || digest != cachedSHA || digest != hex.EncodeToString(want[:]) {
		t.Fatalf("落盘附件内容不符，读取 %d 字节，错误 %v", read, err)
	}
	if err := EnsureIMAPOriginal(sess, nil, msgID); err != nil {
		t.Fatal(err)
	}
	if err := sess.DB.QueryRow("SELECT raw_blob_sha256 FROM messages WHERE id=?", msgID).Scan(&sha); err != nil {
		t.Fatal(err)
	}
	eml, err := sess.Blobs.GetRawEML(sha)
	if err != nil || full.Load() != 1 || string(eml) != raw {
		t.Fatalf("原件未完整恢复：%v", err)
	}
}

func TestRecoveryLazyAttachment(t *testing.T) {
	const header = "From: sender@example.test\r\nTo: recipient@example.test\r\nSubject: Large\r\nDate: Wed, 1 Jan 2025 12:20:19 +0000\r\nMessage-ID: <large@example.test>\r\nMIME-Version: 1.0\r\n"
	raw := header + "Content-Type: multipart/mixed; boundary=outer\r\n\r\n" +
		"--outer\r\nContent-Type: text/plain; charset=utf-8\r\n\r\nplain text\r\n" +
		"--outer\r\nContent-Type: application/pdf; name=report.pdf\r\nContent-Disposition: attachment; filename=report.pdf\r\n" +
		"Content-Transfer-Encoding: base64\r\n\r\n" + strings.Repeat("YWJj", lazyMessageSize/4) + "\r\n--outer--\r\n"
	sess, mb := newHistorySession(t, 2, 2)
	sess.Blobs = storage.NewBlobStore(sess.ProfileDir)
	local := []byte(header + "Content-Type: text/plain\r\n\r\nplain text")
	id, _, err := IngestMessage(sess.DB, sess.Blobs, nil, IngestInput{AccountID: mb.AccountID, Folder: "inbox", RawBytes: local})
	if err != nil {
		t.Fatal(err)
	}
	mustHistoryExec(t, sess.DB, `INSERT INTO pst_messages(message_id,folder_id,fingerprint,job_id,kind,text_only,incomplete)
 VALUES(?,'inbox','old','job','mail',1,1)`, id)
	dial := newHistoryIMAP(t, 2, historyIMAPBehavior{profile: sess, raw: func(i int) string {
		if i == 1 {
			return raw
		}
		return "From: sender@example.test\r\nMessage-ID: <other@example.test>\r\n\r\nSmall"
	}})
	var step backfillStep
	if err := runHistoryFixture(sess, mb, dialHistoryFixture(t, dial), dial, nil, step.merge); err != nil || step.created != 0 {
		t.Fatal("大附件邮件重复入库", err, step.created)
	}
	var sha string
	err = sess.DB.QueryRow(`SELECT m.raw_blob_sha256 FROM messages m JOIN attachments a ON a.message_id=m.id
 JOIN pst_messages p ON p.message_id=m.id WHERE m.id=? AND m.remote_uid=1 AND a.status='ready' AND a.size_bytes=?
 AND NOT p.incomplete AND NOT p.text_only`, id, lazyMessageSize*3/4).Scan(&sha)
	if err != nil {
		t.Fatal(err)
	}
	stored, err := sess.Blobs.GetRawEML(sha)
	if err != nil || string(stored) != raw {
		t.Fatal("未保存含大附件的原件", err)
	}
}

func TestIMAPTransferSizeTimeoutAndPartialDiagnostics(t *testing.T) {
	if downloadTimeout(0) != 45*time.Second || downloadTimeout(20<<20) <= downloadTimeout(5<<20) || downloadTimeout(1<<40) != maxFetchTimeout {
		t.Fatal("大小与时限不匹配")
	}
	dial := newHistoryIMAP(t, 2, historyIMAPBehavior{fetch: func(c *imapserver.Conn, w *imapserver.FetchWriter, s imapserver.Session, set imap.NumSet, opts *imap.FetchOptions) error {
		if len(opts.BodySection) == 0 {
			return s.Fetch(w, set, opts)
		}
		msg := w.CreateMessage(1)
		msg.WriteUID(1)
		literal := msg.WriteBodySection(opts.BodySection[0], 65536)
		if _, err := literal.Write(make([]byte, 32768)); err != nil {
			return err
		}
		conn := c.NetConn()
		_ = conn.SetReadDeadline(time.Now().Add(3 * time.Second))
		_, err := conn.Read(make([]byte, 1))
		return err
	}})
	cli := dialHistoryFixture(t, dial)
	if _, err := cli.Select("INBOX", nil).Wait(); err != nil {
		t.Fatal(err)
	}
	msgs, stats, err := fetchSections(context.Background(), cli, []imap.UID{1}, []*imap.FetchItemBodySection{{Peek: true}}, 65536, 300*time.Millisecond, nil)
	if err == nil || len(msgs) != 0 || stats.received <= 0 || stats.received >= 65536 || !strings.Contains(err.Error(), "65536 B") || !strings.Contains(err.Error(), "已接收=") {
		t.Fatalf("超时应报告真实进度且不交付半封邮件：%+v %v", stats, err)
	}
}
