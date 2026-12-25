package ai

import (
	"net"
	"net/url"
	"regexp"

	"omnimail/internal/apperr"
	"omnimail/internal/config"
	"omnimail/internal/security"
)

var (
	rePrivateKeyPEM = regexp.MustCompile(`-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----`)
	reBankCard      = regexp.MustCompile(`\b[3-6][0-9]{15,18}\b`)
	reCNIdentity    = regexp.MustCompile(`\b[1-9]\d{5}(?:19|20)\d{2}(?:0[1-9]|1[0-2])(?:0[1-9]|[12]\d|3[01])\d{3}[\dXx]\b`)
	reCNMobile      = regexp.MustCompile(`\b1[3-9]\d{9}\b`)
	reMailAddress   = regexp.MustCompile(`(?i)[a-z0-9.!#$%&'*+/=?^_\x60{|}~-]+@[a-z0-9-]+(?:\.[a-z0-9-]+)+`)
)

func PrepareComposeContext(settings config.AppSettings, text string, consentConfirmed bool) (string, error) {
	if !settings.AiEnabled {
		return "", apperr.New(apperr.CodeAiDisabled, "AI 助手未启用，请前往“设置 → AI 助手”开启")
	}
	if rePrivateKeyPEM.MatchString(text) {
		return "", apperr.New(apperr.CodeAiSensitiveBlocked, "检测到私钥内容，已阻止发送给 AI")
	}
	if settings.AiRequireConfirmEachTime && !consentConfirmed {
		return "", apperr.New(apperr.CodeAiConsentRequired, "请确认允许将当前草稿片段发送给配置的模型润色")
	}
	trimmed := truncateRunes(text, 6000)
	if requiresPromptRedaction(settings.AiProvider, settings.AiBaseURL) {
		trimmed = RedactOutgoingPrompt(trimmed)
	}
	return trimmed, nil
}

func requiresPromptRedaction(provider, baseURL string) bool {
	provider, baseURL, err := config.ResolveAiEndpoint(provider, baseURL)
	if err != nil || provider != "ollama" {
		return true
	}
	endpoint, err := url.Parse(baseURL)
	if err != nil {
		return true
	}
	host := endpoint.Hostname()
	return host != "localhost" && !net.ParseIP(host).IsLoopback()
}

// AgentAddresses 仅供本机分配当前任务的地址代号，与出站脱敏使用同一匹配规则。
func AgentAddresses(s string) []string {
	return reMailAddress.FindAllString(s, -1)
}

func RedactOutgoingPrompt(s string) string {
	out := security.RedactSensitive(RedactOTPValues(s))
	out = rePrivateKeyPEM.ReplaceAllString(out, "[REDACTED_PRIVATE_KEY]")
	out = reCNIdentity.ReplaceAllString(out, "[REDACTED_ID]")
	out = reBankCard.ReplaceAllString(out, "[REDACTED_CARD]")
	out = reCNMobile.ReplaceAllString(out, "[REDACTED_PHONE]")
	out = reMailAddress.ReplaceAllString(out, "[REDACTED_EMAIL]")
	return out
}

func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max])
}
