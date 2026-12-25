package mailproto

import "strings"

const FastmailSessionURL = "https://api.fastmail.com/jmap/session"

func jmapProviderPresets() []ProviderPreset {
	return []ProviderPreset{
		{
			ID: "fastmail", Name: "Fastmail", Protocol: "jmap", AuthMode: "token",
			DefaultJmapSessionURL: FastmailSessionURL, AutoAppendsSent: true, OfficialIcon: true,
			Subtitle: "使用 Fastmail API 令牌接入", BadgeText: "JMAP · 实时推送", BadgeTone: "blue",
			GuideTitle: "连接 Fastmail", GuideSummary: "在 Fastmail 创建启用 JMAP 访问的 API 令牌，并粘贴到 OmniMail。",
			Steps: []string{"登录 Fastmail，进入设置 → 隐私与安全。", "创建有邮件访问权限的 API 令牌。", "在 OmniMail 输入邮箱和 API 令牌，验证连接。"},
		},
		{
			ID: "jmap", Name: "自定义 JMAP 服务器", Protocol: "jmap", AuthMode: "token", AutoAppendsSent: true,
			Subtitle: "用于 Stalwart、Cyrus 或其他 JMAP 邮件服务器", BadgeText: "JMAP 协议", BadgeTone: "neutral",
			GuideTitle: "连接自定义 JMAP 服务器", GuideSummary: "填写服务端提供的访问凭据。留空 Session URL 时，OmniMail 会尝试通过邮箱域名自动发现。",
			Steps: []string{"确认服务器已启用 JMAP Mail。", "选择令牌或用户名和密码登录验证。", "若自动发现失败，填写服务器提供的 HTTPS Session URL。"},
		},
	}
}

func IsFastmailDomain(domain string) bool {
	switch strings.ToLower(domain) {
	case "fastmail.com", "fastmail.fm", "fastmail.org", "fastmail.net", "fastmail.co.uk", "fastmail.us",
		"fastmail.es", "fastmail.jp", "fastmail.cn", "fastmail.to", "messagingengine.com", "sent.com",
		"123mail.org", "eml.cc", "fmail.co.uk", "mailbolt.com", "fastmailbox.net":
		return true
	default:
		return false
	}
}
