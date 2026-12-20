import * as ContactService from "../../bindings/omnimail/services/contactservice";
import { isWailsDesktop } from "../state/storageHelpers";
import type { ContactItem } from "../types/workspace";
import { sameGroup } from "../components/contacts/contactViews";

export type GroupAction =
  "create" | "rename" | "delete" | "add" | "move" | "remove";
export type GroupChange = {
  action: GroupAction;
  source?: string;
  target?: string;
  ids?: string[];
};

const demoNames = new Map<string, string[]>();
export async function listGroupNames(profileId: string): Promise<string[]> {
  if (isWailsDesktop())
    return (await ContactService.ListContactGroups(profileId)) ?? [];
  return (
    demoNames.get(profileId) ?? [
      "核心项目组",
      "设计评审",
      "财务与法务",
      "外部供应商",
    ]
  );
}

export async function editGroup(
  profileId: string,
  change: GroupChange,
  names: string[],
  contacts: ContactItem[],
) {
  const { action, ids = [] } = change;
  const source =
    names.find((name) => sameGroup(name, change.source ?? "")) ??
    change.source ??
    "";
  const target = (change.target ?? "").trim();
  if (isWailsDesktop()) {
    await ContactService.EditContactGroup(
      profileId,
      action,
      source,
      target,
      ids,
    );
    return;
  }
  if (action === "create" && names.some((name) => sameGroup(name, target))) {
    throw new Error("该分组名称已存在");
  }
  if (
    action === "rename" &&
    target !== source &&
    names.some((name) => sameGroup(name, target))
  ) {
    throw new Error("该分组名称已存在");
  }
  const next =
    action === "create"
      ? [...names, target]
      : names.flatMap((name) => {
          if (!sameGroup(name, source)) return name;
          if (action === "delete") return [];
          return action === "rename" ? target : name;
        });
  demoNames.set(profileId, next);
  const selected = new Set(ids);
  const updated = contacts.map((contact) => {
    const affected =
      action === "rename" || action === "delete"
        ? contact.groups.some((name) => sameGroup(name, source))
        : selected.has(contact.id);
    if (!affected) return contact;
    const groups = contact.groups.filter((name) => !sameGroup(name, source));
    if (target && !groups.some((name) => sameGroup(name, target))) {
      groups.push(target);
    }
    return { ...contact, groups };
  });
  return { names: next, contacts: updated };
}
