package storage

import (
	"bytes"
	"errors"
	"io"
	"os"
	"testing"
)

func TestRawEMLStreamingReadsAndWritesExistingCASFormat(t *testing.T) {
	blobs := NewBlobStore(t.TempDir())
	old := bytes.Repeat([]byte("Subject: old\r\n\r\nmessage data\r\n"), 40000)
	sha, err := blobs.PutRawEML(old)
	if err != nil {
		t.Fatal(err)
	}
	r, err := blobs.OpenRawEML(sha)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := io.ReadAll(r)
	_ = r.Close()
	if err != nil || !bytes.Equal(decoded, old) {
		t.Fatal("旧原件无法顺序读回", err)
	}

	newRaw := append([]byte("Subject: new\r\n\r\n"), old...)
	sha, size, err := blobs.WriteRawEML(func(w io.Writer) error {
		_, err := io.Copy(w, bytes.NewReader(newRaw))
		return err
	})
	if err != nil || size != int64(len(newRaw)) {
		t.Fatal("原件压缩入库失败", size, err)
	}
	decoded, err = blobs.GetRawEML(sha)
	if err != nil || !bytes.Equal(decoded, newRaw) {
		t.Fatal("新原件无法通过既有入口读回", err)
	}
	if oldSHA, err := blobs.PutRawEML(newRaw); err != nil || oldSHA != sha {
		t.Fatal("流式内容寻址与既有格式不一致", err)
	}
}

func TestInterruptedRawEMLWriteDoesNotPublish(t *testing.T) {
	blobs := NewBlobStore(t.TempDir())
	sha, _, err := blobs.WriteRawEML(func(w io.Writer) error {
		_, _ = io.WriteString(w, "partial MIME")
		return io.ErrUnexpectedEOF
	})
	if !errors.Is(err, io.ErrUnexpectedEOF) || sha != "" {
		t.Fatal("未完成的原件不应入库", sha, err)
	}
	entries, err := os.ReadDir(blobs.RawDir())
	if err != nil || len(entries) != 0 {
		t.Fatal("未完成的原件留下了临时文件", entries, err)
	}
}
