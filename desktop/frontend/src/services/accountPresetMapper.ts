import type { EmailAccountDTO } from "../../bindings/omnimail/internal/accounts/models";
import type { ProviderPreset } from "../../bindings/omnimail/internal/mailproto/models";
import { findProviderCatalogItem } from "../data/providers";
import type {
  AuthMode,
  EmailAccount,
  ProviderCatalogItem,
  ProviderId,
  ServerEndpoint,
} from "../types/account";
import { parseJmapPushState } from "../types/account";

export function mapAccountDTO(dto: EmailAccountDTO): EmailAccount {
  const sec = (s: string): ServerEndpoint["security"] =>
    s === "STARTTLS" || s === "NONE" ? s : "SSL/TLS";
  const winDays: EmailAccount["offlineWindowDays"] =
    dto.offlineWindowDays === 0 ||
    dto.offlineWindowDays === 30 ||
    dto.offlineWindowDays === 180 ||
    dto.offlineWindowDays === 365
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
    protocol:
      dto.protocol === "jmap"
        ? "jmap"
        : dto.protocol === "local" || dto.provider === "local-archive"
          ? "local"
          : "imap",
    proxyMode:
      dto.proxyMode === "custom" || dto.proxyMode === "off"
        ? dto.proxyMode
        : "inherit",
    proxyProtocol:
      dto.proxyProtocol === "https" || dto.proxyProtocol === "socks5"
        ? dto.proxyProtocol
        : dto.proxyProtocol === "http"
          ? "http"
          : undefined,
    proxyAddress: dto.proxyAddress || undefined,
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
    signatureHtml: dto.signatureHtml ?? "",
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

export function mapPresetToCatalog(p: ProviderPreset): ProviderCatalogItem {
  const base = findProviderCatalogItem(p.id as ProviderId);
  const tone =
    p.badgeTone === "blue" ||
    p.badgeTone === "amber" ||
    p.badgeTone === "violet"
      ? p.badgeTone
      : "neutral";
  return {
    ...base,
    id: p.id as ProviderId,
    name: base.name || p.name,
    subtitle: base.subtitle || p.subtitle,
    badgeText: base.badgeText || p.badgeText,
    badgeTone: base.badgeTone || tone,
    authMode: p.authMode as AuthMode,
    protocol: p.protocol === "jmap" ? "jmap" : base.protocol,
    defaultJmapSessionUrl:
      p.defaultJmapSessionUrl ?? base.defaultJmapSessionUrl,
    officialIcon: base.officialIcon || p.officialIcon,
    guideTitle: base.guideTitle || p.guideTitle,
    guideSummary: base.guideSummary || p.guideSummary,
    steps: base.steps.length > 0 ? base.steps : (p.steps ?? []),
    defaultImapHost: p.defaultImapHost,
    defaultImapPort: p.defaultImapPort,
    defaultSmtpHost: p.defaultSmtpHost,
    defaultSmtpPort: p.defaultSmtpPort,
    note: p.note ?? base.note,
  };
}
