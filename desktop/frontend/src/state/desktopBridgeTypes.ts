import type { EmailAccount } from "../types/account";
import type { FullSyncState } from "../types/fullSync";
import type { MailImportJobState } from "../types/mailImport";
import type { AppSettings } from "../types/settings";
import type { OverlayModal, WorkspaceScreen } from "../types/ui";
import type {
  ComposePrefillInput,
  OpenPrefilledResult,
} from "./composeDraftHelpers";
import type {
  HistoryFoldersByAccount,
  MailDeltaMeta,
} from "./historyMailDelta";
import type { NotificationMailIntent } from "./notificationMailIntent";

export interface DesktopBridgeDeps {
  screen: WorkspaceScreen;
  activeProfileId: string;
  activeProfile?: { locked?: boolean } | null;
  overlay: OverlayModal;
  accounts: EmailAccount[];
  manualSyncPending: boolean;
  syncLabel: string;
  settings: AppSettings;
  applySettingsFromBackend: (patch: Partial<AppSettings>) => void;
  setScreen: (screen: WorkspaceScreen) => void;
  setOverlay: (overlay: OverlayModal) => void;
  setSyncLabel: (label: string) => void;
  updateAccount: (id: string, patch: Partial<EmailAccount>) => void;
  refreshProfilesAndAccounts: () => Promise<{
    activeProfileId: string;
    launchBehavior: "last-profile" | "ask-on-launch";
    requiresUnlock: boolean;
    accounts: EmailAccount[];
  }>;
  refreshAccountsOnly: () => Promise<EmailAccount[]>;
  onResetStoresForSwitch: () => void;
  onFullSyncProgress?: (payload: FullSyncState) => void;
  onMailImportProgress?: (payload: MailImportJobState) => void;
  onMailDelta: (
    addedIds?: readonly string[],
    historyByAccount?: HistoryFoldersByAccount,
    meta?: MailDeltaMeta,
  ) => void;
  openPrefilledCompose: (
    input?: ComposePrefillInput,
  ) => Promise<OpenPrefilledResult>;
  pushToast: (notice: {
    tone: "info" | "success" | "warning" | "danger";
    title: string;
    detail?: string;
  }) => void;
  dismissSendWindow?: (jobId?: string) => void;
  onTraySyncAll: () => void;
  onOpenNotification: (
    target: NotificationMailIntent,
    fromBootstrap?: boolean,
  ) => void;
  onNotificationReady: (initialized: boolean) => void;
  onNotificationProfileReady: (id: string) => void;
}
