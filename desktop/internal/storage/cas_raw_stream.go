package storage

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sync"

	"github.com/klauspost/compress/zstd"
)

var rawStreamEncoders sync.Pool

// ProtectRawWrite 保留写入的原件，直到调用方提交引用它的数据库事务。
func (b *BlobStore) ProtectRawWrite() func() {
	b.rawWriteMu.RLock()
	return b.rawWriteMu.RUnlock
}

// WriteRawEML 边生成边压缩，成功后将完整 Zstd 帧原子放入同一内容寻址目录。
func (b *BlobStore) WriteRawEML(write func(io.Writer) error) (string, int64, error) {
	if err := os.MkdirAll(b.RawDir(), 0o700); err != nil {
		return "", 0, err
	}
	file, err := os.CreateTemp(b.RawDir(), ".raw-*.tmp")
	if err != nil {
		return "", 0, err
	}
	defer os.Remove(file.Name())
	defer file.Close()

	enc, _ := rawStreamEncoders.Get().(*zstd.Encoder)
	if enc == nil {
		enc, err = zstd.NewWriter(file, zstd.WithWindowSize(1<<20), zstd.WithEncoderConcurrency(1))
		if err != nil {
			return "", 0, err
		}
	} else {
		enc.Reset(file)
	}
	hash := sha256.New()
	w := &rawByteWriter{dst: io.MultiWriter(enc, hash)}
	writeErr := write(w)
	encodeErr := enc.Close()
	if encodeErr == nil {
		rawStreamEncoders.Put(enc)
	}
	if err := errors.Join(writeErr, encodeErr, file.Close()); err != nil {
		return "", 0, err
	}

	sha := hex.EncodeToString(hash.Sum(nil))
	target, err := b.RawPath(sha)
	if err != nil {
		return "", 0, err
	}
	if _, err := os.Stat(target); err == nil {
		return sha, w.size, nil
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		return "", 0, err
	}
	if err := os.Rename(file.Name(), target); err != nil {
		if _, statErr := os.Stat(target); statErr != nil {
			return "", 0, err
		}
	}
	return sha, w.size, nil
}

type rawByteWriter struct {
	dst  io.Writer
	size int64
}

func (w *rawByteWriter) Write(p []byte) (int, error) {
	n, err := w.dst.Write(p)
	w.size += int64(n)
	return n, err
}

// OpenRawEML 顺序解压原件，兼容使用 PutRawEML 写入的历史文件。
func (b *BlobStore) OpenRawEML(sha string) (io.ReadCloser, error) {
	path, err := b.RawPath(sha)
	if err != nil {
		return nil, err
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	dec, err := zstd.NewReader(file, zstd.WithDecoderConcurrency(1))
	if err != nil {
		_ = file.Close()
		return nil, err
	}
	return &rawEMLReader{Reader: dec, dec: dec, file: file}, nil
}

type rawEMLReader struct {
	io.Reader
	dec  *zstd.Decoder
	file *os.File
}

func (r *rawEMLReader) Close() error {
	r.dec.Close()
	return r.file.Close()
}
