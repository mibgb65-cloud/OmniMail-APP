package agentharness

import (
	"bufio"
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"omnimail/internal/config"
)

func runMockCodeBuddyACP() {
	var entEndpoint string
	for i, a := range os.Args {
		if a == "--settings" && i+1 < len(os.Args) {
			var s struct {
				EnterpriseEndpoint string `json:"enterpriseEndpoint"`
			}
			if raw, err := os.ReadFile(os.Args[i+1]); err == nil && json.Unmarshal(raw, &s) == nil {
				entEndpoint = s.EnterpriseEndpoint
			}
		}
	}
	sc, enc := bufio.NewScanner(os.Stdin), json.NewEncoder(os.Stdout)
	unauth := os.Getenv("MOCK_CBC_UNAUTH") == "1"
	for sc.Scan() {
		var req rpcEnvelope
		if json.Unmarshal(sc.Bytes(), &req) != nil || req.Method == "" {
			continue
		}
		switch req.Method {
		case "initialize":
			_ = enc.Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": map[string]any{"protocolVersion": 1}})
		case "session/new":
			if unauth {
				_ = enc.Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "error": map[string]any{"code": -32000, "message": "Authentication required"}})
			} else {
				_ = enc.Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": map[string]string{"sessionId": "cbc-acp-1"}})
			}
		case "authenticate":
			if os.Getenv("MOCK_CBC_HANG_AUTH") == "1" {
				time.Sleep(2 * time.Second)
				return
			}
			var p struct {
				MethodID string `json:"methodId"`
			}
			_ = json.Unmarshal(req.Params, &p)
			authURL := "https://copilot.tencent.com/login?platform=CLI&method=" + p.MethodID
			if p.MethodID == "selfhosted" && entEndpoint != "" {
				authURL = entEndpoint + "/plugin/login?state=ent"
			}
			_ = enc.Encode(map[string]any{"jsonrpc": "2.0", "method": "_codebuddy.ai/authUrl", "params": map[string]string{"authUrl": authURL}})
			_ = enc.Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": map[string]any{}})
			return
		}
	}
}

func TestCodeBuddyEnterpriseAndIOAAuthModes(t *testing.T) {
	selfExe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	profDir := t.TempDir()
	t.Setenv("OMNIMAIL_AGENT_BIN_PREFIX_ARGS", "-test.run=TestHelperProcess --")
	t.Setenv("GO_AGENTHARNESS_MOCK_MODE", "codebuddy")
	t.Setenv("CODEBUDDY_AUTH_TOKEN", "")
	t.Setenv("CODEBUDDY_API_KEY", "")

	cbc := &CodeBuddyDriver{BinaryOverride: selfExe}

	// 1. 选择 selfhosted 企业专属域名模式但尚未填域名：Probe 返回待填域名，StartLogin 拒绝空域名
	modeSelf := config.CodebuddyAuthSelfHosted
	empty := ""
	cfg := config.ApplySettingsPatch(config.DefaultAppSettings(), config.AppSettingsPatch{
		AgentCodebuddyAuthMode: &modeSelf,
		AgentCodebuddyEndpoint: &empty,
	})
	if err := config.SaveProfileSettings(profDir, cfg); err != nil {
		t.Fatal(err)
	}
	stMissing, err := cbc.Probe(context.Background(), config.AgentCredentialIsolated, profDir)
	if err != nil || stMissing.Authenticated || !strings.Contains(stMissing.StatusSummary, "请填写企业专属域名") {
		t.Fatalf("未填企业域名时应提示填写: %+v err=%v", stMissing, err)
	}
	if _, err := cbc.StartLogin(context.Background(), config.AgentCredentialIsolated, profDir, nil); err == nil {
		t.Fatal("未填企业域名时 StartLogin 必须返回明确提示错误")
	}

	// 2. 填入企业专属私有化域名后：StartLogin 自动注入 --settings enterpriseEndpoint 并放行企业 SSO 跳转，临时文件退出后清理
	corpEp := "ai-gateway.internal-corp.com"
	cfg = config.ApplySettingsPatch(cfg, config.AppSettingsPatch{AgentCodebuddyEndpoint: &corpEp})
	if err := config.SaveProfileSettings(profDir, cfg); err != nil {
		t.Fatal(err)
	}
	var openedCorpURL string
	lh, err := cbc.StartLogin(context.Background(), config.AgentCredentialIsolated, profDir, func(u string) error {
		openedCorpURL = u
		return nil
	})
	if err != nil || lh.Wait() != nil || openedCorpURL != "https://ai-gateway.internal-corp.com/plugin/login?state=ent" {
		t.Fatalf("企业专属域名 ACP 登录未透传 enterpriseEndpoint: url=%q err=%v", openedCorpURL, err)
	}

	// 3. 腾讯办公网 iOA 模式：methodId 为 iOA
	modeIOA := config.CodebuddyAuthIOA
	cfg = config.ApplySettingsPatch(cfg, config.AppSettingsPatch{AgentCodebuddyAuthMode: &modeIOA})
	_ = config.SaveProfileSettings(profDir, cfg)
	var openedIOAURL string
	lh2, err := cbc.StartLogin(context.Background(), config.AgentCredentialIsolated, profDir, func(u string) error {
		openedIOAURL = u
		return nil
	})
	if err != nil || lh2.Wait() != nil || !strings.Contains(openedIOAURL, "method=iOA") {
		t.Fatalf("iOA 模式登录未透传 methodId=iOA: url=%q err=%v", openedIOAURL, err)
	}

	// 4. 当 CLI 内部吞错未下发 authUrl 时，必须在超时上限内自动重试并返回明确中文错误，绝不永久挂起
	prevTimeout := codeBuddyAuthURLTimeout
	codeBuddyAuthURLTimeout = 100 * time.Millisecond
	defer func() { codeBuddyAuthURLTimeout = prevTimeout }()
	t.Setenv("MOCK_CBC_HANG_AUTH", "1")
	lhHang, err := cbc.StartLogin(context.Background(), config.AgentCredentialIsolated, profDir, nil)
	if err != nil {
		t.Fatal(err)
	}
	waitErr := lhHang.Wait()
	if waitErr == nil || !strings.Contains(waitErr.Error(), "超时") {
		t.Fatalf("authenticate 静默挂起时必须快速超时返回中文提示: %v", waitErr)
	}
}
