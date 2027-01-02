import {
  createContext,
  useContext,
  useEffect,
  useRef,
  useState,
  type ReactNode,
} from "react";
import { useAccountConnectStore } from "./useAccountConnectStore";
import { useAgentRuntime } from "./useAgentRuntime";
import { useAiStore } from "./useAiStore";
import { useAppActions } from "./useAppActions";
import { useAppAuxStores } from "./useAppAuxStores";
import { useAppSwitchLifecycle } from "./useAppSwitchLifecycle";
import { readInitialChatViewMode } from "./useChatPrefsState";
import { useComposeStore } from "./useComposeStore";
import { useComposePane } from "./useComposePane";
import { useDesktopBridge } from "./useDesktopBridge";
import { useMailStore } from "./useMailStore";
import { useNotificationMailBridge } from "./useNotificationMailBridge";
import { useReplyReminders } from "./useReplyReminders";
import { useMarkAllRead } from "./useMarkAllRead";
import { useSendMailAction } from "./useSendMailAction";
import { useWorkspaceShortcuts } from "./useShortcuts";
import { useToasts } from "./useToasts";
import { useUpdateActions } from "./useUpdateActions";
import { useUpdateStore } from "./useUpdateStore";
import { useViewportMode } from "./useViewportMode";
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
    workspace.activeProfile?.locked ? "" : workspace.activeProfile?.id,
  );
  const aiStore = useAiStore();
  const toastStore = useToasts();
  const { fullSyncStore, mailImportStore, museStore, workBuddyStore } =
    useAppAuxStores(workspace, mailStore, toastStore, () =>
      setMailDeltaTick((tick) => tick + 1),
    );
  const readActions = useMarkAllRead(workspace, mailStore, toastStore);
  const composeStore = useComposeStore(
    workspace.accounts,
    workspace.settings.defaultSendAccountId,
    `${workspace.activeProfileId}:${mailStore.selectedMail?.id ?? ""}`,
  );
  const pane = useComposePane(workspace, mailStore, mailViewMode, composeStore);
  const { mcpStore, agentStore, agentBridge } = useAgentRuntime({
    viewport,
    workspace,
    mailStore,
    composeStore,
    aiStore,
    toastStore,
    mailViewMode,
    setMailViewMode,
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
    mailImportStore,
    resetConnectRef,
  });
  const { triggerSyncAll, triggerSyncAccount, requestAiAction } = useAppActions(
    workspace,
    mailStore,
    aiStore,
    toastStore,
  );
  const mailNavigation = useNotificationMailBridge(
    workspace,
    mailStore.notificationActions,
    toastStore,
    setMailViewMode,
  );
  const replyReminders = useReplyReminders(
    workspace.activeProfile?.locked ? "" : workspace.activeProfileId,
    mailDeltaTick,
    toastStore.pushToast,
    mailNavigation.onOpenNotification,
    () => workspace.setScreen("todo"),
  );
  const desktopBridge = useDesktopBridge({
    ...workspace,
    ...mailNavigation,
    onResetStoresForSwitch,
    onFullSyncProgress: fullSyncStore.upsertProgress,
    onMailImportProgress: mailImportStore.applyProgress,
    onMailDelta: (addedIds, historyByAccount, meta) => {
      mailStore.refreshAfterMailDelta(addedIds, historyByAccount, meta);
      setMailDeltaTick((tick) => tick + 1);
    },
    openPrefilledCompose: composeStore.openPrefilledCompose,
    pushToast: toastStore.pushToast,
    dismissSendWindow: toastStore.dismissSendWindow,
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
    workspace,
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
    ...pane,
    ...readActions,
    viewport,
    workspace,
    desktopBridge,
    connectStore,
    mailStore,
    mailViewMode,
    setMailViewMode,
    mailDeltaTick,
    replyReminders,
    museStore,
    workBuddyStore,
    composeStore,
    mcpStore,
    agentStore,
    agentBridge,
    updateStore,
    aiStore,
    toastStore,
    fullSyncStore,
    mailImportStore,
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
