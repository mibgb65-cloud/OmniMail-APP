import type { Folder } from "../../bindings/omnimail/internal/mailfolders/models";
import { isLocalArchiveAccount, type EmailAccount } from "../types/account.ts";
import type { FolderId } from "../types/mail";

export type CloudFolder = Folder & { id: `imap:${string}` };
export const isCloudId = (id: string): id is CloudFolder["id"] =>
  id.startsWith("imap:");
export const canUseFolders = (a: EmailAccount) =>
  !isLocalArchiveAccount(a) && a.protocol !== "jmap";
export const canManageFolders = (a: EmailAccount, folders?: CloudFolder[]) =>
  canUseFolders(a) ||
  isLocalArchiveAccount(a) ||
  Boolean(folders?.some((f) => f.localOnly && f.accountId === a.id));
export function folderAccountName(account: EmailAccount) {
  return isLocalArchiveAccount(account) ? account.name : account.email;
}

export function folderPath(f: Pick<CloudFolder, "path" | "delimiter">) {
  return f.delimiter ? f.path.split(f.delimiter).join(" / ") : f.path;
}
export function folderName(f: CloudFolder) {
  return f.delimiter ? f.path.split(f.delimiter).at(-1) || f.path : f.path;
}
export type FolderNode = { folder: CloudFolder; children: FolderNode[] };

export function folderTree(list: CloudFolder[]) {
  const nodes = new Map<string, FolderNode>();
  const roots: FolderNode[] = [];
  const key = (folder: CloudFolder, path: string) =>
    JSON.stringify([
      folder.accountId,
      folder.delimiter ? path.split(folder.delimiter) : [path],
    ]);
  for (const folder of list) {
    const id = key(folder, folder.path);
    if (!nodes.has(id) || !folder.localOnly)
      nodes.set(id, { folder, children: [] });
  }
  for (const node of nodes.values()) {
    const { path, delimiter } = node.folder;
    const pos = delimiter ? path.lastIndexOf(delimiter) : -1;
    const parent =
      pos > 0 ? nodes.get(key(node.folder, path.slice(0, pos))) : null;
    if (parent) parent.children.push(node);
    else roots.push(node);
  }
  return roots;
}

export function findFolder(list: CloudFolder[] | undefined, id: FolderId) {
  return isCloudId(id) ? list?.find((f) => f.id === id) : undefined;
}
