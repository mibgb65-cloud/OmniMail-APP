package outbox

import (
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"testing"

	"omnimail/internal/mailproto"
	"omnimail/internal/storage"
)

func BenchmarkQueuedMIME20MiB(b *testing.B) {
	const size = 20 << 20
	path := filepath.Join(b.TempDir(), "sample.bin")
	data := make([]byte, size)
	_, _ = rand.New(rand.NewSource(42)).Read(data)
	if err := os.WriteFile(path, data, 0600); err != nil {
		b.Fatal(err)
	}
	input := mailproto.BuildMessageInput{FromEmail: "a@example.test", To: []string{"b@example.test"},
		Attachments: []mailproto.OutgoingAttachment{{Filename: "sample.bin", FilePath: path}}}
	b.Run("buffered", func(b *testing.B) {
		blobs := storage.NewBlobStore(b.TempDir())
		b.SetBytes(size)
		b.ReportAllocs()
		for b.Loop() {
			built, err := mailproto.BuildRFC5322(input)
			if err != nil {
				b.Fatal(err)
			}
			sha, err := blobs.PutRawEML(built.RawBytes)
			if err != nil {
				b.Fatal(err)
			}
			raw, err := blobs.GetRawEML(sha)
			if err != nil || len(raw) != len(built.RawBytes) {
				b.Fatal("原件读取失败", err)
			}
			removeBenchRaw(b, blobs, sha)
		}
	})
	b.Run("streamed", func(b *testing.B) {
		blobs := storage.NewBlobStore(b.TempDir())
		b.SetBytes(size)
		b.ReportAllocs()
		for b.Loop() {
			sha, rawSize, err := blobs.WriteRawEML(func(w io.Writer) error {
				_, err := mailproto.WriteRFC5322(w, input)
				return err
			})
			if err != nil {
				b.Fatal(err)
			}
			raw, err := blobs.OpenRawEML(sha)
			if err != nil {
				b.Fatal(err)
			}
			err = (mimePayload{reader: raw, size: rawSize}).copyTo(io.Discard, nil)
			_ = raw.Close()
			if err != nil {
				b.Fatal(err)
			}
			removeBenchRaw(b, blobs, sha)
		}
	})
}

func removeBenchRaw(b *testing.B, blobs *storage.BlobStore, sha string) {
	b.Helper()
	b.StopTimer()
	path, err := blobs.RawPath(sha)
	if err != nil {
		b.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		b.Fatal(err)
	}
	b.StartTimer()
}
