package mailimport

import (
	"bytes"
	"encoding/hex"
	"testing"
)

func foxTestCache(plain, material []byte) []byte {
	key := foxAccountKey(material)
	subs := foxSchedule(key)
	otm := make([]byte, 256)
	for i := range otm {
		otm[i] = byte(i*37 + 11)
	}
	var order [256]byte
	for off := 0; off < 256; off += 8 {
		blk := foxDESDecrypt(otm[off:off+8], subs)
		copy(order[off:], blk[:])
	}
	var q, dtm [256]byte
	for i := range q {
		q[i] = byte(i*167 + 42)
		dtm[i] = order[i] ^ q[i]
	}
	raw := make([]byte, 512+len(plain))
	copy(raw[:256], otm)
	copy(raw[256:512], dtm[:])
	for i, p := range plain {
		raw[512+i] = q[p] ^ order[i&0xff]
	}
	return raw
}

func TestFoxCipherVectors(t *testing.T) {
	material, _ := hex.DecodeString("5e40a909b93af64dbef4f1f662a0fe66")
	key := foxAccountKey(material)
	if hex.EncodeToString(key) != "ad27c2c5c80899e4" {
		t.Fatalf("账户密钥派生错误 %x", key)
	}
	subs := foxSchedule(key)
	for _, tc := range [][2]string{
		{"a5796b6245ea07c5", "1642ec89ea68fc21"},
		{"32475130dc9ec6e2", "c4938542c2633583"},
		{"27fb3fba12c13bd7", "a99db4d4c5d86ee6"},
	} {
		in, _ := hex.DecodeString(tc[0])
		want, _ := hex.DecodeString(tc[1])
		got := foxDESDecrypt(in, subs)
		if !bytes.Equal(got[:], want) {
			t.Fatalf("DES 向量 %s 得到 %x", tc[0], got)
		}
	}
}

func TestFoxCipherDecrypt(t *testing.T) {
	material := []byte("0123456789abcdef")
	plain := []byte("From: a@example.test\r\nTo: b@example.test\r\nSubject: test\r\nMIME-Version: 1.0\r\nContent-Type: text/plain\r\n\r\nhello\r\n")
	encrypted := foxTestCache(plain, material)
	got, ok := decryptFoxMail(encrypted, foxAccountKey(material))
	if !ok || !bytes.Equal(got, plain) || !validFoxDecrypted(got) {
		t.Fatalf("解密结果错误: %q", got)
	}
	if _, ok = decryptFoxMail(encrypted, bytes.Repeat([]byte{1}, 8)); ok {
		t.Fatal("错误密钥被接受")
	}
	if _, ok = decryptFoxMail(encrypted[:511], foxAccountKey(material)); ok {
		t.Fatal("不完整文件被接受")
	}
	broken := append([]byte(nil), encrypted...)
	broken[256+1] ^= 1
	if _, ok = decryptFoxMail(broken, foxAccountKey(material)); ok {
		t.Fatal("置换校验未拦住损坏文件")
	}
}
