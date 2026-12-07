import { act, createContext, useContext, useState } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import {
  installResizeObserverStub,
  MOCK_AGENT_ENGINES,
  MOCK_KB_SCAN,
  MOCK_RUNNING_TURN_RESULT,
  setNativeInputValue,
} from "../src/components/ai/agentCopilotTestFixture";
import { AgentCopilotPane } from "../src/components/ai/AgentCopilotPane";
import { INITIAL_SETTINGS } from "../src/data/settingsDefaults";
import { setCurrentLanguage } from "../src/i18n";
import {
  AGENT_EVENT_PERM_REQUEST,
  emitAgentEvent,
} from "../src/state/agentEventDispatch";
import { useAgentStore } from "../src/state/useAgentStore";
import type { AppSettings } from "../src/types/settings";

const TestCtx = createContext<unknown>(null);

const mocks = vi.hoisted(() => ({
  probe: vi.fn(),
  inspectKb: vi.fn(),
  sendTurn: vi.fn(),
  resolvePerm: vi.fn().mockResolvedValue(undefined),
}));

vi.mock("../src/services/backendClient", () => ({
  agentApi: {
    probeEngines: mocks.probe,
    inspectKnowledgeDirectory: mocks.inspectKb,
    listSessions: vi.fn().mockResolvedValue([]),
    getSessionTurns: vi.fn().mockResolvedValue([]),
    createSession: vi.fn(),
    sendTurn: mocks.sendTurn,
    cancelTurn: vi.fn(),
    pickKnowledgeDirectory: vi.fn(),
    startEngineLogin: vi.fn(),
    resolveToolPermission: mocks.resolvePerm,
    listPendingToolPermissions: vi.fn().mockResolvedValue([]),
  },
  profileApi: { updateAppSettings: vi.fn().mockResolvedValue(undefined) },
  parseBackendError: (err: unknown) => ({ message: String(err) }),
}));

vi.mock("../src/components/ai/OmniAiSingleMailSection", () => ({
  OmniAiSingleMailSection: () => <div data-testid="omni-pane" />,
}));

vi.mock("../src/state/AppContext", () => ({
  useApp: () => useContext(TestCtx),
}));

function PermHarness() {
  const [settings, setSettings] = useState<AppSettings>({
    ...INITIAL_SETTINGS,
    agentActiveEngine: "codebuddy",
    agentDefaultCliEngine: "codebuddy",
  });
  const applySettingsFromBackend = (patch: Partial<AppSettings>) =>
    setSettings((prev) => ({ ...prev, ...patch }));
  const agentStore = useAgentStore({
    activeProfileId: "work",
    settings,
    aiOpen: true,
    applySettingsFromBackend,
    pushToast: vi.fn(),
  });
  return (
    <TestCtx.Provider
      value={{
        workspace: {
          screen: "mail",
          activeProfileId: "work",
          settings,
          setOverlay: vi.fn(),
          applySettingsFromBackend,
        },
        agentStore,
        composeStore: { openSavedDraft: vi.fn() },
        mcpStore: { setFocusedApprovalId: vi.fn() },
      }}
    >
      <AgentCopilotPane
        isDrawer={false}
        open={true}
        onClose={vi.fn()}
        resize={{
          min: 280,
          max: 640,
          width: 400,
          onResize: vi.fn(),
          onDragging: vi.fn(),
        }}
      />
    </TestCtx.Provider>
  );
}

let root: Root;

beforeEach(() => {
  installResizeObserverStub();
  vi.clearAllMocks();
  setCurrentLanguage("zh-CN");
  mocks.probe.mockResolvedValue(
    MOCK_AGENT_ENGINES.map((e) => ({
      ...e,
      installed: true,
      authenticated: true,
    })),
  );
  mocks.inspectKb.mockResolvedValue(MOCK_KB_SCAN);
  document.body.innerHTML = "<div id='mount'></div>";
  root = createRoot(document.getElementById("mount")!);
});

afterEach(async () => {
  await act(async () => root.unmount());
});

it("智能体请求外部工具权限时在侧栏内联展示允许本次/本会话允许/拒绝交互卡片", async () => {
  await act(async () => root.render(<PermHarness />));

  mocks.sendTurn.mockResolvedValueOnce({
    ...MOCK_RUNNING_TURN_RESULT,
    session: { ...MOCK_RUNNING_TURN_RESULT.session, engine: "codebuddy" },
  });
  const input = document.querySelector<HTMLTextAreaElement>(
    ".agent-composer-textarea",
  )!;
  await act(async () =>
    setNativeInputValue(input, "抓取邮件里的发布链接并导出笔记"),
  );
  await act(async () =>
    document
      .querySelector<HTMLButtonElement>(".ai-composer .btn-primary")!
      .click(),
  );

  await act(async () => {
    emitAgentEvent(AGENT_EVENT_PERM_REQUEST, {
      requestId: "aperm-101",
      profileId: "work",
      sessionId: "s1",
      turnId: "a1",
      engine: "codebuddy",
      toolName: "WebFetch",
      summary: "WebFetch · https://github.com/open-pencil/open-pencil/releases",
      detail: '{"url":"https://github.com/open-pencil/open-pencil/releases"}',
      riskLevel: "normal",
      createdAt: Date.now(),
    });
    emitAgentEvent(AGENT_EVENT_PERM_REQUEST, {
      requestId: "aperm-102",
      profileId: "work",
      sessionId: "s1",
      turnId: "a1",
      engine: "codebuddy",
      toolName: "Write",
      summary: "Write · release-summary.md",
      detail: '{"file_path":"release-summary.md"}',
      riskLevel: "elevated",
      createdAt: Date.now(),
    });
  });

  expect(document.querySelectorAll(".agent-perm-card")).toHaveLength(2);
  expect(document.body.textContent).toContain("智能体请求运行外部工具");
  expect(document.body.textContent).toContain("涉及修改或执行");

  const cards = [...document.querySelectorAll<HTMLElement>(".agent-perm-card")];
  const allowSessionBtn = [...cards[0].querySelectorAll("button")].find(
    (b) => b.textContent === "本会话允许",
  )!;
  await act(async () => allowSessionBtn.click());
  expect(mocks.resolvePerm).toHaveBeenCalledWith("aperm-101", "allow_session");
  expect(document.querySelectorAll(".agent-perm-card")).toHaveLength(1);

  const denyBtn = [
    ...document
      .querySelector<HTMLElement>(".agent-perm-card")!
      .querySelectorAll("button"),
  ].find((b) => b.textContent === "拒绝")!;
  await act(async () => denyBtn.click());
  expect(mocks.resolvePerm).toHaveBeenCalledWith("aperm-102", "deny");
  expect(document.querySelectorAll(".agent-perm-card")).toHaveLength(0);
});
