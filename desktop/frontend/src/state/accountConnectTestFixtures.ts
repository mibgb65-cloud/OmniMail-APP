import type {
  ConnectRequest,
  ConnectionTestReport,
} from "../services/backendClient.ts";
import type { EmailAccount } from "../types/account.ts";
import type {
  ManualImapDraftSnapshot,
  ProviderGuideDraftSnapshot,
} from "./accountConnectTasks.ts";

export const makeBaseAccount = (
  overrides: Partial<EmailAccount> = {},
): EmailAccount =>
  ({
    id: "acc-1",
    name: "QQ",
    shortTag: "QQ",
    email: "demo@qq.com",
    provider: "qq",
    providerLabel: "QQ 邮箱",
    authMode: "authcode",
    status: "connected",
    unreadCount: 0,
    lastSyncedAt: "尚未同步",
    senderName: "demo",
    replyTo: "",
    signature: "",
    imap: { host: "imap.qq.com", port: 993, security: "SSL/TLS" },
    smtp: { host: "smtp.qq.com", port: 465, security: "SSL/TLS" },
    imapIdle: true,
    offlineWindowDays: 90,
    indexedEmails: 0,
    storageMb: 0,
    attachmentCacheMb: 0,
    ...overrides,
  }) as EmailAccount;

export const makeQqDraft = (): ProviderGuideDraftSnapshot => ({
  kind: "provider-guide",
  provider: "qq",
  email: "Demo@QQ.com",
  accountName: "工作 QQ",
  userEditedName: true,
  detectedMx: null,
  secret: "abcd1234efgh5678",
  imapHost: "imap.qq.com",
  imapPort: 993,
  smtpHost: "smtp.qq.com",
  smtpPort: 465,
});

export const makeManualDraft = (): ManualImapDraftSnapshot => ({
  kind: "manual-imap",
  form: {
    displayName: "内网邮局",
    email: "ops@corp.local",
    password: "super-secret-password",
    imapHost: "mail.corp.local",
    imapPort: "993",
    smtpHost: "mail.corp.local",
    smtpPort: "465",
    security: "SSL/TLS",
  },
  detectedProvider: "imap",
  detectedMx: null,
  userEditedName: true,
  pinCert: false,
  detectedCert: "",
});

export const makeConnectReq = (
  email: string,
  secret: string,
  provider = "qq",
): ConnectRequest => ({
  name: "工作邮箱",
  shortTag: "工作邮箱",
  email,
  provider,
  authMode: provider === "imap" ? "imap" : "authcode",
  secret,
  senderName: email.split("@")[0] ?? "user",
  imapHost: "imap.example.com",
  imapPort: 993,
  imapSecurity: "SSL/TLS",
  smtpHost: "smtp.example.com",
  smtpPort: 465,
  smtpSecurity: "SSL/TLS",
});

export const makeProbeReport = (
  overrides: Partial<ConnectionTestReport> = {},
): ConnectionTestReport => ({
  ok: true,
  summary: "OK",
  discoveredMailboxes: 6,
  steps: [],
  ...overrides,
});
