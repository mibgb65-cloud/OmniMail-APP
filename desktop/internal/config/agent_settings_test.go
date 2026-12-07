package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestAgentSettingsDefaultsAndValidation(t *testing.T) {
	def := DefaultAppSettings()
	if def.AgentActiveEngine != AgentEngineOmni {
		t.Fatalf("默认引擎应为 omni，实际: %q", def.AgentActiveEngine)
	}
	if def.AgentCredentialMode != AgentCredentialReuseLocal {
		t.Fatalf("默认凭据模式应为 reuse_local，实际: %q", def.AgentCredentialMode)
	}
	if def.AgentKnowledgeDir != "" {
		t.Fatalf("默认知识库目录应为空，实际: %q", def.AgentKnowledgeDir)
	}

	kbDir := filepath.Join(t.TempDir(), "kb-docs")
	if err := os.MkdirAll(kbDir, 0o700); err != nil {
		t.Fatal(err)
	}
	validDir, err := ValidateAgentKnowledgeDir(kbDir)
	if err != nil || validDir == "" {
		t.Fatalf("合法目录校验失败: dir=%q err=%v", validDir, err)
	}

	if cleared, err := ValidateAgentKnowledgeDir(""); err != nil || cleared != "" {
		t.Fatalf("空字符串解绑应通过: %q %v", cleared, err)
	}

	// 拒绝相对路径、不存在目录与文件
	if _, err := ValidateAgentKnowledgeDir("relative/path"); err == nil {
		t.Fatal("预期拒绝相对路径")
	}
	if _, err := ValidateAgentKnowledgeDir(filepath.Join(kbDir, "missing")); err == nil {
		t.Fatal("预期拒绝不存在目录")
	}
	filePath := filepath.Join(kbDir, "quote.md")
	if err := os.WriteFile(filePath, []byte("# Quote"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ValidateAgentKnowledgeDir(filePath); err == nil {
		t.Fatal("预期拒绝普通文件路径")
	}

	// 拒绝驱动器根目录或系统根目录
	rootDir := "/"
	if runtime.GOOS == "windows" {
		rootDir = `C:\`
	}
	if _, err := ValidateAgentKnowledgeDir(rootDir); err == nil {
		t.Fatalf("预期拒绝根目录 %q", rootDir)
	}
	if runtime.GOOS == "windows" {
		if _, err := ValidateAgentKnowledgeDir(`C:\Windows`); err == nil {
			t.Fatal("预期拒绝系统敏感目录 C:\\Windows")
		}
	}

	// 验证按 Profile 持久化与加载归一化
	profDir := t.TempDir()
	eng := AgentEngineCodex
	mode := AgentCredentialIsolated
	next := ApplySettingsPatch(def, AppSettingsPatch{
		AgentActiveEngine:   &eng,
		AgentCredentialMode: &mode,
		AgentKnowledgeDir:   &kbDir,
	})
	if err := SaveProfileSettings(profDir, next); err != nil {
		t.Fatal(err)
	}
	loaded := LoadProfileSettings(profDir)
	if loaded.AgentActiveEngine != AgentEngineCodex || loaded.AgentCredentialMode != AgentCredentialIsolated || loaded.AgentKnowledgeDir != validDir {
		t.Fatalf("加载持久化智能体设置不一致: %+v", loaded)
	}

	// 验证 WorkBuddy 企业专属域名自动补全 HTTPS 与危险 URL 拦截
	if got, err := NormalizeCodebuddyEndpoint("corp.sso.copilot.tencent.com/"); err != nil || got != "https://corp.sso.copilot.tencent.com" {
		t.Fatalf("企业域名自动补全异常: got=%q err=%v", got, err)
	}
	for _, bad := range []string{"http://insecure.corp.com", "https://user:pass@corp.com", "https://corp.com?token=1", "javascript:alert(1)"} {
		if _, err := NormalizeCodebuddyEndpoint(bad); err == nil {
			t.Fatalf("预期拒绝不安全的企业域名输入: %q", bad)
		}
	}
	cbMode := CodebuddyAuthSelfHosted
	cbEp := "mycorp.copilot.qq.com"
	next = ApplySettingsPatch(next, AppSettingsPatch{AgentCodebuddyAuthMode: &cbMode, AgentCodebuddyEndpoint: &cbEp})
	if next.AgentCodebuddyAuthMode != CodebuddyAuthSelfHosted || next.AgentCodebuddyEndpoint != "https://mycorp.copilot.qq.com" {
		t.Fatalf("WorkBuddy 企业模式补丁未生效: %+v", next)
	}
}
