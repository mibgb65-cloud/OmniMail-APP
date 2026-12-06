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

const (
	AgentEngineOmni   = "omni"
	AgentEngineCodex  = "codex"
	AgentEngineClaude = "claude"
	AgentEngineAgy    = "agy"

	AgentCredentialReuseLocal = "reuse_local"
	AgentCredentialIsolated   = "isolated"
)

func IsValidAgentEngine(v string) bool {
	switch strings.TrimSpace(v) {
	case AgentEngineOmni, AgentEngineCodex, AgentEngineClaude, AgentEngineAgy:
		return true
	default:
		return false
	}
}

func IsValidAgentCredentialMode(v string) bool {
	switch strings.TrimSpace(v) {
	case AgentCredentialReuseLocal, AgentCredentialIsolated:
		return true
	default:
		return false
	}
}

// ValidateAgentKnowledgeDir 校验本地只读知识库目录：允许空字符串解绑；
// 非空时必须为存在的本地目录绝对路径，禁止 UNC 网络路径、盘符根目录与系统敏感目录。
func ValidateAgentKnowledgeDir(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	if len(trimmed) > 512 || !utf8.ValidString(trimmed) || strings.IndexFunc(trimmed, unicode.IsControl) >= 0 {
		return "", apperr.New(apperr.CodeInvalidInput, "知识库目录路径格式无效")
	}
	if strings.HasPrefix(trimmed, `\\`) || strings.HasPrefix(trimmed, "//") {
		return "", apperr.New(apperr.CodeInvalidInput, "仅允许绑定本机磁盘目录，不支持网络共享路径")
	}
	if !filepath.IsAbs(trimmed) {
		return "", apperr.New(apperr.CodeInvalidInput, "知识库路径必须为本机绝对目录路径")
	}
	cleaned := filepath.Clean(trimmed)
	if isDriveOrFilesystemRoot(cleaned) {
		return "", apperr.New(apperr.CodeInvalidInput, "拒绝将磁盘根目录直接挂载为知识库，请选择具体项目文件夹")
	}
	resolved, err := filepath.EvalSymlinks(cleaned)
	if err != nil {
		return "", apperr.New(apperr.CodeInvalidInput, "知识库目录不存在或无法访问")
	}
	resolved = filepath.Clean(resolved)
	if isDriveOrFilesystemRoot(resolved) || isSensitiveSystemDirectory(resolved) {
		return "", apperr.New(apperr.CodeInvalidInput, "禁止挂载操作系统或凭据敏感目录作为知识库")
	}
	st, err := os.Stat(resolved)
	if err != nil || !st.IsDir() {
		return "", apperr.New(apperr.CodeInvalidInput, "所选知识库路径不是有效的本地文件夹")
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
		for _, secretSub := range []string{"/.ssh", "/.gnupg", "/.aws", "/.kube", "/.codex", "/.claude", "/.gemini"} {
			target := homeSlash + secretSub
			if slashLower == target || strings.HasPrefix(slashLower, target+"/") {
				return true
			}
		}
	}
	return false
}

func ValidateAgentModelID(raw string) (string, error) {
	v := strings.TrimSpace(raw)
	if v == "" {
		return "", nil
	}
	if len(v) > 128 || !utf8.ValidString(v) || strings.IndexFunc(v, unicode.IsControl) >= 0 || strings.HasPrefix(v, "-") {
		return "", apperr.New(apperr.CodeInvalidInput, "智能体模型标识格式无效")
	}
	return v, nil
}

func ValidateAgentSettingsPatch(p AppSettingsPatch) error {
	if p.AgentActiveEngine != nil && !IsValidAgentEngine(*p.AgentActiveEngine) {
		return apperr.New(apperr.CodeInvalidInput, "不支持的智能体引擎类型")
	}
	if p.AgentCredentialMode != nil && !IsValidAgentCredentialMode(*p.AgentCredentialMode) {
		return apperr.New(apperr.CodeInvalidInput, "不支持的智能体凭据策略")
	}
	if p.AgentKnowledgeDir != nil {
		if _, err := ValidateAgentKnowledgeDir(*p.AgentKnowledgeDir); err != nil {
			return err
		}
	}
	for _, m := range []*string{p.AgentCodexModel, p.AgentClaudeModel, p.AgentAgyModel} {
		if m != nil {
			if _, err := ValidateAgentModelID(*m); err != nil {
				return err
			}
		}
	}
	return nil
}

func applyAgentModelPatch(dst *string, src *string) {
	if src != nil {
		if m, err := ValidateAgentModelID(*src); err == nil {
			*dst = m
		}
	}
}

func applyAgentSettingsPatch(out *AppSettings, p AppSettingsPatch) {
	if p.AgentActiveEngine != nil && IsValidAgentEngine(*p.AgentActiveEngine) {
		out.AgentActiveEngine = *p.AgentActiveEngine
	}
	if p.AgentCredentialMode != nil && IsValidAgentCredentialMode(*p.AgentCredentialMode) {
		out.AgentCredentialMode = *p.AgentCredentialMode
	}
	if p.AgentKnowledgeDir != nil {
		if validDir, err := ValidateAgentKnowledgeDir(*p.AgentKnowledgeDir); err == nil {
			out.AgentKnowledgeDir = validDir
		}
	}
	applyAgentModelPatch(&out.AgentCodexModel, p.AgentCodexModel)
	applyAgentModelPatch(&out.AgentClaudeModel, p.AgentClaudeModel)
	applyAgentModelPatch(&out.AgentAgyModel, p.AgentAgyModel)
}

func normalizeStoredAgentSettings(s *AppSettings) {
	if IsValidAgentEngine(s.AgentActiveEngine) {
		s.AgentActiveEngine = strings.TrimSpace(s.AgentActiveEngine)
	} else {
		s.AgentActiveEngine = AgentEngineOmni
	}
	if IsValidAgentCredentialMode(s.AgentCredentialMode) {
		s.AgentCredentialMode = strings.TrimSpace(s.AgentCredentialMode)
	} else {
		s.AgentCredentialMode = AgentCredentialReuseLocal
	}
	s.AgentKnowledgeDir, _ = ValidateAgentKnowledgeDir(s.AgentKnowledgeDir)
	s.AgentCodexModel, _ = ValidateAgentModelID(s.AgentCodexModel)
	s.AgentClaudeModel, _ = ValidateAgentModelID(s.AgentClaudeModel)
	s.AgentAgyModel, _ = ValidateAgentModelID(s.AgentAgyModel)
}
