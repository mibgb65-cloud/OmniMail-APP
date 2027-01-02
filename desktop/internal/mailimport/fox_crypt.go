package mailimport

import (
	"bytes"
	"io"
	"net/mail"
	"os"

	"omnimail/internal/mailimport/clients"
)

var foxZeroKey [8]byte

// 账户密钥由 Index.key 后 8 字节在零密钥下做一次 Foxmail 变种 DES 解密得到。
func foxAccountKey(material []byte) []byte {
	if len(material) != 16 {
		return nil
	}
	blk := foxDESDecrypt(material[8:16], foxSchedule(foxZeroKey[:]))
	return blk[:]
}

func foxKeyMaterial(f *clients.File) []byte {
	if f == nil {
		return nil
	}
	h, err := f.Open()
	if err != nil {
		return nil
	}
	defer h.Close()
	raw := make([]byte, 16)
	if _, err = io.ReadFull(h, raw); err != nil {
		return nil
	}
	return raw
}

// 前 512 字节为 orderTable 密文与置换材料，之后按 256 字节周期查表还原正文。
func decryptFoxMail(raw, key []byte) ([]byte, bool) {
	if len(raw) < 512 || len(key) != 8 {
		return nil, false
	}
	subs := foxSchedule(key)
	var order [256]byte
	for off := 0; off < 256; off += 8 {
		blk := foxDESDecrypt(raw[off:off+8], subs)
		copy(order[off:], blk[:])
	}
	var table [256]byte
	var used [256]bool
	for i := 0; i < 256; i++ {
		idx := order[i] ^ raw[256+i]
		if used[idx] {
			return nil, false
		}
		used[idx] = true
		table[idx] = byte(i)
	}
	cipher := raw[512:]
	plain := make([]byte, len(cipher))
	for i, c := range cipher {
		plain[i] = table[c^order[i&0xff]]
	}
	return plain, true
}

// 置换成立后解密结果即原文；仍核对邮件头，拒绝非邮件数据覆盖已有内容。
func validFoxDecrypted(raw []byte) bool {
	if len(raw) < 2 {
		return false
	}
	head := raw[:min(len(raw), 1<<20)]
	cut := bytes.Index(head, []byte("\r\n\r\n"))
	if cut < 0 {
		cut = bytes.Index(head, []byte("\n\n"))
	}
	if cut < 0 || bytes.IndexByte(head[:cut], 0) >= 0 {
		return false
	}
	msg, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		return false
	}
	for _, key := range []string{"From", "To", "Subject", "Date", "Message-ID", "MIME-Version", "Content-Type"} {
		if msg.Header.Get(key) != "" {
			return true
		}
	}
	return false
}

func readFoxCipher(file *os.File, keyFile *clients.File) ([]byte, error) {
	key := foxAccountKey(foxKeyMaterial(keyFile))
	if key == nil {
		return nil, nil
	}
	info, err := file.Stat()
	if err != nil || info.Size() < 512 {
		return nil, nil
	}
	if info.Size()-512 > MaxSingleMessageBytes {
		return nil, errMBOXMessageTooLarge
	}
	raw := make([]byte, info.Size())
	if _, err = file.ReadAt(raw, 0); err != nil {
		return nil, nil
	}
	plain, ok := decryptFoxMail(raw, key)
	if !ok || !validFoxDecrypted(plain) {
		return nil, nil
	}
	return plain, nil
}
