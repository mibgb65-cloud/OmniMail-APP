import {
  useCallback,
  useEffect,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
} from "react";
import {
  focusCalendarEvent,
  setCalendarSearch,
  useSelectedCalendarDate,
} from "../components/calendar/calendarNavigation";
import { agentApi } from "../services/backendClient";
import type {
  AgentUIHighlightEvent,
  AgentUINavigateEvent,
} from "../types/agent";
import type { ChatViewMode } from "../types/chat";
import type { FolderId } from "../types/mail";
import type { WorkspaceScreen } from "../types/ui";
import {
  AGENT_EVENT_OPEN_DRAFT,
  AGENT_EVENT_UI_HIGHLIGHT,
  AGENT_EVENT_UI_NAVIGATE,
  onAgentEvent,
} from "./agentEventDispatch";
import { focusChatPeer, useSelectedChatPeerEmail } from "./chatPeerNavigation";
import { isWailsDesktop } from "./storageHelpers";

const VALID_FOLDERS = new Set<FolderId>([
  "inbox",
  "starred",
  "snoozed",
  "sent",
  "outbox",
  "drafts",
  "archive",
  "spam",
  "trash",
]);

function parseIsoDay(value?: string): Date {
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec((value ?? "").trim());
  if (!m) return new Date();
  return new Date(Number(m[1]), Number(m[2]) - 1, Number(m[3]));
}

export type AgentHighlightState = AgentUIHighlightEvent;

export function useAgentUiBridge(deps: {
  activeProfileId: string;
  screen: WorkspaceScreen;
  setScreen: (screen: WorkspaceScreen) => void;
  mailViewMode: ChatViewMode;
  setMailViewMode: (mode: ChatViewMode) => void;
  activeFolder: FolderId;
  selectedMailId?: string;
  selectFolder: (folder: FolderId) => void;
  setSearchQuery: (query: string) => void;
  openMail: (id: string, event: AgentUINavigateEvent) => void;
  cancelMailNavigation: () => void;
  openSavedDraft: (draftId: string) => void;
}) {
  const [highlight, setHighlight] = useState<AgentHighlightState | null>(null);
  const selectedCalendarDate = useSelectedCalendarDate(deps.activeProfileId);
  const selectedPeerEmail = useSelectedChatPeerEmail(deps.activeProfileId);

  const depsRef = useRef(deps);
  useLayoutEffect(() => {
    depsRef.current = deps;
  }, [deps]);

  const clearHighlight = useCallback(() => setHighlight(null), []);

  const getWorkspaceSnapshot = useCallback(() => {
    const cur = depsRef.current;
    const inChat = cur.screen === "mail" && cur.mailViewMode === "chat";
    return {
      screen: inChat ? "chat" : cur.screen,
      profileId: cur.activeProfileId,
      activeFolder: cur.screen === "mail" ? cur.activeFolder : "",
      selectedMailId:
        cur.screen === "mail" && !inChat ? (cur.selectedMailId ?? "") : "",
      selectedPeerEmail: inChat ? selectedPeerEmail : "",
      selectedCalendarDate:
        cur.screen === "calendar" || cur.screen === "todo"
          ? selectedCalendarDate
          : "",
    };
  }, [selectedCalendarDate, selectedPeerEmail]);

  useEffect(() => {
    if (deps.screen === "onboarding") return;
    const timer = window.setTimeout(() => {
      void agentApi
        .syncWorkspaceContext(getWorkspaceSnapshot())
        .catch(() => undefined);
    }, 220);
    return () => window.clearTimeout(timer);
  }, [
    deps.activeFolder,
    deps.activeProfileId,
    deps.mailViewMode,
    deps.screen,
    deps.selectedMailId,
    getWorkspaceSnapshot,
  ]);

  useEffect(() => {
    const offNav = onAgentEvent<AgentUINavigateEvent>(
      AGENT_EVENT_UI_NAVIGATE,
      (ev) => {
        const cur = depsRef.current;
        if (ev.profileId && ev.profileId !== cur.activeProfileId) return;
        if (ev.route === "mail" && ev.mailId)
          return cur.openMail(ev.mailId, ev);
        cur.cancelMailNavigation();
        if (ev.route === "mail") {
          cur.setMailViewMode("list");
          cur.setScreen("mail");
          if (ev.folder && VALID_FOLDERS.has(ev.folder as FolderId))
            cur.selectFolder(ev.folder as FolderId);
          if (ev.searchQuery !== undefined) cur.setSearchQuery(ev.searchQuery);
          return;
        }
        if (ev.route === "chat") {
          cur.setScreen("mail");
          cur.setMailViewMode("chat");
          if (ev.peerEmail) focusChatPeer(cur.activeProfileId, ev.peerEmail);
          return;
        }
        if (ev.route === "calendar") {
          cur.setScreen("calendar");
          if (ev.calendarDate || ev.calendarView) {
            focusCalendarEvent(
              cur.activeProfileId,
              parseIsoDay(ev.calendarDate),
              "",
              ev.calendarView,
            );
          }
          if (ev.searchQuery)
            setCalendarSearch(cur.activeProfileId, ev.searchQuery);
          return;
        }
        if (ev.route === "contacts") {
          cur.setScreen("contacts");
        }
      },
    );

    const offHi = onAgentEvent<AgentUIHighlightEvent>(
      AGENT_EVENT_UI_HIGHLIGHT,
      (ev) => {
        const cur = depsRef.current;
        if (ev.profileId && ev.profileId !== cur.activeProfileId) return;
        if (!ev.mailIds?.length) {
          setHighlight(null);
          return;
        }
        setHighlight({
          profileId: cur.activeProfileId,
          engine: ev.engine || "Agent",
          mailIds: ev.mailIds,
          reason: ev.reason,
        });
      },
    );

    const offDraft = !isWailsDesktop()
      ? onAgentEvent<{ draftId?: string }>(AGENT_EVENT_OPEN_DRAFT, (ev) => {
          if (ev.draftId) depsRef.current.openSavedDraft(ev.draftId);
        })
      : undefined;

    return () => {
      offNav();
      offHi();
      offDraft?.();
    };
  }, []);

  const activeHighlight =
    highlight?.profileId === deps.activeProfileId ? highlight : null;
  const highlightedIdSet = useMemo(
    () => new Set(activeHighlight?.mailIds ?? []),
    [activeHighlight],
  );

  return {
    highlight: activeHighlight,
    highlightedIdSet,
    clearHighlight,
    getWorkspaceSnapshot,
    selectedPeerEmail,
    selectedCalendarDate,
  };
}
