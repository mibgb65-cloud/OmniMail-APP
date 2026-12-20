package backup

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"strings"

	"golang.org/x/crypto/argon2"
)

const syncFormat = "OmniMail-Contact-Sync-v1"

var ErrSyncPassword = errors.New("通讯录同步密码不一致或云端记录损坏")

// 同一邮箱各设备独立派生相同密钥。凭据库仅保存派生密钥，记录使用独立的随机 nonce。
func SyncKey(mailbox, password string) ([]byte, error) {
	if err := CheckPassword(password); err != nil {
		return nil, err
	}
	salt := sha256.Sum256([]byte(syncFormat + "/" + strings.ToLower(strings.TrimSpace(mailbox))))
	return argon2.IDKey([]byte(password), salt[:], 3, 64*1024, 2, 32), nil
}
func syncCipher(key []byte) (cipher.AEAD, error) {
	if len(key) != 32 {
		return nil, ErrSyncPassword
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}
func sealChange(key []byte, c change) ([]byte, error) {
	gcm, err := syncCipher(key)
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(c)
	if err != nil {
		return nil, err
	}
	defer clear(raw)
	if len(raw) > MaxBytes {
		return nil, tooLarge
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err = rand.Read(nonce); err != nil {
		return nil, err
	}
	return gcm.Seal(nonce, nonce, raw, []byte(syncFormat)), nil
}
func openChange(key, body []byte) (change, error) {
	var result change
	gcm, err := syncCipher(key)
	if err != nil {
		return result, err
	}
	if len(body) > MaxEncrypted || len(body) < gcm.NonceSize()+gcm.Overhead() {
		return result, invalid
	}
	raw, err := gcm.Open(nil, body[:gcm.NonceSize()], body[gcm.NonceSize():], []byte(syncFormat))
	if err != nil {
		return result, ErrSyncPassword
	}
	defer clear(raw)
	if len(raw) > MaxBytes || json.Unmarshal(raw, &result) != nil || len(result.ID) < 16 || len(result.ID) > 64 {
		return change{}, invalid
	}
	return result, nil
}
