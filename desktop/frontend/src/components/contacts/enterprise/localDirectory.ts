import type { Member } from "../../../services/enterpriseDirectory";
import type { BlacklistEntry, ContactItem } from "../../../types/workspace";
import { groupKey } from "../contactViews";
import { alreadyIncluded, type Recipient } from "./recipients";

export type LocalMember = Member & { groups: string[] };
export type GroupSuggestion = { group: string; members: Recipient[] };

export function blockedRecipient(blacklist: BlacklistEntry[] = []) {
  const addresses = new Set<string>();
  const domains = new Set<string>();
  for (const entry of blacklist) {
    const target = entry.target.trim().toLowerCase();
    if (entry.kind === "domain") domains.add(target);
    else addresses.add(target);
  }
  return (email: string) => {
    const address = email.trim().toLowerCase();
    if (addresses.has(address)) return true;
    if (!domains.size) return false;
    const parts = address.slice(address.lastIndexOf("@") + 1).split(".");
    return parts.some((_, i) => domains.has(parts.slice(i).join(".")));
  };
}

export function localDirectory(
  contacts: ContactItem[],
  blacklist?: BlacklistEntry[],
) {
  const blocked = blockedRecipient(blacklist);
  const people: LocalMember[] = [];
  for (const c of contacts) {
    const email = c.email.trim().toLowerCase();
    if (!/^[^\s@,;，；<>]+@[^\s@,;，；<>]+\.[^\s@,;，；<>]+$/.test(email))
      continue;
    people.push({
      email,
      name: c.name || email,
      aliases: c.alternateEmails,
      groups: c.groups ?? [],
      department: c.company,
      title: c.title,
      phone: c.phone ?? "",
      mobile: "",
      fax: "",
      pinyin: "",
      blocked: c.blocked || blocked(email),
    });
  }
  return people;
}

export function groupSuggestions(
  contacts: LocalMember[],
  query: string,
  used: Set<string>,
  localize: (group: string) => string,
) {
  const matches = new Map<string, GroupSuggestion>();
  const search = groupKey(query);
  if (!search) return [];
  const included = new Set(used);
  for (const member of contacts) {
    if (member.blocked || alreadyIncluded(member, included)) continue;
    const seen = new Set<string>();
    for (const raw of member.groups) {
      const key = groupKey(raw);
      if (!key || seen.has(key)) continue;
      seen.add(key);
      const group = raw.trim();
      if (!key.includes(search) && !groupKey(localize(group)).includes(search))
        continue;
      const suggestion = matches.get(key) ?? { group, members: [] };
      suggestion.members.push(member);
      matches.set(key, suggestion);
    }
    included.add(member.email);
    for (const alias of member.aliases ?? []) included.add(alias.toLowerCase());
  }
  return Array.from(matches.values())
    .sort(
      (a, b) =>
        Number(groupKey(localize(b.group)) === search) -
        Number(groupKey(localize(a.group)) === search),
    )
    .slice(0, 3);
}
