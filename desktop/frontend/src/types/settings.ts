import type { ComposeCalendarInput } from "../../bindings/omnimail/internal/mailproto/models";

export type ThemeMode = "light" | "dark";
export type ThemePreference = ThemeMode | "system";
export type DarkHtmlMode = "adaptive" | "paper";
export type LanguageCode = "zh-CN" | "en-US";
export type DensityMode = "comfortable" | "compact";
export type MailListStyle = "card" | "divider";

export type SettingsTabId =
  | "general"
  | "accounts"
  | "account-detail"
  | "sync"
  | "reading"
  | "compose"
  | "rules"
  | "automation"
  | "auto-reply"
  | "ai"
  | "translation"
  | "mcp"
  | "privacy"
  | "storage"
  | "shortcuts"
  | "about";

export interface AutoReplyConfig {
  enabled: boolean;
  accountId: string;
  startTime: string;
  endTime: string;
  contactsAndSameDomainOnly: boolean;
  limitOncePer4Days: boolean;
  subject: string;
  body: string;
  repliedCount: number;
}

export type TranslationProvider =
  "bilibili" | "google" | "mymemory" | "libretranslate" | "ai";
export type ProxyMode = "system" | "custom" | "off";
export type ProxyProtocol = "http" | "socks5";
export interface ProxySettings {
  proxyMode: ProxyMode;
  proxyProtocol: ProxyProtocol;
  proxyAddress: string;
}

export type OtpSettings = {
  otpExtractEnabled: boolean;
  otpEngine: "clairic" | "local";
  otpCloudflareAccountId: string;
  otpCloudflareEndpoint: string;
  otpCloudflareTokenMasked: string;
  otpShowCodeInSystemToast: boolean;
  otpAutoCopyToClipboard: boolean;
  otpMarkReadOnCopy: boolean;
};

export type OfflineRetentionDays = 0 | 30 | 90 | 180 | 365;
export type AgentEngineId = "omni" | "codex" | "codebuddy" | "claude" | "agy";
export type AgentCredentialMode = "reuse_local" | "isolated";
export type CodebuddyAuthMode = "internal" | "selfhosted" | "ioa" | "external";

export interface AppSettings extends ProxySettings, OtpSettings {
  theme: ThemeMode;
  themePreference: ThemePreference;
  darkHtmlMode?: DarkHtmlMode;
  language: LanguageCode;
  density: DensityMode;
  mailListStyle?: MailListStyle;
  composeDisplayMode?: "pane" | "popup";
  cornerRadius?: "small" | "medium" | "large";
  spamTrashPosition?: "archive" | "bottom";
  threadOrder?: "desc" | "asc";
  fontSize: "small" | "standard" | "large";
  launchAtStartup: boolean;
  silentStartToTray?: boolean;
  closeToTray: boolean;
  showDesktopNotifications: boolean;
  calendarReminders?: boolean;
  calendarCountdown?: boolean;
  notificationPermission: "granted" | "prompt" | "denied";
  syncIntervalMinutes: number;
  offlineRetentionDays: OfflineRetentionDays;
  imapIdle?: boolean;
  defaultSendAccountId: string;
  lockReplyToOriginalAccount: boolean;
  undoSendSeconds: 5 | 10 | 20;
  defaultFontFamily: string;
  autoAppendSignature: boolean;
  aiEnabled: boolean;
  translationEnabled: boolean;
  translationProvider: TranslationProvider;
  translationEndpoint: string;
  translationLibreEndpoint: string;
  translationTimeoutSec: number;
  aiAutoSummarizeOnOpen: boolean;
  aiRequireConfirmEachTime: boolean;
  aiPersonalMemory: string;
  aiProvider: string;
  aiModel: string;
  aiBaseUrl?: string;
  aiApiKeyMasked: string;
  aiIncludeSenderAndAttachments: boolean;
  aiIncludeSenderName: boolean;
  aiIncludeRecipientNames: boolean;
  aiIncludeCcNames: boolean;
  aiIncludeSentAt: boolean;
  aiIncludePriority: boolean;
  aiIncludeChatHistory: boolean;
  blockRemoteImages: boolean;
  phishingCheckEnabled: boolean;
  localEncryptionEnabled: boolean;
  autoReply: AutoReplyConfig;
  attachmentCacheLimitGb: number;
  mcpEnabled: boolean;
  mcpPort: number;
  mcpPaused: boolean;
  agentActiveEngine: AgentEngineId;
  agentEngineChosen?: boolean;
  omniMemory?: boolean;
  omniAdvancedPermissions?: boolean;
  agentDefaultCliEngine?: Exclude<AgentEngineId, "omni">;
  agentCredentialMode: AgentCredentialMode;
  agentKnowledgeDir: string;
  omniAutoApprove?: boolean;
  agentOmniModel?: string;
  agentCodexModel?: string;
  agentClaudeModel?: string;
  agentAgyModel?: string;
  agentCodebuddyModel?: string;
  agentCodebuddyAuthMode?: CodebuddyAuthMode;
  agentCodebuddyEndpoint?: string;
  oauthGoogleClientId?: string;
  oauthOutlookClientId?: string;
}

export interface ComposeDraftState {
  id: string;
  mode: "new" | "reply" | "reply-all" | "forward";
  minimized: boolean;
  accountId: string;
  lockedAccount: boolean;
  unlockIdentity?: boolean;
  to: string[];
  cc: string[];
  bcc: string[];
  showCcBcc: boolean;
  subject: string;
  body: string;
  bodyHtml?: string;
  attachments: Array<{
    id: string;
    name: string;
    sizeText: string;
    sizeBytes?: number;
    filePath?: string;
    mimeType?: string;
    status: "ready" | "uploading" | "failed";
    error?: string;
  }>;
  savedAt: string;
  scheduledAt?: string;
  scheduledAtUnixMs?: number;
  replyToMailId?: string;
  inlineAiOpen?: boolean;
  calendarInvite?: ComposeCalendarInput;
}
