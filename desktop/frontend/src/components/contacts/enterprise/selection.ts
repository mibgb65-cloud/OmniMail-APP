import type { Member } from "../../../services/enterpriseDirectory";
import type { ComposeDraftState } from "../../../types/settings";
import type { LocalMember } from "./localDirectory";
import {
  alreadyIncluded,
  recipientEmails,
  recipientValue,
  type RecipientField,
} from "./recipients";

export const fields = ["to", "cc", "bcc"] as const;
export type Selection = Map<string, RecipientField>;
export type Addresses = Pick<ComposeDraftState, RecipientField>;

export function usedAddresses(draft?: Addresses | null) {
  return recipientEmails(draft ? fields.flatMap((field) => draft[field]) : []);
}

// 同一主地址在两个来源可有不同的备用邮箱，按地址合并身份，保留各自的展示资料。
export function linkAddresses(localRows: LocalMember[], companyRows: Member[]) {
  const links = new Map<string, Set<string>>();
  const blocked = new Set<string>();
  for (const member of [...companyRows, ...localRows]) {
    if (member.blocked) blocked.add(member.email);
    const emails = [member.email, ...(member.aliases ?? [])].map((s) =>
      s.toLowerCase(),
    );
    if (emails.length === 1) continue;
    const linked = new Set(emails);
    for (const email of emails) {
      for (const other of links.get(email) ?? []) linked.add(other);
    }
    for (const email of linked) links.set(email, linked);
  }
  function connect<T extends Member>(person: T): T {
    const emails = links.get(person.email);
    if (!emails && !blocked.has(person.email)) return person;
    const aliases = Array.from(emails ?? []).filter((s) => s !== person.email);
    return {
      ...person,
      aliases,
      blocked: blocked.has(person.email) || aliases.some((s) => blocked.has(s)),
    };
  }
  const local = localRows.map(connect);
  const enterprise = companyRows.map(connect);
  return { local, enterprise, members: [...enterprise, ...local] };
}

// 按选择顺序重新核对最新名单和草稿，避免后台刷新后把已移除的成员或别名重复加入。
export function selectedPeople(
  members: Member[],
  selection: Selection,
  draft?: Addresses | null,
) {
  const byEmail = new Map(members.map((person) => [person.email, person]));
  const used = usedAddresses(draft);
  const people: Record<RecipientField, Member[]> = { to: [], cc: [], bcc: [] };
  const included: Selection = new Map();
  for (const [address, field] of selection) {
    const person = byEmail.get(address);
    if (!person || person.blocked || alreadyIncluded(person, used)) continue;
    used.add(person.email.toLowerCase());
    for (const alias of person.aliases ?? []) used.add(alias.toLowerCase());
    included.set(address, field);
    people[field].push(person);
  }
  return { people, included };
}

export function appendAddresses(
  members: Member[],
  selection: Selection,
  draft?: Addresses | null,
): Addresses {
  const { people } = selectedPeople(members, selection, draft);
  const addresses: Addresses = { to: [], cc: [], bcc: [] };
  for (const field of fields) {
    addresses[field] = [
      ...(draft?.[field] ?? []),
      ...people[field].map(recipientValue),
    ];
  }
  return addresses;
}
