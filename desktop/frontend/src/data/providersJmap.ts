import type { ProviderCatalogItem } from "../types/account.ts";

const jmapDefaults = {
  protocol: "jmap",
  authMode: "token",
  defaultImapHost: "",
  defaultImapPort: 0,
  defaultSmtpHost: "",
  defaultSmtpPort: 0,
} as const;

export const FASTMAIL_PROVIDER: ProviderCatalogItem = {
  ...jmapDefaults,
  id: "fastmail",
  name: "Fastmail",
  subtitle: "API 令牌接入 · JMAP 实时推送",
  domainHint: "fastmail.com",
  emailPlaceholder: "name@fastmail.com",
  officialGuideUrl: "https://www.fastmail.com/dev/",
  badgeText: "JMAP · 实时推送",
  badgeTone: "blue",
  officialIcon: true,
  guideTitle: "连接 Fastmail",
  guideSummary: "使用 Fastmail API 令牌接入邮件。",
  steps: [
    "打开 Fastmail「设置 → 隐私与安全」。",
    "创建具有邮件访问权限的 API 令牌。",
    "填写邮箱及 API 令牌，验证连接后接入。",
  ],
  defaultJmapSessionUrl: "https://api.fastmail.com/jmap/session",
};

export const CUSTOM_JMAP_PROVIDER: ProviderCatalogItem = {
  ...jmapDefaults,
  id: "jmap",
  name: "自定义 JMAP 服务器",
  subtitle: "支持 Stalwart、Cyrus 和自建邮局",
  domainHint: "JMAP · RFC 8620 / 8621",
  emailPlaceholder: "name@example.com",
  officialGuideUrl: "",
  badgeText: "JMAP 协议",
  badgeTone: "neutral",
  officialIcon: false,
  guideTitle: "连接自定义 JMAP 服务器",
  guideSummary: "使用服务器提供的令牌或用户名和密码登录。",
  steps: [
    "确认服务器已开启 JMAP Mail。",
    "选择服务器支持的鉴权方式并填写凭据。",
    "可留空 Session URL 自动发现，或填写服务端提供的 HTTPS 地址。",
  ],
};
