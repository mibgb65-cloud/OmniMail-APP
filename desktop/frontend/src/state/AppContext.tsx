import {
  createContext,
  useContext,
  useEffect,
  useRef,
  useState,
  type ReactNode,
} from "react";
import { useAccountConnectStore } from "./useAccountConnectStore";
import { useAiStore } from "./useAiStore";
import { useAppActions } from "./useAppActions";
import { useAppSwitchLifecycle } from "./useAppSwitchLifecycle";
import { readInitialChatViewMode } from "./useChatPrefsState";
import { useComposeStore } from "./useComposeStore";
import { useDesktopBridge } from "./useDesktopBridge";
import { useFullSyncStore } from "./useFullSyncStore";
import { useMailStore } from "./useMailStore";
import { useNotificationMailBridge } from "./useNotificationMailBridge";
import { useMarkAllRead } from "./useMarkAllRead";
import { useMcpStore } from "./useMcpStore";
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
  const [mailViewMode, setMailViewMode] = useState(readInitialChatViewMode);
  const [mailDeltaTick, setMailDeltaTick] = useState(0);
  const mailListActive = workspace.screen !== "mail" || mailViewMode !== "chat";
  const mailStore = useMailStore(
    workspace.settings.blockRemoteImages,
    mailListActive,
  );
  const aiStore = useAiStore();
  const toastStore = useToasts();
  const fullSyncStore = useFullSyncStore(
    workspace.activeProfileId,
    workspace.accounts.length,
    toastStore.pushToast,
  );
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
  const mcpStore = useMcpStore({
    activeProfileId: workspace.activeProfileId,
    applySettingsFromBackend: workspace.applySettingsFromBackend,
    openSavedDraft: composeStore.openSavedDraft,
    pushToast: toastStore.pushToast,
  });
  const updateCore = useUpdateStore({
    hasActiveComposeDraft: Boolean(composeStore.draft),
    pushToast: toastStore.pushToast,
  });
  const updateStore = useUpdateActions(updateCore, toastStore.pushToast);

  const resetConnectRef = useRef<() => void>(() => undefined);
  const onResetStoresForSwitch = useAppSwitchLifecycle({
    viewport,
    workspace,
    mailStore,
    composeStore,
    aiStore,
    museStore,
    workBuddyStore,
    fullSyncStore,
    resetConnectRef,
  });

  const { triggerSyncAll, triggerSyncAccount, requestAiAction } = useAppActions(
    workspace,
    mailStore,
    aiStore,
    toastStore,
  );

  const desktopBridge = useDesktopBridge({
    ...workspace,
    ...useNotificationMailBridge(
      workspace,
      mailStore.notificationActions,
      setMailViewMode,
    ),
    onResetStoresForSwitch,
    onFullSyncProgress: fullSyncStore.upsertProgress,
    onMailDelta: (addedIds, historyByAccount, meta) => {
      mailStore.refreshAfterMailDelta(addedIds, historyByAccount, meta);
      setMailDeltaTick((tick) => tick + 1);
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
  useEffect(() => {
    resetConnectRef.current = connectStore.resetAllTasks;
  }, [connectStore.resetAllTasks]);

  const sendMailWithUndo = useSendMailAction(
    workspace.accounts,
    workspace.settings.undoSendSeconds,
    mailStore,
    composeStore,
    toastStore,
  );

  useWorkspaceShortcuts({
    setScreen: workspace.setScreen,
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
    mailViewMode,
    setMailViewMode,
    mailDeltaTick,
    museStore,
    workBuddyStore,
    composeStore,
    mcpStore,
    updateStore,
    aiStore,
    toastStore,
    fullSyncStore,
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
