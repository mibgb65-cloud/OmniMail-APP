import type { FullSyncState } from "../types/fullSync.ts";
import type { FolderId } from "../types/mail.ts";

const ALLOWED_HISTORY_FOLDERS = new Set<string>([
  "inbox",
  "sent",
  "drafts",
  "archive",
  "spam",
  "trash",
  "snoozed",
  "starred",
  "outbox",
  "scheduled",
]);

const SYNCABLE_LIST_FOLDERS = new Set<string>([
  "inbox",
  "sent",
  "drafts",
  "archive",
  "spam",
  "trash",
]);

export type HistoryFoldersByAccount = Record<string, string[]>;

export interface RawMailDeltaInput {
  addedIds?: readonly string[];
  accountId?: string;
  historyFolders?: readonly string[];
  hasNormalDelta?: boolean;
}

export interface MailDeltaMeta {
  hasNormalDelta: boolean;
}

export interface HistoryScopeMatchContext {
  activeAccountId: string | null;
  activeFolder: FolderId;
  activeLabelId: string | null;
  advAccountId?: string;
  hasSearchCriteria?: boolean;
}

function isValidToken(value: unknown): value is string {
  return (
    typeof value === "string" &&
    value.length > 0 &&
    value.length <= 128 &&
    value.trim() === value
  );
}

function hasValidTokens(value: unknown): boolean {
  return Array.isArray(value) && value.some(isValidToken);
}

export function parseMailDeltaEvent(payload: unknown): RawMailDeltaInput {
  if (!payload || typeof payload !== "object") {
    return { addedIds: [], hasNormalDelta: true };
  }
  const obj = payload as Record<string, unknown>;
  const addedIds = Array.isArray(obj.addedIds)
    ? obj.addedIds.filter(isValidToken)
    : [];
  const hasUpdatedOrRemoved =
    hasValidTokens(obj.updatedIds) || hasValidTokens(obj.removedIds);
  const accountId = isValidToken(obj.accountId) ? obj.accountId : undefined;
  const historySet = new Set<string>();
  if (Array.isArray(obj.historyFolders)) {
    for (const raw of obj.historyFolders) {
      if (typeof raw !== "string") continue;
      const folder = raw.trim().toLowerCase();
      if (ALLOWED_HISTORY_FOLDERS.has(folder)) {
        historySet.add(folder);
      }
    }
  }
  const hasNormalDelta =
    addedIds.length > 0 || hasUpdatedOrRemoved || historySet.size === 0;
  return {
    addedIds,
    hasNormalDelta,
    ...(accountId ? { accountId } : {}),
    ...(historySet.size > 0 ? { historyFolders: [...historySet] } : {}),
  };
}

export function mergeHistoryFolders(
  target: Map<string, Set<string>>,
  accountId: string | undefined,
  folders: readonly string[] | undefined,
): void {
  if (!folders || folders.length === 0) return;
  const key = accountId && accountId.trim() ? accountId.trim() : "*";
  let set = target.get(key);
  for (const raw of folders) {
    const folder = raw.trim().toLowerCase();
    if (!ALLOWED_HISTORY_FOLDERS.has(folder)) continue;
    if (!set) {
      set = new Set<string>();
      target.set(key, set);
    }
    set.add(folder);
  }
}

export function snapshotHistoryFolders(
  source: ReadonlyMap<string, ReadonlySet<string>>,
): HistoryFoldersByAccount {
  const out: HistoryFoldersByAccount = {};
  for (const [accountId, folders] of source.entries()) {
    if (folders.size > 0) {
      out[accountId] = [...folders];
    }
  }
  return out;
}

export function hasHistoryDelta(
  historyByAccount?: HistoryFoldersByAccount,
): boolean {
  if (!historyByAccount) return false;
  for (const folders of Object.values(historyByAccount)) {
    if (folders.length > 0) return true;
  }
  return false;
}

export function isHistoryDeltaRelevantToScope(
  historyByAccount: HistoryFoldersByAccount | undefined,
  scope: HistoryScopeMatchContext,
): boolean {
  if (!historyByAccount) return false;
  const scopedAccountId =
    scope.activeAccountId ||
    (scope.advAccountId && scope.advAccountId !== "all"
      ? scope.advAccountId
      : null);

  const matched = new Set<string>();
  if (scopedAccountId) {
    for (const folder of historyByAccount[scopedAccountId] ?? []) {
      matched.add(folder);
    }
    for (const folder of historyByAccount["*"] ?? []) {
      matched.add(folder);
    }
  } else {
    for (const folders of Object.values(historyByAccount)) {
      for (const folder of folders) matched.add(folder);
    }
  }
  if (matched.size === 0) return false;

  const isCrossFolder =
    scope.activeLabelId !== null ||
    scope.activeFolder === "starred" ||
    (scope.activeFolder as string) === "all" ||
    Boolean(scope.hasSearchCriteria);
  if (isCrossFolder) return true;

  return matched.has(scope.activeFolder);
}

export function isFolderHistorySyncRunning(
  byAccount: ReadonlyMap<string, FullSyncState> | undefined,
  scope: {
    activeAccountId: string | null;
    activeFolder: FolderId;
    activeLabelId: string | null;
    hasSearchCriteria?: boolean;
  },
): boolean {
  if (!byAccount || byAccount.size === 0) return false;
  if (scope.activeLabelId !== null || scope.hasSearchCriteria) return false;
  if (!SYNCABLE_LIST_FOLDERS.has(scope.activeFolder)) return false;

  const matchesState = (st?: FullSyncState): boolean => {
    if (!st || st.state !== "running") return false;
    const current = st.currentFolder || "inbox";
    return current === scope.activeFolder;
  };

  if (scope.activeAccountId) {
    return matchesState(byAccount.get(scope.activeAccountId));
  }
  for (const st of byAccount.values()) {
    if (matchesState(st)) return true;
  }
  return false;
}
