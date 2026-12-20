import { getAccountsCollapseStorageKey } from "./useSidebarAccountsCollapse";
import { useState } from "react";
import { isCloudId } from "../../state/cloudFolders";
import type { FolderId } from "../../types/mail";

function readCollapsed(key: string): Set<string> {
  try {
    const ids: unknown = JSON.parse(localStorage.getItem(key) ?? "[]");
    if (Array.isArray(ids))
      return new Set(ids.filter((id) => typeof id === "string"));
  } catch {
    // 存储不可用时仍可在本次会话内折叠。
  }
  return new Set();
}

export function useAccountFolderExpansion(
  profileId: string,
  accountId: string | null,
  folder: FolderId,
) {
  const key = getAccountsCollapseStorageKey(profileId) + ".folders";
  const [collapsed, setCollapsed] = useState(() => readCollapsed(key));
  const [previousKey, setPreviousKey] = useState(key);
  const current = accountId && folder && isCloudId(folder) ? folder : null;
  const [previousFolder, setPreviousFolder] = useState<FolderId | null>(null);
  if (previousKey !== key) {
    setPreviousKey(key);
    setCollapsed(readCollapsed(key));
    setPreviousFolder(null);
  } else if (current !== previousFolder) {
    setPreviousFolder(current);
    // 从图标栏打开目录时显示其归属，随后允许手动收起。
    if (current && accountId && collapsed.has(accountId)) {
      const next = new Set(collapsed);
      next.delete(accountId);
      setCollapsed(next);
    }
  }

  function setExpanded(id: string, expanded: boolean) {
    const next = new Set(collapsed);
    if (expanded) next.delete(id);
    else next.add(id);
    setCollapsed(next);
    try {
      localStorage.setItem(key, JSON.stringify([...next]));
    } catch {
      // 保留内存中的选择。
    }
  }
  return { collapsed, setExpanded };
}
