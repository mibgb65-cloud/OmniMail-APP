//go:build darwin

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
	darwinKeychainService = "com.omnimail.desktop.vault-master"
	darwinKeychainAccount = "default"
	keychainCmdTimeout    = 3 * time.Second
)

var (
	darwinMasterOnce sync.Once
	darwinMasterKey  []byte
)

func resolveDarwinMasterKey() ([]byte, bool) {
	darwinMasterOnce.Do(func() {
		if existing, ok := readKeychainMasterKey(); ok {
			darwinMasterKey = existing
			return
		}
		raw := make([]byte, 32)
		if _, err := rand.Read(raw); err != nil {
			return
		}
		hexSecret := hex.EncodeToString(raw)
		if storeKeychainMasterKey(hexSecret) {
			darwinMasterKey = raw
		}
	})
	return darwinMasterKey, len(darwinMasterKey) == 32
}

func OSVaultProtectionAvailable() bool {
	_, ok := resolveDarwinMasterKey()
	return ok
}

func readKeychainMasterKey() ([]byte, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), keychainCmdTimeout)
	defer cancel()
	out, err := exec.CommandContext(
		ctx,
		"/usr/bin/security",
		"find-generic-password",
		"-s", darwinKeychainService,
		"-a", darwinKeychainAccount,
		"-w",
	).Output()
	if err != nil {
		return nil, false
	}
	decoded, err := hex.DecodeString(strings.TrimSpace(string(out)))
	if err != nil || len(decoded) != 32 {
		return nil, false
	}
	return decoded, true
}

func storeKeychainMasterKey(hexSecret string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), keychainCmdTimeout)
	defer cancel()
	err := exec.CommandContext(
		ctx,
		"/usr/bin/security",
		"add-generic-password",
		"-U",
		"-s", darwinKeychainService,
		"-a", darwinKeychainAccount,
		"-w", hexSecret,
	).Run()
	return err == nil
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

func deriveDarwinVaultKey(entropy []byte) []byte {
	master, ok := resolveDarwinMasterKey()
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
	block, err := aes.NewCipher(deriveDarwinVaultKey(entropy))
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
	if decrypted, err := openWithKey(deriveDarwinVaultKey(entropy), cipherData, entropy); err == nil {
		return decrypted, nil
	}
	return openWithKey(deriveFallbackKey(entropy), cipherData, entropy)
}

func openWithKey(key []byte, cipherData []byte, entropy []byte) ([]byte, error) {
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
