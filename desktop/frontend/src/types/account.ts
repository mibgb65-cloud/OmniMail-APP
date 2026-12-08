export type ProviderId =
  | "gmail"
  | "outlook"
  | "qq"
  | "netease"
  | "icloud"
  | "yahoo"
  | "yandex"
  | "linuxdo"
  | "nevermail"
  | "tencent_exmail"
  | "aliyun_exmail"
  | "netease_exmail"
  | "feishu"
  | "mail263"
  | "zoho_exmail"
  | "muse"
  | "workbuddy"
  | "fastmail"
  | "jmap"
  | "local-archive"
  | "imap";

export type ProviderCategory = "agent" | "standard" | "enterprise";

export type AuthMode =
  "oauth" | "authcode" | "app-password" | "token" | "basic" | "local" | "imap";
export const jmapPushStates = [
  "idle",
  "sse_connected",
  "polling_fallback",
  "reconnecting",
  "disabled",
] as const;
export type JmapPushState = (typeof jmapPushStates)[number];

export function parseJmapPushState(state?: string): JmapPushState | undefined {
  return jmapPushStates.find((item) => item === state);
}

export interface ServerEndpoint {
  host: string;
  port: number;
  security: "SSL/TLS" | "STARTTLS" | "NONE";
}

export interface EmailAccount {
  id: string;
  name: string;
  shortTag: string;
  email: string;
  provider: ProviderId;
  providerLabel: string;
  authMode: AuthMode;
  status: "connected" | "syncing" | "auth-expired" | "error";
  sendMode?: "smtp" | "graph" | "jmap" | "gmail_api" | "receive-only";
  protocol?: "imap" | "jmap" | "local";
  proxyMode?: "inherit" | "custom" | "off";
  proxyProtocol?: "http" | "https" | "socks5";
  proxyAddress?: string;
  username?: string;
  certFingerprint?: string;
  jmapSessionUrl?: string;
  jmapPushState?: JmapPushState;
  jmapEmailState?: string;
  lastPushAt?: number;
  lastError?: string;
  unreadCount: number;
  lastSyncedAt: string;
  senderName: string;
  replyTo: string;
  signature: string;
  signatureHtml?: string;
  imap: ServerEndpoint;
  smtp: ServerEndpoint;
  imapIdle: boolean;
  offlineWindowDays: 0 | 30 | 90 | 180 | 365;
  indexedEmails: number;
  storageMb: number;
  attachmentCacheMb: number;
  isDefault?: boolean;
}

export interface ProviderCatalogItem {
  id: ProviderId;
  category?: ProviderCategory;
  name: string;
  subtitle: string;
  domainHint: string;
  officialGuideUrl: string;
  emailPlaceholder?: string;
  badgeText: string;
  badgeTone: "blue" | "amber" | "violet" | "neutral";
  authMode: AuthMode;
  officialIcon: boolean;
  guideTitle: string;
  guideSummary: string;
  steps: string[];
  oauthSteps?: string[];
  defaultImapHost: string;
  defaultImapPort: number;
  defaultSmtpHost: string;
  defaultSmtpPort: number;
  note?: string;
  protocol?: "imap" | "jmap";
  defaultJmapSessionUrl?: string;
}

export function isLocalArchiveAccount(
  account?: Pick<EmailAccount, "provider" | "protocol"> | null,
): boolean {
  return account?.protocol === "local" || account?.provider === "local-archive";
}
