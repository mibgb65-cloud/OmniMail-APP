import { useCallback, useEffect, type MutableRefObject } from "react";
import type { useAiStore } from "./useAiStore";
import type { useComposeStore } from "./useComposeStore";
import type { useFullSyncStore } from "./useFullSyncStore";
import type { useMailImportStore } from "./useMailImportStore";
import type { useMailStore } from "./useMailStore";
import type { useMuseMailStore } from "./useMuseMailStore";
import type { useWorkspaceStore } from "./useWorkspaceStore";
import type { useWorkBuddyStore } from "./useWorkBuddyStore";

interface AppSwitchLifecycleDeps {
  viewport: string;
  workspace: ReturnType<typeof useWorkspaceStore>;
  mailStore: ReturnType<typeof useMailStore>;
  composeStore: ReturnType<typeof useComposeStore>;
  aiStore: ReturnType<typeof useAiStore>;
  museStore: ReturnType<typeof useMuseMailStore>;
  workBuddyStore: ReturnType<typeof useWorkBuddyStore>;
  fullSyncStore: ReturnType<typeof useFullSyncStore>;
  mailImportStore: ReturnType<typeof useMailImportStore>;
  resetConnectRef: MutableRefObject<() => void>;
}

export function useAppSwitchLifecycle(deps: AppSwitchLifecycleDeps) {
  const {
    viewport,
    workspace,
    mailStore,
    composeStore,
    aiStore,
    resetConnectRef,
  } = deps;
  const { leftNavOpen, setLeftNavOpen, overlay } = workspace;
  const { resetForWorkspaceSwitch } = deps.museStore;
  const { resetForWorkspaceSwitch: resetWorkBuddy } = deps.workBuddyStore;
  const { resetForSwitch: resetFullSync } = deps.fullSyncStore;
  const { resetForSwitch: resetMailImport } = deps.mailImportStore;

  useEffect(() => {
    if (viewport !== "compact" && leftNavOpen) setLeftNavOpen(false);
  }, [viewport, leftNavOpen, setLeftNavOpen]);

  useEffect(() => {
    if (overlay.type === "profile-manage" && overlay.mode === "unlock") {
      resetForWorkspaceSwitch();
      resetWorkBuddy();
      resetConnectRef.current();
    }
  }, [overlay, resetForWorkspaceSwitch, resetWorkBuddy, resetConnectRef]);

  return useCallback(() => {
    workspace.markAccountsHydrating();
    workspace.clearCollections();
    workspace.resetManualSync();
    mailStore.resetMailState();
    composeStore.closeDraft();
    aiStore.reset();
    resetForWorkspaceSwitch();
    resetWorkBuddy();
    resetFullSync();
    resetMailImport();
    resetConnectRef.current();
  }, [
    aiStore,
    composeStore,
    mailStore,
    resetConnectRef,
    resetForWorkspaceSwitch,
    resetFullSync,
    resetMailImport,
    resetWorkBuddy,
    workspace,
  ]);
}
