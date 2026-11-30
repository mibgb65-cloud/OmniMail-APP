import type { ProviderPreset } from "../../bindings/omnimail/internal/mailproto/models";
import { findProviderCatalogItem } from "../data/providers";
import type {
  AuthMode,
  ProviderCatalogItem,
  ProviderId,
} from "../types/account";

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
