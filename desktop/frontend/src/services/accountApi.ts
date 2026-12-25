import type {
  ConnectRequest,
  CreateLocalArchiveRequest,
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
import { accountFullSyncApi } from "./accountFullSyncApi";
import { accountOAuthApi } from "./accountOAuthApi";
import { inheritedProxy, type AccountProxy } from "./accountProxyApi";
import { mapAccountDTO, mapPresetToCatalog } from "./accountPresetMapper";
import type {
  AuthMode,
  EmailAccount,
  ProviderCatalogItem,
  ProviderId,
} from "../types/account";

export { mapAccountDTO };
export type {
  ConnectRequest,
  ConnectionTestReport,
  FlowStartResult,
  UpdateRequest,
};

export const accountApi = {
  ...accountOAuthApi,
  ...accountFullSyncApi,

  async listProviderPresets(): Promise<ProviderCatalogItem[]> {
    if (!isWailsDesktop()) return PROVIDER_CATALOG;
    const list = await AccountService.ListProviderPresets();
    return (list ?? []).filter((p) => p.id !== "imap").map(mapPresetToCatalog);
  },

  async resolveProviderByEmail(
    email: string,
    proxy?: AccountProxy,
  ): Promise<ProviderPreset | null> {
    return isWailsDesktop()
      ? AccountService.ResolveProviderWithProxy(email, proxy ?? inheritedProxy)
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
          ["dns", "检查服务器地址和连接", 18, "连接正常"],
          ["tls", "验证安全证书", 42, "安全连接已建立"],
          ["imap", "收件服务器登录", 95, "已识别 6 个文件夹"],
          ["smtp", "发件服务器登录", 76, "发件通道正常"],
        ] as const);
    return {
      ok: true,
      summary: en
        ? "Preview mode: 4-step connection check simulated"
        : "预览模式：模拟 4 步连接检查",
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

  async createLocalArchiveAccount(
    req: CreateLocalArchiveRequest,
  ): Promise<EmailAccount> {
    if (!isWailsDesktop()) {
      const en = getCurrentLanguage() === "en-US";
      const id = `acc-local-${Date.now()}`;
      return {
        ...INITIAL_ACCOUNTS[0],
        id,
        name: req.name,
        shortTag: req.name.slice(0, 10),
        email: req.email?.trim() || `${id}@archive.local`,
        provider: "local-archive",
        providerLabel: en ? "Local archive" : "本地归档",
        protocol: "local",
        authMode: "local",
        sendMode: "receive-only",
        status: "connected",
        unreadCount: 0,
        indexedEmails: 0,
        storageMb: 0,
        attachmentCacheMb: 0,
        lastSyncedAt: en ? "Local archive" : "本地归档",
        isDefault: false,
      };
    }
    return mapAccountDTO(await AccountService.CreateLocalArchiveAccount(req));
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
        signatureHtml: req.signatureHtml ?? base.signatureHtml ?? "",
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

  async reconnectSync(accountId = ""): Promise<void> {
    if (isWailsDesktop()) await AccountService.ReconnectSync(accountId);
  },

  async reconnectJmap(accountId: string): Promise<void> {
    if (isWailsDesktop()) await AccountService.ReconnectJMAP(accountId);
  },
};
