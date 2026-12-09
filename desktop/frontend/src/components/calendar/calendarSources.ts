import type { EmailAccount, ProviderId } from "../../types/account";
import type { LanguageCode } from "../../types/settings";
import {
  extractEmailLocalPart,
  resolveSidebarAccountTitle,
} from "../../utils/accountDisplay";
import { eventSourceBucket, type CalendarEvent } from "./calendarEvents";

export interface CalendarLayerItem {
  id: string;
  label: string;
  tooltip: string;
  swatch: string;
  count: number;
  isSpecial?: boolean;
}

const PROVIDER_SWATCHES: Partial<Record<ProviderId, string>> = {
  gmail: "#ef4444",
  outlook: "#2563eb",
  qq: "#0284c7",
  netease: "#dc2626",
  netease_exmail: "#dc2626",
  fastmail: "#0ea5e9",
  jmap: "#0284c7",
  icloud: "#3b82f6",
  yahoo: "#7c3aed",
  nevermail: "#16a34a",
  yandex: "#f97316",
  linuxdo: "#0f766e",
  tencent_exmail: "#2563eb",
  aliyun_exmail: "#ea580c",
  feishu: "#0284c7",
  mail263: "#1d4ed8",
  zoho_exmail: "#ca8a04",
  imap: "#16a34a",
};

const FALLBACK_PALETTE = [
  "#2563eb",
  "#0284c7",
  "#16a34a",
  "#d97706",
  "#7c3aed",
  "#dc2626",
];

export function buildCalendarLayers(
  accounts: EmailAccount[],
  items: CalendarEvent[],
  lang: LanguageCode,
  aiLabel: string,
  manualLabel: string,
): { accountLayers: CalendarLayerItem[]; specialLayers: CalendarLayerItem[] } {
  const counts = new Map<string, number>();
  for (const ev of items) {
    const bucket = eventSourceBucket(ev);
    counts.set(bucket, (counts.get(bucket) ?? 0) + 1);
  }

  const titleFreq = new Map<string, number>();
  const titles = accounts.map((acc) => resolveSidebarAccountTitle(acc, lang));
  for (const title of titles) {
    titleFreq.set(title, (titleFreq.get(title) ?? 0) + 1);
  }

  const accountLayers: CalendarLayerItem[] = accounts.map((acc, idx) => {
    const baseTitle = titles[idx];
    const local = extractEmailLocalPart(acc.email);
    const needSuffix =
      (titleFreq.get(baseTitle) ?? 0) > 1 &&
      local &&
      !baseTitle.toLowerCase().includes(local);
    const label = needSuffix ? `${baseTitle} · ${local}` : baseTitle;
    return {
      id: acc.id,
      label,
      tooltip: acc.email ? `${baseTitle} · ${acc.email}` : baseTitle,
      swatch:
        PROVIDER_SWATCHES[acc.provider] ??
        FALLBACK_PALETTE[idx % FALLBACK_PALETTE.length],
      count: counts.get(acc.id) ?? 0,
    };
  });

  const specialLayers: CalendarLayerItem[] = [
    {
      id: "ai_extracted",
      label: aiLabel,
      tooltip: aiLabel,
      swatch: "#6366f1",
      count: counts.get("ai_extracted") ?? 0,
      isSpecial: true,
    },
    {
      id: "manual",
      label: manualLabel,
      tooltip: manualLabel,
      swatch: "#10b981",
      count: counts.get("manual") ?? 0,
      isSpecial: true,
    },
  ];
  return { accountLayers, specialLayers };
}

export function partitionAccountLayers(
  accountLayers: CalendarLayerItem[],
  hidden: string[],
  expanded: boolean,
  defaultLimit = 4,
): { visibleAccounts: CalendarLayerItem[]; collapsedCount: number } {
  if (expanded || accountLayers.length <= defaultLimit) {
    return { visibleAccounts: accountLayers, collapsedCount: 0 };
  }
  const prioritized = [...accountLayers].sort((a, b) => {
    const aActive = Number(a.count > 0 || hidden.includes(a.id));
    const bActive = Number(b.count > 0 || hidden.includes(b.id));
    if (aActive !== bActive) return bActive - aActive;
    return b.count - a.count;
  });
  const keepCount = Math.max(
    defaultLimit,
    prioritized.filter((it) => it.count > 0 || hidden.includes(it.id)).length,
  );
  const visibleIds = new Set(
    prioritized.slice(0, keepCount).map((it) => it.id),
  );
  const visibleAccounts = accountLayers.filter((it) => visibleIds.has(it.id));
  return {
    visibleAccounts,
    collapsedCount: Math.max(0, accountLayers.length - visibleAccounts.length),
  };
}

export function resolveEventSourceTag(
  ev: CalendarEvent,
  accounts: EmailAccount[],
  lang: LanguageCode,
  aiShort: string,
  localShort: string,
): string {
  if (ev.source === "ai_extracted" || ev.source === "agent") return aiShort;
  if (ev.source === "manual") return localShort;
  const acc = accounts.find((a) => a.id === ev.accountId);
  return acc ? resolveSidebarAccountTitle(acc, lang) : "Mail";
}
