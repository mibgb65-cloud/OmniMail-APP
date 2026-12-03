import { useCallback, useEffect, useState } from "react";

const STORAGE_PREFIX = "omnimail.sidebar.accountsCollapsed.v1.";
const COLLAPSE_SYNC_EVENT = "omnimail:sidebar-accounts-collapse";

interface CollapseSyncDetail {
  profileId: string;
  collapsed: boolean;
}

export function getAccountsCollapseStorageKey(
  profileId: string | null | undefined,
): string {
  return `${STORAGE_PREFIX}${profileId || "default"}`;
}

function readAccountsCollapsed(profileId: string): boolean {
  if (typeof window === "undefined") return false;
  try {
    const raw = window.localStorage.getItem(
      getAccountsCollapseStorageKey(profileId),
    );
    return raw === "1" || raw === "true";
  } catch {
    return false;
  }
}

function writeAccountsCollapsed(profileId: string, collapsed: boolean): void {
  if (typeof window === "undefined") return;
  try {
    window.localStorage.setItem(
      getAccountsCollapseStorageKey(profileId),
      collapsed ? "1" : "0",
    );
  } catch {
    // 忽略无存储权限环境（隐私模式 / 受限测试环境）
  }
}

export function useSidebarAccountsCollapse(
  profileId: string | null | undefined,
  onCollapsedChange?: (collapsed: boolean) => void,
) {
  const scopeId = profileId || "default";
  const [prevScope, setPrevScope] = useState(scopeId);
  const [isCollapsed, setIsCollapsed] = useState(() =>
    readAccountsCollapsed(scopeId),
  );

  // 切换空间时仅读取一次新空间的持久化值，避免后续重渲染重复访问 localStorage
  if (prevScope !== scopeId) {
    setPrevScope(scopeId);
    setIsCollapsed(readAccountsCollapsed(scopeId));
  }

  useEffect(() => {
    if (typeof window === "undefined") return;
    const handleSync = (event: Event) => {
      const detail = (event as CustomEvent<CollapseSyncDetail>).detail;
      if (!detail || detail.profileId !== scopeId) return;
      const next = Boolean(detail.collapsed);
      setIsCollapsed(next);
      onCollapsedChange?.(next);
    };
    window.addEventListener(COLLAPSE_SYNC_EVENT, handleSync);
    return () => window.removeEventListener(COLLAPSE_SYNC_EVENT, handleSync);
  }, [onCollapsedChange, scopeId]);

  const setCollapsed = useCallback(
    (next: boolean) => {
      writeAccountsCollapsed(scopeId, next);
      setIsCollapsed(next);
      onCollapsedChange?.(next);
      if (typeof window !== "undefined") {
        window.dispatchEvent(
          new CustomEvent<CollapseSyncDetail>(COLLAPSE_SYNC_EVENT, {
            detail: { profileId: scopeId, collapsed: next },
          }),
        );
      }
    },
    [onCollapsedChange, scopeId],
  );

  const toggleCollapsed = useCallback(() => {
    setCollapsed(!isCollapsed);
  }, [isCollapsed, setCollapsed]);

  return { isCollapsed, setCollapsed, toggleCollapsed };
}
