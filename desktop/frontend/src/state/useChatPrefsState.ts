import { useCallback, useEffect, useState } from "react";
import type { ChatViewMode } from "../types/chat";
import type { WorkspaceScreen } from "../types/ui";

const PREFS_KEY = "omnimail.chat.prefs.v1";

export interface StoredChatPrefs {
  defaultViewMode: ChatViewMode;
  stripQuotesEnabled: boolean;
  vipPinBoost: boolean;
  profileSidebarOpen: boolean;
}

function readChatPrefs(): StoredChatPrefs {
  try {
    const raw = window.localStorage.getItem(PREFS_KEY);
    if (raw) {
      const p = JSON.parse(raw) as Partial<StoredChatPrefs> & {
        viewMode?: ChatViewMode;
      };
      const defMode =
        p.defaultViewMode === "chat" || p.viewMode === "chat" ? "chat" : "list";
      return {
        defaultViewMode: defMode,
        stripQuotesEnabled: p.stripQuotesEnabled ?? true,
        vipPinBoost: p.vipPinBoost ?? true,
        profileSidebarOpen: p.profileSidebarOpen ?? true,
      };
    }
  } catch {
    // ignore storage error
  }
  return {
    defaultViewMode: "list",
    stripQuotesEnabled: true,
    vipPinBoost: true,
    profileSidebarOpen: true,
  };
}

export function useChatPrefsState(screen: WorkspaceScreen) {
  const [prefs, setPrefs] = useState<StoredChatPrefs>(readChatPrefs);
  const [viewMode, setViewModeState] = useState<ChatViewMode>(
    () => readChatPrefs().defaultViewMode,
  );

  useEffect(() => {
    try {
      window.localStorage.setItem(PREFS_KEY, JSON.stringify(prefs));
    } catch {
      // ignore storage error
    }
  }, [prefs]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.altKey && e.key.toLowerCase() === "v" && screen === "mail") {
        e.preventDefault();
        setViewModeState((cur) => (cur === "chat" ? "list" : "chat"));
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [screen]);

  const setViewMode = useCallback((next: ChatViewMode) => {
    setViewModeState(next);
  }, []);

  const setDefaultViewMode = useCallback((next: ChatViewMode) => {
    setPrefs((prev) => ({ ...prev, defaultViewMode: next }));
    setViewModeState(next);
  }, []);

  return {
    prefs,
    viewMode,
    setViewMode,
    defaultViewMode: prefs.defaultViewMode,
    setDefaultViewMode,
    setStripQuotesEnabled: (v: boolean) =>
      setPrefs((p) => ({ ...p, stripQuotesEnabled: v })),
    setVipPinBoost: (v: boolean) => setPrefs((p) => ({ ...p, vipPinBoost: v })),
    setProfileSidebarOpen: (v: boolean) =>
      setPrefs((p) => ({ ...p, profileSidebarOpen: v })),
  };
}
