package syncer

import (
	"io"
	"os"
	"strings"
	"testing"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapserver"

	"omnimail/internal/mailproto"
	"omnimail/internal/storage"
)

func TestIMAPTruncatedAttachmentIsNotPublished(t *testing.T) {
	dial := newHistoryIMAP(t, 2, historyIMAPBehavior{fetch: func(c *imapserver.Conn, w *imapserver.FetchWriter, s imapserver.Session, set imap.NumSet, opts *imap.FetchOptions) error {
		section := opts.BodySection[0]
		msg := w.CreateMessage(1)
		msg.WriteUID(1)
		if section.Specifier == imap.PartSpecifierMIME {
			header := "Content-Type: application/octet-stream\r\nContent-Disposition: attachment; filename=sample.bin\r\n\r\n"
			literal := msg.WriteBodySection(section, int64(len(header)))
			_, _ = io.WriteString(literal, header)
			_ = literal.Close()
			return msg.Close()
		}
		literal := msg.WriteBodySection(section, 65536)
		_, _ = io.WriteString(literal, strings.Repeat("a", 32768))
		return c.NetConn().Close()
	}})
	cli := dialHistoryFixture(t, dial)
	if _, err := cli.Select("INBOX", nil).Wait(); err != nil {
		t.Fatal(err)
	}
	blobs := storage.NewBlobStore(t.TempDir())
	part, err := fetchIMAPAttachmentPart(t.Context(), cli, blobs, 1, 65536, "imap-part:2", "sample.bin")
	if err == nil || part != nil {
		t.Fatal("截断的附件不应被返回", part, err)
	}
	entries, err := os.ReadDir(blobs.AttachmentsDir())
	if err != nil || len(entries) != 0 {
		t.Fatal("截断的附件留下了缓存文件", entries, err)
	}
}

func BenchmarkIMAPAttachmentDecode(b *testing.B) {
	const header = "Content-Type: application/octet-stream\r\nContent-Disposition: attachment; filename=sample.bin\r\nContent-Transfer-Encoding: base64\r\n\r\n"
	const blocks = 5 << 20
	body := strings.Repeat("YWJj", blocks)
	b.Run("buffered", func(b *testing.B) {
		b.SetBytes(blocks * 3)
		b.ReportAllocs()
		for b.Loop() {
			encoded, err := io.ReadAll(strings.NewReader(body))
			if err != nil {
				b.Fatal(err)
			}
			mail, err := mailproto.ParseRawMessage(append([]byte(header), encoded...))
			if err != nil || len(mail.Attachments) != 1 || len(mail.Attachments[0].Data) != blocks*3 {
				b.Fatal("解析附件失败", err)
			}
		}
	})
	b.Run("streamed", func(b *testing.B) {
		b.SetBytes(blocks * 3)
		b.ReportAllocs()
		for b.Loop() {
			r := io.MultiReader(strings.NewReader(header), strings.NewReader(body))
			if _, err := decodeIMAPAttachment(io.Discard, r, "sample.bin"); err != nil {
				b.Fatal("解析附件失败", err)
			}
		}
	})
}
