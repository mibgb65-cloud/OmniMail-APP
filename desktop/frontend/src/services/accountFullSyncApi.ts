import type { FullSyncStateDTO } from "../../bindings/omnimail/internal/syncer/models";
import * as AccountService from "../../bindings/omnimail/services/accountservice";
import { INITIAL_ACCOUNTS } from "../data/accounts";
import { isWailsDesktop } from "../state/storageHelpers";
import { normalizeFullSyncStatus, type FullSyncState } from "../types/fullSync";

const previewFullSyncStates = new Map<string, FullSyncState>();

function ensurePreviewStates(): FullSyncState[] {
  for (const acc of INITIAL_ACCOUNTS) {
    if (!previewFullSyncStates.has(acc.id)) {
      previewFullSyncStates.set(acc.id, {
        accountId: acc.id,
        state: "idle",
        includeJunk: false,
        currentFolder: "",
        fetchedCount: 0,
        localSynced: acc.indexedEmails || 120,
        remoteTotal: Math.max((acc.indexedEmails || 120) + 280, 400),
        remainingMailboxes: 2,
      });
    }
  }
  return [...previewFullSyncStates.values()];
}

type ExtendedFullSyncStateDTO = FullSyncStateDTO & {
  currentFolderSynced?: number;
  currentFolderTotal?: number;
  phase?: string;
};

export function mapFullSyncStateDTO(dto: FullSyncStateDTO): FullSyncState {
  const ext = dto as ExtendedFullSyncStateDTO;
  return {
    accountId: dto.accountId,
    state: normalizeFullSyncStatus(dto.state),
    includeJunk: Boolean(dto.includeJunk),
    currentFolder: dto.currentFolder,
    currentFolderSynced:
      typeof ext.currentFolderSynced === "number"
        ? ext.currentFolderSynced
        : undefined,
    currentFolderTotal:
      typeof ext.currentFolderTotal === "number"
        ? ext.currentFolderTotal
        : undefined,
    phase: typeof ext.phase === "string" && ext.phase ? ext.phase : undefined,
    fetchedCount: dto.fetchedCount ?? 0,
    localSynced: dto.localSynced ?? 0,
    remoteTotal: dto.remoteTotal ?? 0,
    remainingMailboxes: dto.remainingMailboxes ?? 0,
    pendingBodies: dto.pendingBodies ?? 0,
    lastError: dto.lastError,
    startedAt: dto.startedAt,
    updatedAt: dto.updatedAt,
    completedAt: dto.completedAt,
  };
}

export const accountFullSyncApi = {
  async getFullSyncStates(): Promise<FullSyncState[]> {
    if (!isWailsDesktop()) return ensurePreviewStates();
    const list = await AccountService.GetFullSyncStates();
    return (list ?? []).map(mapFullSyncStateDTO);
  },

  async startFullHistorySync(
    accountId = "",
    includeJunk = false,
  ): Promise<FullSyncState[]> {
    if (!isWailsDesktop()) {
      const now = Date.now();
      for (const cur of ensurePreviewStates()) {
        if (accountId && cur.accountId !== accountId) continue;
        previewFullSyncStates.set(cur.accountId, {
          ...cur,
          state: "running",
          includeJunk,
          currentFolder: cur.currentFolder || "inbox",
          startedAt: cur.startedAt ?? now,
          updatedAt: now,
        });
      }
      return [...previewFullSyncStates.values()];
    }
    const list = await AccountService.StartFullHistorySync(
      accountId,
      includeJunk,
    );
    return (list ?? []).map(mapFullSyncStateDTO);
  },

  async pauseFullHistorySync(accountId = ""): Promise<FullSyncState[]> {
    if (!isWailsDesktop()) {
      const now = Date.now();
      for (const cur of ensurePreviewStates()) {
        if (accountId && cur.accountId !== accountId) continue;
        if (cur.state === "running") {
          previewFullSyncStates.set(cur.accountId, {
            ...cur,
            state: "paused",
            updatedAt: now,
          });
        }
      }
      return [...previewFullSyncStates.values()];
    }
    const list = await AccountService.PauseFullHistorySync(accountId);
    return (list ?? []).map(mapFullSyncStateDTO);
  },

  async cancelFullHistorySync(accountId = ""): Promise<FullSyncState[]> {
    if (!isWailsDesktop()) {
      const now = Date.now();
      for (const cur of ensurePreviewStates()) {
        if (accountId && cur.accountId !== accountId) continue;
        previewFullSyncStates.set(cur.accountId, {
          ...cur,
          state: "idle",
          currentFolder: "",
          updatedAt: now,
        });
      }
      return [...previewFullSyncStates.values()];
    }
    const list = await AccountService.CancelFullHistorySync(accountId);
    return (list ?? []).map(mapFullSyncStateDTO);
  },
};
