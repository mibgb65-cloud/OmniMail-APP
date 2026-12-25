package config

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unicode"
	"unicode/utf8"

	"omnimail/internal/apperr"
)

// ValidateAgentKnowledgeDir 校验本地只读资料库目录：允许空字符串解绑；
// 非空时必须为存在的本地目录绝对路径，禁止 UNC 网络路径、盘符根目录与系统敏感目录。
func ValidateAgentKnowledgeDir(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	if len(trimmed) > 512 || !utf8.ValidString(trimmed) || strings.IndexFunc(trimmed, unicode.IsControl) >= 0 {
		return "", apperr.New(apperr.CodeInvalidInput, "资料库路径格式无效")
	}
	if strings.HasPrefix(trimmed, `\\`) || strings.HasPrefix(trimmed, "//") {
		return "", apperr.New(apperr.CodeInvalidInput, "仅允许绑定本机磁盘目录，不支持网络共享路径")
	}
	if !filepath.IsAbs(trimmed) {
		return "", apperr.New(apperr.CodeInvalidInput, "请为资料库选择本机文件夹的绝对路径")
	}
	cleaned := filepath.Clean(trimmed)
	if isDriveOrFilesystemRoot(cleaned) {
		return "", apperr.New(apperr.CodeInvalidInput, "请选择具体文件夹作为资料库，不能选择整个磁盘")
	}
	resolved, err := filepath.EvalSymlinks(cleaned)
	if err != nil {
		return "", apperr.New(apperr.CodeInvalidInput, "资料库目录不存在或无法访问")
	}
	resolved = filepath.Clean(resolved)
	if isDriveOrFilesystemRoot(resolved) || isSensitiveSystemDirectory(resolved) {
		return "", apperr.New(apperr.CodeInvalidInput, "请选择系统目录和凭据目录以外的文件夹作为资料库")
	}
	st, err := os.Stat(resolved)
	if err != nil || !st.IsDir() {
		return "", apperr.New(apperr.CodeInvalidInput, "所选资料库路径不是有效的本地文件夹")
	}
	return resolved, nil
}

func isDriveOrFilesystemRoot(cleaned string) bool {
	vol := filepath.VolumeName(cleaned)
	rest := strings.TrimPrefix(cleaned, vol)
	return rest == "" || rest == `\` || rest == "/"
}

func isSensitiveSystemDirectory(cleaned string) bool {
	slashLower := strings.TrimRight(strings.ToLower(filepath.ToSlash(cleaned)), "/")
	if runtime.GOOS == "windows" {
		for _, envKey := range []string{"WINDIR", "SystemRoot", "ProgramFiles", "ProgramFiles(x86)", "ProgramData"} {
			if v := strings.TrimSpace(os.Getenv(envKey)); v != "" {
				base := strings.TrimRight(strings.ToLower(filepath.ToSlash(filepath.Clean(v))), "/")
				if base != "" && (slashLower == base || strings.HasPrefix(slashLower, base+"/")) {
					return true
				}
			}
		}
		if len(slashLower) >= 3 && slashLower[1] == ':' {
			afterDrive := slashLower[2:]
			for _, bad := range []string{"/windows", "/program files", "/program files (x86)", "/programdata", "/$recycle.bin", "/system volume information"} {
				if afterDrive == bad || strings.HasPrefix(afterDrive, bad+"/") {
					return true
				}
			}
		}
	} else {
		for _, bad := range []string{"/etc", "/proc", "/sys", "/dev", "/boot", "/root", "/sbin", "/usr/sbin", "/var/run", "/private/etc"} {
			if slashLower == bad || strings.HasPrefix(slashLower, bad+"/") {
				return true
			}
		}
	}
	if home, err := os.UserHomeDir(); err == nil && strings.TrimSpace(home) != "" {
		homeSlash := strings.TrimRight(strings.ToLower(filepath.ToSlash(filepath.Clean(home))), "/")
		if slashLower == homeSlash {
			return true
		}
		for _, secretSub := range []string{"/.ssh", "/.gnupg", "/.aws", "/.kube", "/.codex", "/.claude", "/.gemini", "/.codebuddy", "/.workbuddy", "/.omnimail"} {
			target := homeSlash + secretSub
			if slashLower == target || strings.HasPrefix(slashLower, target+"/") {
				return true
			}
		}
	}
	return false
}
