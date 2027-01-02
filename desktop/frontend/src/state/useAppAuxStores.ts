import { useFullSyncStore } from "./useFullSyncStore";
import { useMailImportStore } from "./useMailImportStore";
import type { useMailStore } from "./useMailStore";
import { useMuseMailStore } from "./useMuseMailStore";
import type { useToasts } from "./useToasts";
import { useWorkBuddyStore } from "./useWorkBuddyStore";
import type { useWorkspaceStore } from "./useWorkspaceStore";

export function useAppAuxStores(
  workspace: ReturnType<typeof useWorkspaceStore>,
  mailStore: ReturnType<typeof useMailStore>,
  toastStore: ReturnType<typeof useToasts>,
  onMailDeltaTick: () => void,
) {
  const fullSyncStore = useFullSyncStore(
    workspace.activeProfileId,
    workspace.accounts.length,
    toastStore.pushToast,
  );
  const mailImportStore = useMailImportStore(
    workspace.activeProfileId,
    () => {
      void workspace.refreshAccountsOnly().catch(() => undefined);
      workspace.reloadFolders();
      mailStore.refreshAfterMailDelta();
      onMailDeltaTick();
    },
    toastStore.pushToast,
    () => workspace.setOverlay({ type: "mail-import" }),
  );
  const museStore = useMuseMailStore(
    workspace.activeProfileId,
    workspace.screen,
    workspace.setScreen,
    toastStore.pushToast,
  );
  const workBuddyStore = useWorkBuddyStore(
    workspace.activeProfileId,
    workspace.screen,
    workspace.setScreen,
    toastStore.pushToast,
  );
  return { fullSyncStore, mailImportStore, museStore, workBuddyStore };
}
