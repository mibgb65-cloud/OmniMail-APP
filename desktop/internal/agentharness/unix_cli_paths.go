package agentharness

import (
	"os"
	"path"
	"path/filepath"
	"strings"
)

// resolveRealUserHomeDir 获取宿主机真实用户主目录，供受控 CLI 二进制回退探测与子进程 PATH 补齐使用。
func resolveRealUserHomeDir() string {
	if h, err := os.UserHomeDir(); err == nil && strings.TrimSpace(h) != "" && filepath.IsAbs(h) {
		return filepath.Clean(h)
	}
	return ""
}

func isUnixOrNativeAbs(p string) bool {
	return filepath.IsAbs(p) || strings.HasPrefix(p, "/")
}

func cleanUnixOrNative(p string) string {
	if strings.HasPrefix(p, "/") && !filepath.IsAbs(p) {
		return path.Clean(p)
	}
	return filepath.Clean(p)
}

func joinUnixOrNative(base string, elems ...string) string {
	if strings.HasPrefix(base, "/") && !filepath.IsAbs(base) {
		return path.Join(append([]string{base}, elems...)...)
	}
	return filepath.Join(append([]string{base}, elems...)...)
}

// isPlainBinaryBaseName 严格限制命令名仅为单层文件名，拒绝任何路径分隔符或相对目录跳转。
func isPlainBinaryBaseName(name string) bool {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" || trimmed == "." || trimmed == ".." {
		return false
	}
	return !strings.ContainsAny(trimmed, `/\`) && filepath.Base(trimmed) == trimmed
}

// isTrustedUnixFallbackExecutable 校验 Unix 回退候选二进制文件：
// 必须为绝对路径下的常规可执行文件（含指向常规可执行文件的软链接），且父目录与目标文件均不得全局可写。
func isTrustedUnixFallbackExecutable(goos, candidate string, statFn func(string) (os.FileInfo, error)) bool {
	if goos == "windows" || !isUnixOrNativeAbs(candidate) {
		return false
	}
	if statFn == nil {
		statFn = os.Stat
	}
	parent := filepath.Dir(candidate)
	if strings.HasPrefix(candidate, "/") && !filepath.IsAbs(candidate) {
		parent = path.Dir(candidate)
	}
	if dirInfo, dErr := statFn(parent); dErr != nil || !dirInfo.IsDir() || dirInfo.Mode().Perm()&0o002 != 0 {
		return false
	}
	st, err := statFn(candidate)
	if err != nil || !st.Mode().IsRegular() {
		return false
	}
	perm := st.Mode().Perm()
	return perm&0o111 != 0 && perm&0o002 == 0
}

// unixTrustedFallbackBinDirs 返回 macOS / Unix GUI 会话（如从 Dock 启动 PATH 仅为 /usr/bin:/bin:/usr/sbin:/sbin）
// 下应补充检查的标准用户与包管理器二进制目录，按优先级排序并自动去重。
func unixTrustedFallbackBinDirs(goos, home string) []string {
	if goos == "windows" {
		return nil
	}
	raw := make([]string, 0, 20)
	cleanHome := strings.TrimSpace(home)
	if cleanHome != "" && isUnixOrNativeAbs(cleanHome) {
		cleanHome = cleanUnixOrNative(cleanHome)
		for _, rel := range [][]string{
			{".local", "bin"}, {".npm-global", "bin"}, {".volta", "bin"},
			{".local", "share", "mise", "shims"}, {".local", "share", "fnm", "aliases", "default", "bin"},
			{".fnm", "aliases", "default", "bin"}, {".asdf", "shims"}, {".bun", "bin"}, {".cargo", "bin"},
		} {
			raw = append(raw, joinUnixOrNative(cleanHome, rel...))
		}
		if goos == "darwin" {
			raw = append(raw,
				joinUnixOrNative(cleanHome, "Library", "pnpm"),
				joinUnixOrNative(cleanHome, "Library", "Application Support", "fnm", "aliases", "default", "bin"),
			)
		} else {
			raw = append(raw, joinUnixOrNative(cleanHome, ".local", "share", "pnpm"))
		}
		for _, v := range sortedSubdirsDesc(filepath.Join(cleanHome, ".nvm", "versions", "node")) {
			raw = append(raw, joinUnixOrNative(cleanHome, ".nvm", "versions", "node", v, "bin"))
		}
	}
	if goos == "darwin" {
		raw = append(raw,
			"/opt/homebrew/bin", "/opt/homebrew/sbin", "/usr/local/bin", "/usr/local/sbin",
			"/opt/local/bin", "/Applications/Antigravity.app/Contents/Resources/app/bin",
		)
		if cleanHome != "" && isUnixOrNativeAbs(cleanHome) {
			raw = append(raw, joinUnixOrNative(cleanHome, "Applications", "Antigravity.app", "Contents", "Resources", "app", "bin"))
		}
	} else {
		raw = append(raw, "/usr/local/bin", "/usr/local/sbin", "/home/linuxbrew/.linuxbrew/bin", "/snap/bin")
	}

	seen := make(map[string]bool, len(raw))
	out := make([]string, 0, len(raw))
	for _, d := range raw {
		if d != "" && isUnixOrNativeAbs(d) {
			if c := cleanUnixOrNative(d); !seen[c] {
				seen[c] = true
				out = append(out, c)
			}
		}
	}
	return out
}

func resolveUnixFallbackBinary(goos, home, baseName string, statFn func(string) (os.FileInfo, error)) (string, bool) {
	return resolveUnixFallbackBinaryInDirs(goos, baseName, unixTrustedFallbackBinDirs(goos, home), statFn)
}

func resolveUnixFallbackBinaryInDirs(goos, baseName string, dirs []string, statFn func(string) (os.FileInfo, error)) (string, bool) {
	if goos == "windows" || !isPlainBinaryBaseName(baseName) {
		return "", false
	}
	for _, dir := range dirs {
		cand := cleanUnixOrNative(joinUnixOrNative(dir, baseName))
		if isTrustedUnixFallbackExecutable(goos, cand, statFn) {
			return cand, true
		}
	}
	return "", false
}

// buildChildEnvPath 保留父进程现有 PATH 顺序，并在非 Windows 平台追加存在的标准受控二进制目录与基本系统目录，
// 确保 GUI 会话启动的子进程（如 #!/usr/bin/env node 脚本）能稳定定位运行时依赖。
func buildChildEnvPath(goos, currentPath, realHome string) string {
	return buildChildEnvPathWithDirs(goos, currentPath, unixTrustedFallbackBinDirs(goos, realHome), os.Stat)
}

func buildChildEnvPathWithDirs(goos, currentPath string, extraDirs []string, statFn func(string) (os.FileInfo, error)) string {
	if goos == "windows" {
		return currentPath
	}
	if statFn == nil {
		statFn = os.Stat
	}
	seen := make(map[string]bool, 24)
	parts := make([]string, 0, 24)
	add := func(p string, requireStat bool) {
		trimmed := strings.TrimSpace(p)
		if trimmed == "" || !isUnixOrNativeAbs(trimmed) {
			return
		}
		clean := cleanUnixOrNative(trimmed)
		if seen[clean] {
			return
		}
		if requireStat {
			if info, err := statFn(clean); err != nil || !info.IsDir() || info.Mode().Perm()&0o002 != 0 {
				return
			}
		}
		seen[clean] = true
		parts = append(parts, clean)
	}
	for _, seg := range strings.Split(currentPath, ":") {
		add(seg, false)
	}
	for _, dir := range extraDirs {
		add(dir, true)
	}
	for _, sysDir := range []string{"/usr/bin", "/bin", "/usr/sbin", "/sbin"} {
		add(sysDir, false)
	}
	return strings.Join(parts, ":")
}
