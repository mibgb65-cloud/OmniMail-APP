import { act, createContext, useContext } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { useCalendarTarget } from "../components/calendar/calendarNavigation";
import { AgentInboxFocusBanner } from "../components/mail/AgentInboxFocusBanner";
import { setCurrentLanguage } from "../i18n";
import {
  AGENT_EVENT_UI_HIGHLIGHT,
  AGENT_EVENT_UI_NAVIGATE,
  emitAgentEvent,
} from "./agentEventDispatch";
import { useSelectedChatPeerEmail } from "./chatPeerNavigation";
import { useAgentUiBridge } from "./useAgentUiBridge";
import type { ChatViewMode } from "../types/chat";
import type { FolderId } from "../types/mail";
import type { WorkspaceScreen } from "../types/ui";

const TestCtx = createContext<unknown>(null);

const navCalls = {
  setScreen: vi.fn<(s: WorkspaceScreen) => void>(),
  setMailViewMode: vi.fn<(m: ChatViewMode) => void>(),
  selectFolder: vi.fn<(f: FolderId) => void>(),
  setSearchQuery: vi.fn<(q: string) => void>(),
  openMail: vi.fn<(id: string) => void>(),
  openSavedDraft: vi.fn<(id: string) => void>(),
};

vi.mock("../services/backendClient", () => ({
  agentApi: {
    syncWorkspaceContext: vi.fn().mockResolvedValue(undefined),
  },
}));

vi.mock("./AppContext", () => ({
  useApp: () => useContext(TestCtx),
}));

function BridgeProbe({ profileId }: { profileId: string }) {
  const agentBridge = useAgentUiBridge({
    activeProfileId: profileId,
    screen: "mail",
    setScreen: navCalls.setScreen,
    mailViewMode: "list",
    setMailViewMode: navCalls.setMailViewMode,
    activeFolder: "inbox",
    selectedMailId: "mail-1",
    selectFolder: navCalls.selectFolder,
    setSearchQuery: navCalls.setSearchQuery,
    openMail: navCalls.openMail,
    cancelMailNavigation: vi.fn(),
    openSavedDraft: navCalls.openSavedDraft,
  });
  const calTarget = useCalendarTarget(profileId);
  const peer = useSelectedChatPeerEmail(profileId);
  return (
    <TestCtx.Provider value={{ agentBridge }}>
      <AgentInboxFocusBanner />
      <span data-testid="cal-view">{calTarget?.view ?? ""}</span>
      <span data-testid="chat-peer">{peer}</span>
      <span data-testid="hi-ids">
        {[...agentBridge.highlightedIdSet].join(",")}
      </span>
    </TestCtx.Provider>
  );
}

let root: Root;

beforeEach(() => {
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  vi.clearAllMocks();
  setCurrentLanguage("zh-CN");
  document.body.innerHTML = "<div id='mount'></div>";
  root = createRoot(document.getElementById("mount")!);
});

afterEach(async () => {
  await act(async () => root.unmount());
});

it("处理 ui_navigate 跨屏跳转、ui_highlight 聚焦横幅清除以及切换 Profile 隔离", async () => {
  await act(async () => root.render(<BridgeProbe profileId="work" />));

  await act(async () => {
    emitAgentEvent(AGENT_EVENT_UI_NAVIGATE, {
      profileId: "work",
      engine: "codex",
      route: "calendar",
      calendarDate: "2026-12-08",
      calendarView: "agenda",
    });
  });
  expect(navCalls.setScreen).toHaveBeenCalledWith("calendar");
  expect(document.querySelector('[data-testid="cal-view"]')?.textContent).toBe(
    "agenda",
  );

  await act(async () => {
    emitAgentEvent(AGENT_EVENT_UI_NAVIGATE, {
      profileId: "work",
      engine: "claude",
      route: "chat",
      peerEmail: "Sarah.Chen@Partner.io",
    });
  });
  expect(navCalls.setMailViewMode).toHaveBeenCalledWith("chat");
  expect(document.querySelector('[data-testid="chat-peer"]')?.textContent).toBe(
    "sarah.chen@partner.io",
  );

  await act(async () => {
    emitAgentEvent(AGENT_EVENT_UI_NAVIGATE, {
      profileId: "work",
      engine: "agy",
      route: "mail",
      folder: "starred",
      mailId: "mail-42",
    });
  });
  expect(navCalls.selectFolder).not.toHaveBeenCalled();
  expect(navCalls.openMail).toHaveBeenCalledWith(
    "mail-42",
    expect.objectContaining({ folder: "starred" }),
  );
  await act(async () => {
    emitAgentEvent(AGENT_EVENT_UI_NAVIGATE, {
      route: "mail",
      folder: "starred",
      searchQuery: "subject",
    });
  });
  expect(navCalls.selectFolder).toHaveBeenCalledWith("starred");
  expect(navCalls.setSearchQuery).toHaveBeenCalledWith("subject");

  await act(async () => {
    emitAgentEvent(AGENT_EVENT_UI_HIGHLIGHT, {
      profileId: "work",
      engine: "codex",
      mailIds: ["mail-1", "mail-2"],
      reason: "3 封今日待跟进客户询价",
    });
  });
  expect(document.body.textContent).toContain("3 封今日待跟进客户询价");
  expect(document.body.textContent).toContain("已标出 2 封");
  expect(document.querySelector('[data-testid="hi-ids"]')?.textContent).toBe(
    "mail-1,mail-2",
  );

  // 切换到 personal 空间后，work 空间的高亮状态必须立即隔离不可见
  await act(async () => root.render(<BridgeProbe profileId="personal" />));
  expect(document.querySelector(".agent-inbox-focus-banner")).toBeNull();
  expect(document.querySelector('[data-testid="hi-ids"]')?.textContent).toBe(
    "",
  );

  // 切回 work 后点击清除按钮可移除横幅
  await act(async () => root.render(<BridgeProbe profileId="work" />));
  expect(document.querySelector(".agent-inbox-focus-banner")).not.toBeNull();
  await act(async () =>
    [...document.querySelectorAll("button")]
      .find((b) => b.textContent?.includes("清除"))!
      .click(),
  );
  expect(document.querySelector(".agent-inbox-focus-banner")).toBeNull();
});
