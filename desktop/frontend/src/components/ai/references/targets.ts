import type { AgentWorkspaceSnapshot } from "../../../types/agent";
import type { IconName } from "../../common/Icon";
import { t } from "../../../i18n";

export interface ReferenceOption {
  kind: string;
  id: string;
  label: string;
  detail?: string;
  accountId?: string;
  mimeType?: string;
}
export function referenceKey(item: ReferenceOption) {
  return JSON.stringify([
    item.kind,
    item.id,
    ["calendar", "todo", "workbuddy"].includes(item.kind) ? item.accountId : "",
  ]);
}
export function isUploadImage(item: ReferenceOption) {
  return item.kind === "upload" && Boolean(item.mimeType?.startsWith("image/"));
}
export function uploadImageSrc(id: string) {
  return `/omnimail-upload/${encodeURIComponent(id)}`;
}
export const windows = [
  "mail",
  "chat",
  "contacts",
  "calendar",
  "todo",
  "drafts",
  "knowledge",
  "workbuddy",
  "muse",
] as const;
export function windowLabel(id: string) {
  const window = windows.find((x) => x === id) ?? "mail";
  return t(`collab.${window}`);
}
export function kindLabel(item: ReferenceOption) {
  const kinds = [
    "mail",
    "attachment",
    "draft",
    "date",
    "conversation",
    "peer",
    "contact",
    "calendar",
    "todo",
    "knowledge",
    "upload",
    "workbuddy",
    "muse",
    "window",
  ] as const;
  const key = kinds.find((k) => k === item.kind) ?? "window";
  return t(`collab.${key}`);
}
const icons: Record<string, IconName> = {
  mail: "mail",
  workbuddy: "mail",
  muse: "mail",
  attachment: "paperclip",
  chat: "chatBubble",
  conversation: "chatBubble",
  peer: "chatBubble",
  contact: "users",
  contacts: "users",
  calendar: "calendar",
  date: "calendar",
  todo: "checkCircle",
  draft: "pen",
  drafts: "pen",
  knowledge: "folder",
  upload: "upload",
};
export const referenceIcon = (item: ReferenceOption) =>
  isUploadImage(item)
    ? "image"
    : (icons[item.kind === "window" ? item.id : item.kind] ?? "workspace");
export function referenceSnapshot(
  current: AgentWorkspaceSnapshot,
  items: ReferenceOption[],
): AgentWorkspaceSnapshot {
  if (!items.length) return { ...current };
  const first = items[0];
  const screen =
    first.kind === "window"
      ? first.id
      : ((
          {
            attachment: "mail",
            contact: "contacts",
            conversation: "chat",
            peer: "chat",
            date: "calendar",
            draft: "drafts",
            upload: "mail",
          } as Record<string, string>
        )[first.kind] ?? first.kind);
  return {
    profileId: current.profileId,
    screen,
    selectedMailId: items.find((x) => x.kind === "mail")?.id,
    selectedPeerEmail: items.find((x) => x.kind === "peer")?.id,
    selectedCalendarDate: items.find((x) => x.kind === "date")?.id,
    references: items.map(({ kind, id, accountId }) => ({
      kind,
      id,
      ...(accountId ? { accountId } : {}),
    })),
  };
}

export function activeMention(value: string, end: number) {
  const part = value.slice(0, end);
  const at = Math.max(part.lastIndexOf("@"), part.lastIndexOf("＠"));
  if (at < 0 || /[a-zA-Z0-9_.+%-]/.test(part.charAt(at - 1))) return;
  const query = part.slice(at + 1);
  if (/[\n\r@＠]/.test(query) || Array.from(query).length > 128) return;
  return { start: at, end, query };
}
