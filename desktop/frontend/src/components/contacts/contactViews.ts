import { useMemo } from "react";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import type { ContactItem } from "../../types/workspace";
import type { IconName } from "../common/Icon";

export function useContactGroups() {
  const { workspace } = useApp();
  const { contacts = [], contactGroupNames = [] } = workspace;
  return useMemo(() => {
    const counts = new Map<string, number>(
      contactGroupNames.map((name) => [name, 0]),
    );
    for (const contact of contacts) {
      for (const name of new Set(contact.groups)) {
        if (name.trim()) counts.set(name, (counts.get(name) ?? 0) + 1);
      }
    }
    return Array.from(counts, ([name, count]) => ({ name, count }));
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
