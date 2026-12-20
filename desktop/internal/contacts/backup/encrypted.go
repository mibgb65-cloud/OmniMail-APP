package backup

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"
	"omnimail/internal/apperr"
)

const magic = "OmniMail-Contacts-1"
const saltSize = 16
const MaxEncrypted = MaxBytes + len(magic) + saltSize + 12 + 16

func CheckPassword(pass string) error {
	if !utf8.ValidString(pass) || utf8.RuneCountInString(strings.TrimSpace(pass)) < 8 || utf8.RuneCountInString(pass) > 128 {
		return apperr.New(apperr.CodeInvalidInput, "请使用 8 至 128 个字符的备份密码")
	}
	return nil
}

// 版本 1 固定密钥派生参数，避免远程文件指定内存或迭代次数。
func newCipher(pass string, salt []byte) (cipher.AEAD, error) {
	key := argon2.IDKey([]byte(pass), salt, 3, 64*1024, 2, 32)
	defer clear(key)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func Export(ctx context.Context, db *sql.DB, pass string) ([]byte, Summary, error) {
	var zero Summary
	if err := CheckPassword(pass); err != nil {
		return nil, zero, err
	}
	s, err := readSnapshot(ctx, db)
	if err != nil {
		return nil, zero, err
	}
	raw, err := json.Marshal(s)
	if err != nil {
		return nil, zero, err
	}
	defer clear(raw)
	if len(raw) > MaxBytes {
		return nil, zero, tooLarge
	}
	var salt [saltSize]byte
	if _, err = rand.Read(salt[:]); err != nil {
		return nil, zero, err
	}
	gcm, err := newCipher(pass, salt[:])
	if err != nil {
		return nil, zero, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err = rand.Read(nonce); err != nil {
		return nil, zero, err
	}
	data := make([]byte, 0, len(raw)+MaxEncrypted-MaxBytes)
	data = append(data, magic...)
	data = append(data, salt[:]...)
	data = append(data, nonce...)
	data = gcm.Seal(data, nonce, raw, []byte(magic))
	return data, Summary{Contacts: len(s.People), Groups: len(s.Groups)}, nil
}

func Restore(ctx context.Context, db *sql.DB, pass string, data []byte) (Summary, error) {
	var zero Summary
	if err := CheckPassword(pass); err != nil {
		return zero, err
	}
	if len(data) > MaxEncrypted || len(data) <= MaxEncrypted-MaxBytes || !bytes.HasPrefix(data, []byte(magic)) {
		return zero, invalid
	}
	data = data[len(magic):]
	gcm, err := newCipher(pass, data[:saltSize])
	if err != nil {
		return zero, err
	}
	data = data[saltSize:]
	raw, err := gcm.Open(nil, data[:gcm.NonceSize()], data[gcm.NonceSize():], []byte(magic))
	if err != nil {
		return zero, apperr.New(apperr.CodeInvalidInput, "备份密码有误或文件已损坏")
	}
	defer clear(raw)
	var s snapshot
	if !utf8.Valid(raw) || json.Unmarshal(raw, &s) != nil {
		return zero, invalid
	}
	if err = s.check(); err != nil {
		return zero, err
	}
	return merge(ctx, db, s)
}
