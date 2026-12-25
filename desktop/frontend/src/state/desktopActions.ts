import {
  clearTransfers,
  updateDownload,
  updateSending,
} from "./transferProgress";
import { Events } from "@wailsio/runtime";
import { useEffect, useLayoutEffect, useRef } from "react";
import {
  OpenDataDirectory,
  OpenExternalURL,
  PickDataDirectory,
  PickLocalFiles,
  RestartApplication,
  UpdateDesktopPreferences,
} from "../../bindings/omnimail/desktopservice";
import type { PickedFileInfo } from "../../bindings/omnimail/models";
import { t } from "../i18n";
import type { AppSettings } from "../types/settings";
import type { AccountStatusEvent } from "./accountSyncState";
import {
  parseMailDeltaEvent,
  type RawMailDeltaInput,
} from "./historyMailDelta";
import {
  parseNotificationMailIntent,
  type NotificationMailIntent,
} from "./notificationMailIntent";
import {
  isWailsDesktop,
  parseMailtoUrl,
  type MailtoPrefill,
} from "./storageHelpers";
import { isLiveSyncProgress, type LiveSyncProgress } from "./syncProgress";
import {
  isFullSyncProgressPayload,
  type FullSyncState,
} from "../types/fullSync";
import {
  isMailImportProgressPayload,
  type MailImportJobState,
} from "../types/mailImport";

export async function syncDesktopPreferences(next: AppSettings): Promise<void> {
  if (!isWailsDesktop()) return;
  await UpdateDesktopPreferences({
    themePreference: next.themePreference,
    resolvedTheme: next.theme,
    language: next.language,
    closeToTray: next.closeToTray,
    launchAtStartup: next.launchAtStartup,
    silentStartToTray: Boolean(next.silentStartToTray),
    autoCheckUpdates: true,
  }).catch(() => undefined);
}

export async function pickDesktopDataDir(): Promise<string> {
  if (!isWailsDesktop()) return "";
  return PickDataDirectory().catch(() => "");
}

export async function openDesktopDataDir(): Promise<boolean> {
  if (!isWailsDesktop()) return false;
  await OpenDataDirectory();
  return true;
}

export async function openSafeExternalUrl(url: string): Promise<void> {
  if (!isWailsDesktop()) {
    window.open(url, "_blank", "noopener,noreferrer");
    return;
  }
  await OpenExternalURL(url);
}

export async function pickAttachmentFiles(
  title = t("compose.pickAttachmentDialogTitle"),
): Promise<PickedFileInfo[]> {
  if (!isWailsDesktop()) return [];
  const picked = await PickLocalFiles(title, true).catch(() => []);
  return picked ?? [];
}

export async function restartDesktopApp(): Promise<void> {
  if (!isWailsDesktop()) {
    window.location.reload();
    return;
  }
  await RestartApplication();
}

interface OutboxUpdate {
  jobId: string;
  state: string;
  notBeforeAt: number;
  lastError?: string;
}
export interface RuntimeEventHandlers {
  onTrayCompose: (prefill?: MailtoPrefill) => void;
  onTraySyncAll: () => void;
  onOpenExternalFile: (fileName: string) => void;
  onOpenNotification?: (target: NotificationMailIntent) => void;
  onProfileSwitched: () => void;
  onAccountStatus: (p: AccountStatusEvent) => void;
  onSyncProgress: (p: LiveSyncProgress) => void;
  onFullSyncProgress?: (p: FullSyncState) => void;
  onMailImportProgress?: (p: MailImportJobState) => void;
  onMailDelta?: (delta: RawMailDeltaInput) => void;
  onAttachmentProgress?: (p: {
    attachmentId: string;
    status: string;
    progress: number;
  }) => void;
  onOutboxUpdated?: (p: OutboxUpdate) => void;
  onTraySwitchProfile?: (profileId: string) => void;
}

export function useDesktopRuntimeEvents(h: RuntimeEventHandlers) {
  const handlersRef = useRef(h);
  useLayoutEffect(() => {
    handlersRef.current = h;
  });

  useEffect(() => {
    if (!isWailsDesktop()) return;
    const offs = [
      clearTransfers,
      Events.On("omnimail:sync:transfer", (ev) => updateDownload(ev.data)),
      Events.On("omnimail:outbox:progress", (ev) => updateSending(ev.data)),
      Events.On("tray:new-compose", () => handlersRef.current.onTrayCompose()),
      Events.On("tray:sync-all", () => handlersRef.current.onTraySyncAll()),
      Events.On("omnimail:profile:switched", () => {
        clearTransfers();
        handlersRef.current.onProfileSwitched();
      }),
      Events.On("omnimail:account:status", (ev) => {
        if (ev.data && typeof ev.data === "object") {
          handlersRef.current.onAccountStatus(ev.data as AccountStatusEvent);
        }
      }),
      Events.On("omnimail:sync:progress", (ev) => {
        if (isLiveSyncProgress(ev.data)) {
          handlersRef.current.onSyncProgress(ev.data);
        }
      }),
      Events.On("omnimail:sync:full-progress", (ev) => {
        if (isFullSyncProgressPayload(ev.data)) {
          handlersRef.current.onFullSyncProgress?.(ev.data);
        }
      }),
      Events.On("omnimail:mail:import-progress", (ev) => {
        if (isMailImportProgressPayload(ev.data)) {
          handlersRef.current.onMailImportProgress?.(ev.data);
        }
      }),
      Events.On("omnimail:mail:delta", (ev) => {
        handlersRef.current.onMailDelta?.(parseMailDeltaEvent(ev.data));
      }),
      Events.On("omnimail:attachment:progress", (ev) => {
        if (ev.data && typeof ev.data === "object") {
          handlersRef.current.onAttachmentProgress?.(
            ev.data as {
              attachmentId: string;
              status: string;
              progress: number;
            },
          );
        }
      }),
      Events.On("omnimail:outbox:updated", (ev) => {
        if (ev.data && typeof ev.data === "object") {
          handlersRef.current.onOutboxUpdated?.(ev.data as OutboxUpdate);
        }
      }),
      Events.On("omnimail:desktop:intent", (ev) => {
        const d = ev.data as
          { type?: string; payload?: string; openMail?: unknown } | undefined;
        if (!d?.type) return;
        if (d.type === "open-mail") {
          const target = parseNotificationMailIntent(d.openMail);
          if (target) handlersRef.current.onOpenNotification?.(target);
        } else if (d.type === "compose-mailto" && d.payload) {
          handlersRef.current.onTrayCompose(parseMailtoUrl(d.payload));
        } else if (d.type === "open-eml" && d.payload) {
          handlersRef.current.onOpenExternalFile(d.payload);
        } else if (d.type === "sync-all") {
          handlersRef.current.onTraySyncAll();
        } else if (
          d.type === "switch-profile" &&
          typeof d.payload === "string"
        ) {
          const profileId = d.payload.trim();
          if (profileId) handlersRef.current.onTraySwitchProfile?.(profileId);
        }
      }),
    ];
    return () => {
      offs.forEach((off) => off());
    };
  }, []);
}
