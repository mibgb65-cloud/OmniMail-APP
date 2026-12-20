import type { Member } from "../../../services/enterpriseDirectory";
import type { ContactItem } from "../../../types/workspace";
import { parseMailAddressDisplay } from "../../../utils/agentMailFormat";

export type RecipientField = "to" | "cc" | "bcc";
export type Recipient = Pick<Member, "email" | "name"> & {
  department?: string;
  vip?: boolean;
  aliases?: string[] | null;
};

export function alreadyIncluded(person: Recipient, used: Set<string>) {
  return (
    used.has(person.email.toLowerCase()) ||
    !!person.aliases?.some((a) => used.has(a.toLowerCase()))
  );
}

export function listDepartments(person: Member) {
  return person.department.split(" · ").filter(Boolean);
}

export function recipientValue(person: Recipient) {
  // 兼容发件端按逗号拆分收件人的逻辑，带地址分隔符的显示名只使用邮箱。
  const name = person.name.trim();
  if (!name || /[\r\n,;，；<>@:\\"()[\]]/.test(name)) return person.email;
  return name + " <" + person.email + ">";
}

export function recipientEmails(tokens: string[]) {
  return new Set(
    tokens.map((token) => parseMailAddressDisplay(token).email.toLowerCase()),
  );
}

export function combineSuggestions(
  personal: ContactItem[],
  enterprise: Member[],
  used: Set<string>,
) {
  const candidates = new Map<string, Recipient>();
  const local = personal
    .filter((person) => !person.blocked)
    .map((person) => ({ ...person, aliases: person.alternateEmails }));
  const fromDirectory = enterprise.filter((person) => !person.blocked);
  const byEmail = new Map(fromDirectory.map((m) => [m.email, m]));
  const aliases = new Set(fromDirectory.flatMap((m) => m.aliases ?? []));
  // 高频个人联系人靠前，企业候选也能出现在首屏。
  for (const person of [
    ...local.slice(0, 3),
    ...fromDirectory,
    ...local.slice(3),
  ]) {
    const address = person.email.toLowerCase();
    if (aliases.has(address) || candidates.has(address)) continue;
    const match = byEmail.get(address);
    const candidate =
      match && match !== person
        ? {
            ...person,
            aliases: [...(person.aliases ?? []), ...(match.aliases ?? [])],
            department: match.department,
          }
        : person;
    if (alreadyIncluded(candidate, used)) continue;
    candidates.set(address, candidate);
    if (candidates.size === 6) break;
  }
  return Array.from(candidates.values());
}
