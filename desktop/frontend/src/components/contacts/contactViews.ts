import { useMemo } from "react";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import type { ContactItem } from "../../types/workspace";
import type { IconName } from "../common/Icon";

export function groupKey(name: string) {
  const value = name.trim();
  if (/^\p{ASCII}*$/u.test(value)) return value.toLowerCase();
  // 与 Go 的 EqualFold 一致，逐字符折叠末尾 ς 等变体。保留独立的点号 I 和多字符映射。
  let key = "";
  for (const letter of value) {
    const upper = letter.toUpperCase();
    if (letter === "ı" || letter === "İ") key += letter;
    else if (upper.length !== letter.length) key += letter.toLowerCase();
    else key += upper.toLowerCase();
  }
  return key;
}

export function sameGroup(a: string, b: string) {
  return groupKey(a) === groupKey(b);
}

export function useContactGroups() {
  const { workspace } = useApp();
  const { contacts = [], contactGroupNames = [] } = workspace;
  return useMemo(() => {
    const canonical = new Map<string, string>();
    for (const raw of contactGroupNames) {
      const name = raw.trim();
      const key = groupKey(name);
      if (key && !canonical.has(key)) canonical.set(key, name);
    }
    const counts = new Map<string, { name: string; count: number }>();
    for (const name of canonical.values()) {
      counts.set(groupKey(name), { name, count: 0 });
    }
    for (const contact of contacts) {
      const seen = new Set<string>();
      for (const raw of contact.groups) {
        const key = groupKey(raw);
        if (!key || seen.has(key)) continue;
        seen.add(key);
        const display = canonical.get(key) ?? raw.trim();
        if (!canonical.has(key)) canonical.set(key, display);
        const entry = counts.get(key) ?? { name: display, count: 0 };
        entry.count += 1;
        counts.set(key, entry);
      }
    }
    return Array.from(counts.values());
  }, [contacts, contactGroupNames]);
}

export const viewLabels = {
  all: "contacts.navAll",
  vip: "contacts.navVip",
  frequent: "contacts.navFrequent",
  recent: "contacts.navRecent",
  blacklist: "contacts.navBlacklist",
} as const;

export type ContactNavFilter = keyof typeof viewLabels;
export type ContactView = readonly [ContactNavFilter, string, number, IconName];

export function isFrequent(contact: ContactItem) {
  return contact.mailCount >= 20;
}

export function useContactViews(): ContactView[] {
  const { workspace } = useApp();
  const { contacts, blacklist } = workspace;
  const { t } = useI18n();
  const counts = useMemo(() => {
    let vip = 0;
    let frequent = 0;
    for (const contact of contacts) {
      if (contact.vip) vip++;
      if (isFrequent(contact)) frequent++;
    }
    return { vip, frequent };
  }, [contacts]);
  return [
    ["all", t(viewLabels.all), contacts.length, "users"],
    ["vip", t(viewLabels.vip), counts.vip, "star"],
    ["frequent", t(viewLabels.frequent), counts.frequent, "zap"],
    ["recent", t(viewLabels.recent), contacts.length, "clock"],
    ["blacklist", t(viewLabels.blacklist), blacklist.length, "ban"],
  ];
}
