import { createContext, useContext, useState, type ReactNode } from "react";
import { MailListPane } from "../src/components/mail/MailListPane";
import { SidebarAccountSection } from "../src/components/shell/SidebarAccountSection";
import { useFolderReadMenu } from "../src/components/shell/useFolderReadMenu";
import { DangerConfirmModal } from "../src/components/overlays/DangerConfirmModal";
import { ToastStack } from "../src/components/common/ToastStack";
import { useToasts } from "../src/state/useToasts";
import { useMarkAllRead } from "../src/state/useMarkAllRead";
import { useGlobalShortcuts } from "../src/state/useShortcuts";
import { EMPTY_ADV_SEARCH } from "../src/state/mailFilter";
import type { AppContextValue } from "../src/state/AppContext";
import type { OverlayModal } from "../src/types/ui";

export const UnreadTestContext = createContext<AppContextValue | null>(null);
export const useMockApp = () => useContext(UnreadTestContext)!;

const mails: never[] = [];
const folderCounts = {};
const noop = () => undefined;

function FolderMenu() {
  const menu = useFolderReadMenu();
  return (
    <>
      <button
        id="folder"
        onContextMenu={(e) => menu.open(e, "archive", "归档")}
      >
        归档
      </button>
      {menu.popup}
    </>
  );
}

export function UnreadActionsHarness({
  n,
  markAll,
  markRead,
}: {
  n: number;
  markAll: AppContextValue["mailStore"]["markAllReadInScope"];
  markRead: AppContextValue["mailStore"]["markRead"];
}): ReactNode {
  const [overlay, setOverlay] = useState<OverlayModal>({ type: "none" });
  const toast = useToasts();
  const m = {
    mails,
    folderCounts,
    activeFolder: "inbox",
    activeLabelId: null,
    activeAccountId: null,
    filteredMails: mails,
    labels: [],
    checkedIds: [],
    filterTab: "all",
    advSearch: EMPTY_ADV_SEARCH,
    searchQuery: "",
    listScroll: {},
    markAllReadInScope: markAll,
    markRead,
  } as unknown as AppContextValue["mailStore"];
  const w = {
    activeProfileId: "test",
    screen: "mail",
    syncLabel: "",
    overlay,
    setOverlay,
    refreshProfilesAndAccounts: async () => ({}),
    accounts: [
      {
        id: "account",
        name: "测试账户",
        shortTag: "Test",
        unreadCount: n,
        status: "connected",
        provider: "imap",
        email: "local@example.test",
        lastSyncedAt: "",
      },
    ],
  } as unknown as AppContextValue["workspace"];
  const actions = useMarkAllRead(w, m, toast);
  useGlobalShortcuts({
    onMarkAllRead: actions.requestCurrentMarkAllRead,
    onOpenPalette: noop,
    onNewCompose: noop,
    onOpenSettings: noop,
    onToggleTheme: noop,
    onToggleAi: noop,
    onSyncAll: noop,
    onStepMail: noop,
    onOpenLabelPicker: noop,
    onEscape: noop,
    overlay,
    composeOpen: false,
  });
  const app = {
    workspace: w,
    mailStore: m,
    toastStore: toast,
    viewport: "wide",
    ...actions,
  } as AppContextValue;
  return (
    <UnreadTestContext.Provider value={app}>
      <MailListPane />
      <SidebarAccountSection />
      <FolderMenu />
      {overlay.type === "danger-confirm" && <DangerConfirmModal {...overlay} />}
      <ToastStack toasts={toast.toasts} onDismiss={toast.dismissToast} />
    </UnreadTestContext.Provider>
  );
}
