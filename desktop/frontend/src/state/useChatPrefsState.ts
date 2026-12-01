import { useCallback, useEffect, useState } from "react";
import type { ChatViewMode } from "../types/chat";
import type { WorkspaceScreen } from "../types/ui";

const PREFS_KEY = "omnimail.chat.prefs.v1";

export interface StoredChatPrefs {
  viewMode: ChatViewMode;
  stripQuotesEnabled: boolean;
  vipPinBoost: boolean;
  profileSidebarOpen: boolean;
}

function readChatPrefs(): StoredChatPrefs {
  try {
    const raw = window.localStorage.getItem(PREFS_KEY);
    if (raw) {
      const p = JSON.parse(raw) as Partial<StoredChatPrefs>;
      return {
        viewMode: p.viewMode === "chat" ? "chat" : "list",
        stripQuotesEnabled: p.stripQuotesEnabled ?? true,
        vipPinBoost: p.vipPinBoost ?? true,
        profileSidebarOpen: p.profileSidebarOpen ?? true,
      };
    }
  } catch {
    // ignore storage error
  }
  return {
    viewMode: "list",
    stripQuotesEnabled: true,
    vipPinBoost: true,
    profileSidebarOpen: true,
  };
}

export function useChatPrefsState(screen: WorkspaceScreen) {
  const [prefs, setPrefs] = useState<StoredChatPrefs>(readChatPrefs);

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
        setPrefs((p) => ({
          ...p,
          viewMode: p.viewMode === "chat" ? "list" : "chat",
        }));
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [screen]);

  const setViewMode = useCallback((viewMode: ChatViewMode) => {
    setPrefs((prev) => ({ ...prev, viewMode }));
  }, []);

  return {
    prefs,
    setViewMode,
    setStripQuotesEnabled: (v: boolean) =>
      setPrefs((p) => ({ ...p, stripQuotesEnabled: v })),
    setVipPinBoost: (v: boolean) => setPrefs((p) => ({ ...p, vipPinBoost: v })),
    setProfileSidebarOpen: (v: boolean) =>
      setPrefs((p) => ({ ...p, profileSidebarOpen: v })),
  };
}
