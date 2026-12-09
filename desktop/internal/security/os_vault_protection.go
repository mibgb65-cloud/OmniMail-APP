//go:build !darwin && !linux

package security

import "runtime"

// OSVaultProtectionAvailable 表示当前平台可使用系统凭据保护，而非兼容性加密回退。
func OSVaultProtectionAvailable() bool { return runtime.GOOS == "windows" }
