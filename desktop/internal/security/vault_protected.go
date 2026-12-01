package security

import (
	"errors"
	"time"
)

// SetProtected 只允许使用系统保护，并在密文持久化失败时还原内存状态。
func (v *Vault) SetProtected(key, value string) error {
	if !OSVaultProtectionAvailable() {
		return errors.New("系统凭据保护不可用")
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	old, exists := v.entries[key]
	v.entries[key] = SecretEnvelope{Value: value, UpdatedAt: time.Now().UnixMilli()}
	if err := v.flushUnlocked(); err != nil {
		if exists {
			v.entries[key] = old
		} else {
			delete(v.entries, key)
		}
		return err
	}
	return nil
}
