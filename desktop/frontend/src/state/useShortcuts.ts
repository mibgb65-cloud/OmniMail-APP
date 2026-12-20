import { useEffect } from "react";
import { READER_LABEL_SHORTCUT_EVENT } from "../components/mail/reader/ReaderToolbar";
import type { OverlayModal, WorkspaceScreen } from "../types/ui";

interface ShortcutHandlers {
  onMarkAllRead?: () => void;
  onOpenPalette: () => void;
  onNewCompose: () => void;
  onOpenSettings: () => void;
  onToggleTheme: () => void;
  onToggleAi: () => void;
  onSyncAll: () => void;
  onStepMail: (delta: -1 | 1) => void;
  onOpenLabelPicker?: () => void;
  onOpenCalendar?: () => void;
  onEscape: () => void;
  overlay: OverlayModal;
  composeOpen: boolean;
}

export function useGlobalShortcuts(handlers: ShortcutHandlers) {
  useEffect(() => {
    let calendarPrefix = 0;
    const onKeyDown = (e: KeyboardEvent) => {
      const target = e.target as HTMLElement | null;
      const isEditing =
        target?.tagName === "INPUT" ||
        target?.tagName === "TEXTAREA" ||
        target?.isContentEditable;
      const lower = e.key.toLowerCase();
      const followsG = calendarPrefix > 0 && e.timeStamp - calendarPrefix < 900;
      calendarPrefix = 0;
      if (
        (e.ctrlKey || e.metaKey) &&
        e.shiftKey &&
        lower === "a" &&
        !isEditing &&
        handlers.onMarkAllRead &&
        !handlers.composeOpen &&
        handlers.overlay.type === "none"
      ) {
        e.preventDefault();
        if (!e.repeat) handlers.onMarkAllRead();
        return;
      }

      if ((e.ctrlKey || e.metaKey) && lower === "k" && !e.defaultPrevented) {
        e.preventDefault();
        handlers.onOpenPalette();
        return;
      }
      if ((e.ctrlKey || e.metaKey) && e.key === ",") {
        e.preventDefault();
        handlers.onOpenSettings();
        return;
      }
      if ((e.ctrlKey || e.metaKey) && e.shiftKey && lower === "t") {
        e.preventDefault();
        handlers.onToggleTheme();
        return;
      }
      if ((e.ctrlKey || e.metaKey) && lower === "n" && !isEditing) {
        e.preventDefault();
        handlers.onNewCompose();
        return;
      }
      if ((e.ctrlKey || e.metaKey) && lower === "r" && !isEditing) {
        e.preventDefault();
        handlers.onSyncAll();
        return;
      }
      if (
        (e.ctrlKey || e.metaKey) &&
        !e.shiftKey &&
        !e.altKey &&
        lower === "j"
      ) {
        e.preventDefault();
        handlers.onToggleAi();
        return;
      }
      // 正文编辑器会拦截 Esc 的默认行为，浮层仍由工作台按层级关闭。
      const inEditor =
        handlers.composeOpen && target?.classList?.contains("compose-editor");
      if (
        e.key === "Escape" &&
        !e.isComposing &&
        (!e.defaultPrevented || inEditor)
      ) {
        handlers.onEscape();
        return;
      }

      if (
        !isEditing &&
        !e.ctrlKey &&
        !e.metaKey &&
        !e.altKey &&
        handlers.overlay.type === "none" &&
        !handlers.composeOpen &&
        !e.defaultPrevented &&
        !e.isComposing
      ) {
        if (lower === "g" && !e.repeat) {
          calendarPrefix = e.timeStamp;
        } else if (lower === "c" && followsG && handlers.onOpenCalendar) {
          e.preventDefault();
          handlers.onOpenCalendar();
        } else if (lower === "j") {
          e.preventDefault();
          handlers.onStepMail(1);
        } else if (lower === "k") {
          e.preventDefault();
          handlers.onStepMail(-1);
        } else if (lower === "c") {
          e.preventDefault();
          handlers.onNewCompose();
        } else if (lower === "l" && handlers.onOpenLabelPicker) {
          e.preventDefault();
          handlers.onOpenLabelPicker();
        }
      }
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [handlers]);
}

export function useWorkspaceShortcuts(params: {
  screen: WorkspaceScreen;
  setScreen: (screen: WorkspaceScreen) => void;
  overlay: OverlayModal;
  leftNavOpen: boolean;
  setOverlay: (ov: OverlayModal) => void;
  setLeftNavOpen: (open: boolean) => void;
  toggleTheme: () => void;
  filteredMails: ReadonlyArray<{ id: string }>;
  selectedMailId?: string;
  checkedCount: number;
  openMail: (id: string) => void;
  aiOpen: boolean;
  setAiOpen: (v: boolean | ((prev: boolean) => boolean)) => void;
  draftMinimized?: boolean;
  hasDraft: boolean;
  openNewCompose: () => void;
  minimizeDraft: () => void;
  onMarkAllRead: () => void;
  onSyncAll: () => void;
}) {
  useGlobalShortcuts({
    onOpenCalendar: () => params.setScreen("calendar"),
    onMarkAllRead: params.onMarkAllRead,
    onOpenPalette: () => params.setOverlay({ type: "command-palette" }),
    onNewCompose: () => params.openNewCompose(),
    onOpenSettings: () =>
      params.setOverlay({ type: "settings", tab: "general" }),
    onToggleTheme: params.toggleTheme,
    onToggleAi: () => {
      if (params.screen === "onboarding") return;
      params.setLeftNavOpen(false);
      params.setAiOpen((v) => !v);
    },
    onSyncAll: params.onSyncAll,
    onStepMail: (delta) => {
      if (params.screen !== "mail" || params.filteredMails.length === 0) return;
      const list = params.filteredMails;
      const idx = list.findIndex((m) => m.id === params.selectedMailId);
      const next = list[Math.max(0, Math.min(list.length - 1, idx + delta))];
      if (next && next.id !== params.selectedMailId) params.openMail(next.id);
    },
    onOpenLabelPicker: () => {
      if (params.screen !== "mail") return;
      if (params.checkedCount === 0 && !params.selectedMailId) return;
      window.dispatchEvent(new Event(READER_LABEL_SHORTCUT_EVENT));
    },
    onEscape: () => {
      if (params.overlay.type !== "none") params.setOverlay({ type: "none" });
      else if (params.hasDraft && !params.draftMinimized)
        params.minimizeDraft();
      else if (params.leftNavOpen) params.setLeftNavOpen(false);
      else if (params.aiOpen) params.setAiOpen(false);
    },
    overlay: params.overlay,
    composeOpen: Boolean(params.hasDraft && !params.draftMinimized),
  });
}
