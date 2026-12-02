//go:build linux

package security

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"
)

const (
	linuxSecretService = "com.omnimail.desktop.vault-master"
	linuxSecretAccount = "default"
	linuxSecretTimeout = 3 * time.Second
)

var (
	linuxMasterOnce sync.Once
	linuxMasterKey  []byte
)

func resolveLinuxMasterKey() ([]byte, bool) {
	linuxMasterOnce.Do(func() {
		if existing, ok := readLinuxMasterKey(); ok {
			linuxMasterKey = existing
			return
		}
		raw := make([]byte, 32)
		if _, err := rand.Read(raw); err != nil {
			return
		}
		hexSecret := hex.EncodeToString(raw)
		if storeLinuxMasterKey(hexSecret) {
			linuxMasterKey = raw
		}
	})
	return linuxMasterKey, len(linuxMasterKey) == 32
}

// OSVaultProtectionAvailable 表示当前 Linux 会话可使用系统 Secret Service 钥匙串保护主密钥。
func OSVaultProtectionAvailable() bool {
	_, ok := resolveLinuxMasterKey()
	return ok
}

func readLinuxMasterKey() ([]byte, bool) {
	if hexStr, ok := dbusReadSecret(linuxSecretService, linuxSecretAccount); ok {
		if decoded, err := hex.DecodeString(strings.TrimSpace(hexStr)); err == nil && len(decoded) == 32 {
			return decoded, true
		}
	}
	return cliLookupSecret()
}

func storeLinuxMasterKey(hexSecret string) bool {
	if dbusStoreSecret(linuxSecretService, linuxSecretAccount, hexSecret) {
		return true
	}
	return cliStoreSecret(hexSecret)
}

func cliLookupSecret() ([]byte, bool) {
	tool, err := exec.LookPath("secret-tool")
	if err != nil {
		return nil, false
	}
	ctx, cancel := context.WithTimeout(context.Background(), linuxSecretTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, tool, "lookup", "service", linuxSecretService, "username", linuxSecretAccount).Output()
	if err != nil {
		return nil, false
	}
	decoded, err := hex.DecodeString(strings.TrimSpace(string(out)))
	if err != nil || len(decoded) != 32 {
		return nil, false
	}
	return decoded, true
}

func cliStoreSecret(hexSecret string) bool {
	tool, err := exec.LookPath("secret-tool")
	if err != nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), linuxSecretTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, tool, "store", "--label=OmniMail Vault Master Key", "service", linuxSecretService, "username", linuxSecretAccount)
	cmd.Stdin = strings.NewReader(hexSecret)
	return cmd.Run() == nil
}

func deriveFallbackKey(entropy []byte) []byte {
	host, _ := os.Hostname()
	user := os.Getenv("USER")
	h := sha256.New()
	h.Write([]byte("omnimail-local-vault:"))
	h.Write([]byte(host))
	h.Write([]byte(":"))
	h.Write([]byte(user))
	h.Write(entropy)
	return h.Sum(nil)
}

func deriveLinuxVaultKey(entropy []byte) []byte {
	master, ok := resolveLinuxMasterKey()
	if !ok {
		return deriveFallbackKey(entropy)
	}
	h := sha256.New()
	h.Write(master)
	h.Write([]byte(":profile:"))
	h.Write(entropy)
	return h.Sum(nil)
}

func protectBytes(plain []byte, entropy []byte) ([]byte, error) {
	block, err := aes.NewCipher(deriveLinuxVaultKey(entropy))
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return gcm.Seal(nonce, nonce, plain, entropy), nil
}

func unprotectBytes(cipherData []byte, entropy []byte) ([]byte, error) {
	if decrypted, err := openLinuxGCM(deriveLinuxVaultKey(entropy), cipherData, entropy); err == nil {
		return decrypted, nil
	}
	return openLinuxGCM(deriveFallbackKey(entropy), cipherData, entropy)
}

func openLinuxGCM(key []byte, cipherData []byte, entropy []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	ns := gcm.NonceSize()
	if len(cipherData) < ns {
		return nil, errors.New("凭据密文格式损坏")
	}
	return gcm.Open(nil, cipherData[:ns], cipherData[ns:], entropy)
}
