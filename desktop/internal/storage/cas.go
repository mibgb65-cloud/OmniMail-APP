package storage

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/klauspost/compress/zstd"
)

var (
	zstdOnce sync.Once
	zstdEnc  *zstd.Encoder
	zstdDec  *zstd.Decoder
)

func sharedZstdCodecs() (*zstd.Encoder, *zstd.Decoder) {
	zstdOnce.Do(func() {
		zstdEnc, _ = zstd.NewWriter(
			nil,
			zstd.WithEncoderLevel(zstd.SpeedDefault),
			zstd.WithEncoderConcurrency(2),
		)
		zstdDec, _ = zstd.NewReader(nil, zstd.WithDecoderConcurrency(0))
	})
	return zstdEnc, zstdDec
}

// BlobStore 管理当前本地空间的 CAS 内容寻址存储（原始 .eml.zst 与去重附件）。
type BlobStore struct {
	profileDir string
	rawWriteMu sync.RWMutex
}

func NewBlobStore(profileDir string) *BlobStore {
	return &BlobStore{profileDir: profileDir}
}

func (b *BlobStore) RawDir() string {
	return filepath.Join(b.profileDir, "blobs", "raw")
}

func (b *BlobStore) AttachmentsDir() string {
	return filepath.Join(b.profileDir, "blobs", "attachments")
}

func isValidHexHash(h string) bool {
	if len(h) != 64 {
		return false
	}
	for i := 0; i < len(h); i++ {
		c := h[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
			return false
		}
	}
	return true
}

func (b *BlobStore) RawPath(shaHex string) (string, error) {
	norm := strings.ToLower(strings.TrimSpace(shaHex))
	if !isValidHexHash(norm) {
		return "", errors.New("无效的原始邮件 SHA-256 哈希")
	}
	return filepath.Join(b.RawDir(), norm[:2], norm+".eml.zst"), nil
}

func (b *BlobStore) AttachmentPath(shaHex string) (string, error) {
	norm := strings.ToLower(strings.TrimSpace(shaHex))
	if !isValidHexHash(norm) {
		return "", errors.New("无效的附件 SHA-256 哈希")
	}
	return filepath.Join(b.AttachmentsDir(), norm[:2], norm), nil
}

// PutRawEML 计算原始 RFC5322 字节的 SHA-256 并使用 Zstd 压缩落盘。
func (b *BlobStore) PutRawEML(raw []byte) (string, error) {
	sum := sha256.Sum256(raw)
	shaHex := hex.EncodeToString(sum[:])
	target, err := b.RawPath(shaHex)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(target); err == nil {
		return shaHex, nil
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		return "", err
	}
	enc, _ := sharedZstdCodecs()
	if enc == nil {
		return "", errors.New("初始化 Zstd 压缩器失败")
	}
	compressed := enc.EncodeAll(raw, make([]byte, 0, len(raw)/2+64))

	tmpFile, err := os.CreateTemp(filepath.Dir(target), "."+shaHex+".*.tmp")
	if err != nil {
		return "", err
	}
	tmp := tmpFile.Name()
	_, wErr := tmpFile.Write(compressed)
	cErr := tmpFile.Close()
	if wErr != nil || cErr != nil {
		_ = os.Remove(tmp)
		if wErr != nil {
			return "", wErr
		}
		return "", cErr
	}
	if err := os.Rename(tmp, target); err != nil {
		_ = os.Remove(tmp)
		if _, statErr := os.Stat(target); statErr == nil {
			return shaHex, nil
		}
		return "", err
	}
	return shaHex, nil
}

// GetRawEML 流式解压并返回原始 RFC5322 字节流。
func (b *BlobStore) GetRawEML(shaHex string) ([]byte, error) {
	target, err := b.RawPath(shaHex)
	if err != nil {
		return nil, err
	}
	compressed, err := os.ReadFile(target)
	if err != nil {
		return nil, err
	}
	_, dec := sharedZstdCodecs()
	if dec == nil {
		return nil, errors.New("初始化 Zstd 解压器失败")
	}
	return dec.DecodeAll(compressed, make([]byte, 0, len(compressed)*2))
}

// PutAttachment 流式写入附件二进制内容并按 SHA-256 去重归档。
func (b *BlobStore) PutAttachment(r io.Reader) (shaHex string, size int64, dstPath string, err error) {
	return b.WriteAttachment(func(w io.Writer) error {
		_, err := io.Copy(w, r)
		return err
	})
}

// WriteAttachment 在来源确认传输成功后，才将临时文件移入附件缓存。
func (b *BlobStore) WriteAttachment(write func(io.Writer) error) (shaHex string, size int64, dstPath string, err error) {
	if err := os.MkdirAll(b.AttachmentsDir(), 0o700); err != nil {
		return "", 0, "", err
	}
	tmpFile, err := os.CreateTemp(b.AttachmentsDir(), ".att-upload-*")
	if err != nil {
		return "", 0, "", err
	}
	tmpName := tmpFile.Name()
	hasher := sha256.New()
	w := &rawByteWriter{dst: io.MultiWriter(tmpFile, hasher)}
	copyErr := write(w)
	closeErr := tmpFile.Close()
	if copyErr != nil || closeErr != nil {
		_ = os.Remove(tmpName)
		if copyErr != nil {
			return "", 0, "", copyErr
		}
		return "", 0, "", closeErr
	}
	shaHex = hex.EncodeToString(hasher.Sum(nil))
	dstPath, err = b.AttachmentPath(shaHex)
	if err != nil {
		_ = os.Remove(tmpName)
		return "", 0, "", err
	}
	if _, statErr := os.Stat(dstPath); statErr == nil {
		_ = os.Remove(tmpName)
		return shaHex, w.size, dstPath, nil
	}
	if err := os.MkdirAll(filepath.Dir(dstPath), 0o700); err != nil {
		_ = os.Remove(tmpName)
		return "", 0, "", err
	}
	if err := os.Rename(tmpName, dstPath); err != nil {
		_ = os.Remove(tmpName)
		if _, statErr := os.Stat(dstPath); statErr == nil {
			return shaHex, w.size, dstPath, nil
		}
		return "", 0, "", err
	}
	return shaHex, w.size, dstPath, nil
}
