import type {
  ConnectRequest,
  EmailAccountDTO,
  UpdateRequest,
} from "../../bindings/omnimail/internal/accounts/models";
import type {
  ConnectionTestReport,
  ProviderPreset,
} from "../../bindings/omnimail/internal/mailproto/models";
import type { FlowStartResult } from "../../bindings/omnimail/internal/oauth/models";
import * as AccountService from "../../bindings/omnimail/services/accountservice";
import { INITIAL_ACCOUNTS } from "../data/accounts";
import { PROVIDER_CATALOG } from "../data/providers";
import { getCurrentLanguage } from "../i18n";
import { isWailsDesktop } from "../state/storageHelpers";
import { accountOAuthApi } from "./accountOAuthApi";
import { mapPresetToCatalog } from "./accountPresetMapper";
import type {
  AuthMode,
  EmailAccount,
  ProviderCatalogItem,
  ProviderId,
  ServerEndpoint,
} from "../types/account";
import { parseJmapPushState } from "../types/account";

export type {
  ConnectRequest,
  ConnectionTestReport,
  FlowStartResult,
  UpdateRequest,
};

export function mapAccountDTO(dto: EmailAccountDTO): EmailAccount {
  const sec = (s: string): ServerEndpoint["security"] =>
    s === "STARTTLS" || s === "NONE" ? s : "SSL/TLS";
  const winDays: 30 | 90 | 180 =
    dto.offlineWindowDays === 30 || dto.offlineWindowDays === 180
      ? dto.offlineWindowDays
      : 90;
  const st: EmailAccount["status"] =
    dto.status === "syncing" ||
    dto.status === "auth-expired" ||
    dto.status === "error"
      ? dto.status
      : "connected";
  return {
    id: dto.id,
    name: dto.name,
    shortTag: dto.shortTag,
    email: dto.email,
    provider: (dto.provider || "imap") as ProviderId,
    providerLabel: dto.providerLabel,
    authMode: (dto.authMode || "imap") as AuthMode,
    username: dto.username,
    certFingerprint: dto.certFingerprint,
    protocol: dto.protocol === "jmap" ? "jmap" : "imap",
    jmapSessionUrl: dto.jmapSessionUrl,
    jmapPushState: parseJmapPushState(dto.jmapPushState),
    jmapEmailState: dto.jmapEmailState,
    status: st,
    sendMode:
      dto.sendMode === "graph" ||
      dto.sendMode === "jmap" ||
      dto.sendMode === "gmail_api" ||
      dto.sendMode === "receive-only"
        ? dto.sendMode
        : "smtp",
    lastError: st === "connected" ? "" : (dto.lastError ?? ""),
    unreadCount: dto.unreadCount ?? 0,
    lastSyncedAt: dto.lastSyncedAt || "尚未同步",
    senderName: dto.senderName,
    replyTo: dto.replyTo,
    signature: dto.signature,
    imap: { ...dto.imap, security: sec(dto.imap.security) },
    smtp: { ...dto.smtp, security: sec(dto.smtp.security) },
    imapIdle: dto.imapIdle,
    offlineWindowDays: winDays,
    indexedEmails: dto.indexedEmails ?? 0,
    storageMb: dto.storageMb ?? 0,
    attachmentCacheMb: dto.attachmentCacheMb ?? 0,
    isDefault: dto.isDefault,
  };
}

export const accountApi = {
  ...accountOAuthApi,

  async listProviderPresets(): Promise<ProviderCatalogItem[]> {
    if (!isWailsDesktop()) return PROVIDER_CATALOG;
    const list = await AccountService.ListProviderPresets();
    return (list ?? []).filter((p) => p.id !== "imap").map(mapPresetToCatalog);
  },

  async resolveProviderByEmail(email: string): Promise<ProviderPreset | null> {
    return isWailsDesktop()
      ? AccountService.ResolveProviderByEmail(email)
      : null;
  },

  async testConnection(req: ConnectRequest): Promise<ConnectionTestReport> {
    if (isWailsDesktop()) return AccountService.TestConnection(req);
    const en = getCurrentLanguage() === "en-US";
    const rows = en
      ? ([
          ["dns", "DNS & port check", 18, "Reachable"],
          ["tls", "TLS handshake", 42, "TLS 1.3 verified"],
          ["imap", "IMAP auth", 95, "6 folders found"],
          ["smtp", "SMTP auth", 76, "Ready"],
        ] as const)
      : ([
          ["dns", "DNS 与端口连通", 18, "端口可达"],
          ["tls", "TLS 安全握手", 42, "TLS 1.3 验证通过"],
          ["imap", "IMAP 认证", 95, "已识别 6 个文件夹"],
          ["smtp", "SMTP 认证", 76, "发件通道正常"],
        ] as const);
    return {
      ok: true,
      summary: en
        ? "Preview mode: 4-step handshake simulated"
        : "预览模式：四阶段连接模拟通过",
      discoveredMailboxes: 6,
      steps: rows.map(([stage, label, durationMs, detail]) => ({
        stage,
        label,
        ok: true,
        durationMs,
        detail,
      })),
    };
  },

  async addAccount(req: ConnectRequest): Promise<EmailAccount> {
    if (!isWailsDesktop()) {
      return {
        ...INITIAL_ACCOUNTS[0],
        id: `acc-${Date.now()}`,
        name: req.name || req.email,
        shortTag: req.shortTag || req.provider,
        email: req.email,
        provider: req.provider as ProviderId,
        protocol: req.protocol === "jmap" ? "jmap" : "imap",
        authMode: req.authMode as AuthMode,
        sendMode: req.protocol === "jmap" ? "jmap" : "smtp",
        jmapSessionUrl: req.jmapSessionUrl,
      };
    }
    return mapAccountDTO(await AccountService.AddAccount(req));
  },

  async listAccounts(): Promise<EmailAccount[]> {
    if (!isWailsDesktop()) return INITIAL_ACCOUNTS;
    return ((await AccountService.ListAccounts()) ?? []).map(mapAccountDTO);
  },

  async updateAccount(req: UpdateRequest): Promise<EmailAccount> {
    if (!isWailsDesktop()) {
      const base =
        INITIAL_ACCOUNTS.find((a) => a.id === req.id) ?? INITIAL_ACCOUNTS[0];
      return {
        ...base,
        id: req.id,
        name: req.name ?? base.name,
        shortTag: req.shortTag ?? base.shortTag,
        senderName: req.senderName ?? base.senderName,
        replyTo: req.replyTo ?? base.replyTo,
        signature: req.signature ?? base.signature,
        username: req.username ?? base.username,
        authMode: (req.authMode as AuthMode | undefined) ?? base.authMode,
        jmapSessionUrl: req.jmapSessionUrl ?? base.jmapSessionUrl,
        imapIdle: req.imapIdle ?? base.imapIdle,
      };
    }
    return mapAccountDTO(await AccountService.UpdateAccount(req));
  },

  async setDefaultAccount(accountId: string): Promise<void> {
    if (isWailsDesktop()) await AccountService.SetDefaultAccount(accountId);
  },

  async removeAccount(accountId: string): Promise<void> {
    if (isWailsDesktop()) await AccountService.RemoveAccount(accountId);
  },

  async triggerSync(accountId = ""): Promise<void> {
    if (isWailsDesktop()) await AccountService.TriggerSync(accountId);
  },

  async reconnectJmap(accountId: string): Promise<void> {
    if (isWailsDesktop()) await AccountService.ReconnectJMAP(accountId);
  },
};
