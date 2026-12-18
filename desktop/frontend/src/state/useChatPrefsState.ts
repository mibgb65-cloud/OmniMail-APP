import { useCallback, useEffect, useEffectEvent, useState } from "react";
import type { ChatViewMode } from "../types/chat";
import type { AppContextValue } from "./AppContext";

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
        profileSidebarOpen: p.profileSidebarOpen ?? false,
      };
    }
  } catch {
    // ignore storage error
  }
  return {
    defaultViewMode: "list",
    stripQuotesEnabled: true,
    vipPinBoost: true,
    profileSidebarOpen: false,
  };
}

export function readInitialChatViewMode(): ChatViewMode {
  return readChatPrefs().defaultViewMode;
}

export function useChatPrefsState(
  { screen, setScreen }: AppContextValue["workspace"],
  { activeFolder, selectFolder }: AppContextValue["mailStore"],
  externalView?: {
    mode: ChatViewMode;
    setMode: (next: ChatViewMode) => void;
  },
) {
  const [prefs, setPrefs] = useState<StoredChatPrefs>(readChatPrefs);
  const [localViewMode, setLocalViewMode] = useState<ChatViewMode>(
    () => readChatPrefs().defaultViewMode,
  );
  const viewMode = externalView ? externalView.mode : localViewMode;
  const externalSetMode = externalView?.setMode;

  useEffect(() => {
    try {
      window.localStorage.setItem(PREFS_KEY, JSON.stringify(prefs));
    } catch {
      // ignore storage error
    }
  }, [prefs]);

  const setViewMode = useCallback(
    (next: ChatViewMode) => {
      if (externalSetMode) {
        externalSetMode(next);
      } else {
        setLocalViewMode(next);
      }
    },
    [externalSetMode],
  );

  const openChatInbox = useCallback(() => {
    setScreen("mail");
    if (
      [
        "starred",
        "snoozed",
        "drafts",
        "outbox",
        "scheduled",
        "spam",
        "trash",
      ].includes(activeFolder)
    ) {
      selectFolder("inbox");
    }
    setViewMode("chat");
  }, [activeFolder, selectFolder, setScreen, setViewMode]);

  const toggleView = useEffectEvent(() => {
    if (viewMode === "chat") setViewMode("list");
    else openChatInbox();
  });
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.altKey && e.key.toLowerCase() === "v" && screen === "mail") {
        e.preventDefault();
        toggleView();
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [screen]);

  const setDefaultViewMode = useCallback(
    (next: ChatViewMode) => {
      setPrefs((prev) => ({ ...prev, defaultViewMode: next }));
      setViewMode(next);
    },
    [setViewMode],
  );

  return {
    prefs,
    viewMode,
    setViewMode,
    openChatInbox,
    defaultViewMode: prefs.defaultViewMode,
    setDefaultViewMode,
    setStripQuotesEnabled: (v: boolean) =>
      setPrefs((p) => ({ ...p, stripQuotesEnabled: v })),
    setVipPinBoost: (v: boolean) => setPrefs((p) => ({ ...p, vipPinBoost: v })),
    setProfileSidebarOpen: (v: boolean) =>
      setPrefs((p) => ({ ...p, profileSidebarOpen: v })),
  };
}
