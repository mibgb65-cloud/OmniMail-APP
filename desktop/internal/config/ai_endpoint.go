package config

import (
	"crypto/sha256"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"omnimail/internal/apperr"
)

const OllamaDefaultBaseURL = "http://127.0.0.1:11434/v1"

// 官方渠道固定域名，兼容网关按实际地址隔离凭据。
var aiEndpoints = map[string]struct{ name, officialURL string }{
	"openai":      {"OpenAI", "https://api.openai.com/v1"},
	"deepseek":    {"DeepSeek", "https://api.deepseek.com/v1"},
	"claude":      {"Claude", "https://api.anthropic.com/v1"},
	"gemini":      {"Gemini", "https://generativelanguage.googleapis.com/v1beta"},
	"qwen":        {"通义千问", "https://dashscope.aliyuncs.com/compatible-mode/v1"},
	"kimi":        {"Kimi", "https://api.moonshot.cn/v1"},
	"zhipu":       {"智谱 GLM", "https://open.bigmodel.cn/api/paas/v4"},
	"doubao":      {"豆包", "https://ark.cn-beijing.volces.com/api/v3"},
	"siliconflow": {"硅基流动", "https://api.siliconflow.cn/v1"},
	"xai":         {"xAI", "https://api.x.ai/v1"},
	"mistral":     {"Mistral AI", "https://api.mistral.ai/v1"},
	"openrouter":  {"OpenRouter", "https://openrouter.ai/api/v1"},
	"ollama":      {"本地 Ollama", ""},
	"lmstudio":    {"LM Studio", ""},
	"magpie":      {"Magpie", ""},
	"ccswitch":    {"CC Switch", ""},
	"custom":      {"自定义模型服务", ""},
}

func PresetProviders() []string {
	var ids []string
	for id, item := range aiEndpoints {
		if item.officialURL != "" {
			ids = append(ids, id)
		}
	}
	return ids
}

func AiProviderName(provider string) string {
	if endpoint, ok := aiEndpoints[strings.ToLower(strings.TrimSpace(provider))]; ok {
		return endpoint.name
	}
	return "AI 模型服务"
}

func AiPresetBaseURL(provider string) string {
	return aiEndpoints[provider].officialURL
}

func ResolveAiEndpoint(provider, baseURL string) (string, string, error) {
	if len(provider) > 32 {
		return "", "", apperr.New(apperr.CodeInvalidInput, "不支持该 AI 服务商")
	}
	provider = strings.ToLower(strings.TrimSpace(provider))
	if provider == "" {
		provider = "openai"
	}
	if official := AiPresetBaseURL(provider); official != "" {
		// 旧配置、表单残留和 IPC 参数都不能覆盖官方域名。
		return provider, official, nil
	}
	if _, ok := aiEndpoints[provider]; !ok {
		return "", "", apperr.New(apperr.CodeInvalidInput, "不支持该 AI 服务商")
	}
	if len(baseURL) > 2048 {
		return "", "", invalidAiBaseURL()
	}
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" && provider == "ollama" {
		baseURL = OllamaDefaultBaseURL
	}
	u, err := url.Parse(baseURL)
	if err != nil || u.Hostname() == "" || u.User != nil ||
		(u.Scheme != "http" && u.Scheme != "https") || strings.ContainsAny(baseURL, "?#\\") {
		return "", "", invalidAiBaseURL()
	}
	if port := u.Port(); port != "" {
		if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
			return "", "", invalidAiBaseURL()
		}
	}
	u.Host = strings.ToLower(u.Host)
	return provider, u.String(), nil
}

func invalidAiBaseURL() error {
	return apperr.New(apperr.CodeInvalidInput, "请输入有效的 HTTP 或 HTTPS 服务地址，不含用户名、密码或参数")
}

func LegacyAiVaultKey(provider string) string {
	return "ai:provider:" + provider + ":api_key"
}

// AiVaultKey 的参数必须已经规范化。自定义端点互不共用加密密钥。
func AiVaultKey(provider, baseURL string) string {
	if AiPresetBaseURL(provider) != "" {
		return LegacyAiVaultKey(provider)
	}
	return fmt.Sprintf("ai:provider:%s:endpoint:%x:api_key", provider, sha256.Sum256([]byte(baseURL)))
}
