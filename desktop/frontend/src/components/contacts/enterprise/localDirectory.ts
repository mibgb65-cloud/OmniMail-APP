import type { Member } from "../../../services/enterpriseDirectory";
import type { BlacklistEntry, ContactItem } from "../../../types/workspace";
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
  const matches = new Map<string, Recipient[]>();
  if (!query) return [];
  const included = new Set(used);
  for (const member of contacts) {
    if (member.blocked || alreadyIncluded(member, included)) continue;
    for (const group of new Set(member.groups)) {
      if (
        !group.toLowerCase().includes(query) &&
        !localize(group).toLowerCase().includes(query)
      )
        continue;
      const members = matches.get(group) ?? [];
      members.push(member);
      matches.set(group, members);
    }
    included.add(member.email);
    for (const alias of member.aliases ?? []) included.add(alias.toLowerCase());
  }
  return Array.from(matches, ([group, members]) => ({ group, members }))
    .sort(
      (a, b) =>
        Number(localize(b.group).toLowerCase() === query) -
        Number(localize(a.group).toLowerCase() === query),
    )
    .slice(0, 3);
}
