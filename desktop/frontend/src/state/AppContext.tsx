import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useRef,
  type ReactNode,
} from "react";
import { useAccountConnectStore } from "./useAccountConnectStore";
import { useAiStore } from "./useAiStore";
import { useAppActions } from "./useAppActions";
import { useComposeStore } from "./useComposeStore";
import { useDesktopBridge } from "./useDesktopBridge";
import { useMailStore } from "./useMailStore";
import { useMarkAllRead } from "./useMarkAllRead";
import { useMuseMailStore } from "./useMuseMailStore";
import { useSendMailAction } from "./useSendMailAction";
import { useWorkspaceShortcuts } from "./useShortcuts";
import { useToasts } from "./useToasts";
import { useUpdateActions } from "./useUpdateActions";
import { useUpdateStore } from "./useUpdateStore";
import { useViewportMode } from "./useViewportMode";
import { useWorkBuddyStore } from "./useWorkBuddyStore";
import { useWorkspaceStore } from "./useWorkspaceStore";

export type AppContextValue = ReturnType<typeof useAppController>;

const AppContext = createContext<AppContextValue | null>(null);

function useAppController() {
  const viewport = useViewportMode();
  const workspace = useWorkspaceStore();
  const mailStore = useMailStore(workspace.settings.blockRemoteImages);
  const { refreshAfterMailDelta } = mailStore;
  const aiStore = useAiStore();
  const toastStore = useToasts();
  const readActions = useMarkAllRead(workspace, mailStore, toastStore);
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
  const composeStore = useComposeStore(
    workspace.accounts,
    workspace.settings.defaultSendAccountId,
    `${workspace.activeProfileId}:${mailStore.selectedMail?.id ?? ""}`,
  );
  const updateCore = useUpdateStore({
    hasActiveComposeDraft: Boolean(composeStore.draft),
    pushToast: toastStore.pushToast,
  });
  const updateStore = useUpdateActions(updateCore, toastStore.pushToast);

  const { leftNavOpen, setLeftNavOpen, overlay } = workspace;
  const { resetForWorkspaceSwitch } = museStore;
  const { resetForWorkspaceSwitch: resetWorkBuddy } = workBuddyStore;
  const resetConnectRef = useRef<() => void>(() => undefined);
  useEffect(() => {
    if (viewport !== "compact" && leftNavOpen) setLeftNavOpen(false);
  }, [viewport, leftNavOpen, setLeftNavOpen]);

  const { triggerSyncAll, triggerSyncAccount, requestAiAction } = useAppActions(
    workspace,
    mailStore,
    aiStore,
    toastStore,
  );

  const onResetStoresForSwitch = useCallback(() => {
    workspace.clearCollections();
    workspace.resetManualSync();
    mailStore.resetMailState();
    composeStore.closeDraft();
    aiStore.reset();
    resetForWorkspaceSwitch();
    resetWorkBuddy();
    resetConnectRef.current();
  }, [
    aiStore,
    composeStore,
    mailStore,
    resetForWorkspaceSwitch,
    resetWorkBuddy,
    workspace,
  ]);

  const desktopBridge = useDesktopBridge({
    accounts: workspace.accounts,
    manualSyncPending: workspace.manualSyncPending,
    syncLabel: workspace.syncLabel,
    settings: workspace.settings,
    applySettingsFromBackend: workspace.applySettingsFromBackend,
    setScreen: workspace.setScreen,
    setOverlay: workspace.setOverlay,
    setBannerMode: workspace.setBannerMode,
    setSyncLabel: workspace.setSyncLabel,
    updateAccount: workspace.updateAccount,
    refreshProfilesAndAccounts: workspace.refreshProfilesAndAccounts,
    onResetStoresForSwitch,
    onMailDelta: (addedIds) => {
      refreshAfterMailDelta(addedIds);
      void workspace.refreshProfilesAndAccounts();
    },
    openNewCompose: composeStore.openNewCompose,
    updateComposeDraft: composeStore.updateDraft,
    pushToast: toastStore.pushToast,
    onTraySyncAll: triggerSyncAll,
  });

  const connectStore = useAccountConnectStore({
    workspace,
    desktopBridge,
    pushToast: toastStore.pushToast,
    triggerSyncAccount,
    workBuddyStore,
    museStore,
  });
  const { resetAllTasks: resetConnectTasks } = connectStore;
  useEffect(() => {
    resetConnectRef.current = resetConnectTasks;
  }, [resetConnectTasks]);

  useEffect(() => {
    if (overlay.type === "profile-manage" && overlay.mode === "unlock") {
      resetForWorkspaceSwitch();
      resetWorkBuddy();
      resetConnectTasks();
    }
  }, [overlay, resetForWorkspaceSwitch, resetWorkBuddy, resetConnectTasks]);

  const sendMailWithUndo = useSendMailAction(
    workspace.accounts,
    workspace.settings.undoSendSeconds,
    mailStore,
    composeStore,
    toastStore,
  );

  useWorkspaceShortcuts({
    screen: workspace.screen,
    overlay: workspace.overlay,
    leftNavOpen: workspace.leftNavOpen,
    setOverlay: workspace.setOverlay,
    setLeftNavOpen: workspace.setLeftNavOpen,
    toggleTheme: workspace.toggleTheme,
    filteredMails: mailStore.filteredMails,
    selectedMailId: mailStore.selectedMail?.id,
    checkedCount: mailStore.checkedIds.length,
    openMail: mailStore.openMail,
    aiOpen: aiStore.aiOpen,
    setAiOpen: aiStore.setAiOpen,
    hasDraft: Boolean(composeStore.draft),
    draftMinimized: composeStore.draft?.minimized,
    openNewCompose: composeStore.openNewCompose,
    minimizeDraft: () => composeStore.updateDraft({ minimized: true }),
    onMarkAllRead: readActions.requestCurrentMarkAllRead,
    onSyncAll: triggerSyncAll,
  });

  return {
    ...readActions,
    viewport,
    workspace,
    desktopBridge,
    connectStore,
    mailStore,
    museStore,
    workBuddyStore,
    composeStore,
    updateStore,
    aiStore,
    toastStore,
    triggerSyncAll,
    triggerSyncAccount,
    sendMailWithUndo,
    requestAiAction,
  };
}

export function AppProvider({ children }: { children: ReactNode }) {
  return (
    <AppContext.Provider value={useAppController()}>
      {children}
    </AppContext.Provider>
  );
}

export function useApp() {
  const ctx = useContext(AppContext);
  if (!ctx) throw new Error("useApp 必须在 AppProvider 内调用");
  return ctx;
}
