import { act, createContext, useContext, useState } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import {
  installResizeObserverStub,
  MOCK_AGENT_ENGINES,
  MOCK_KB_SCAN,
} from "../src/components/ai/agentCopilotTestFixture";
import { AgentCopilotPane } from "../src/components/ai/AgentCopilotPane";
import { INITIAL_SETTINGS } from "../src/data/settingsDefaults";
import { setCurrentLanguage } from "../src/i18n";
import {
  AGENT_EVENT_LOGIN_URL,
  emitAgentEvent,
} from "../src/state/agentEventDispatch";
import { useAgentStore } from "../src/state/useAgentStore";
import type { AppSettings } from "../src/types/settings";

const TestCtx = createContext<unknown>(null);

const mocks = vi.hoisted(() => ({
  probe: vi.fn(),
  inspectKb: vi.fn(),
  startLogin: vi.fn(),
  cancelLogin: vi.fn().mockResolvedValue(undefined),
  openExternalUrl: vi.fn().mockResolvedValue(undefined),
}));

vi.mock("../src/services/backendClient", () => ({
  agentApi: {
    probeEngines: mocks.probe,
    inspectKnowledgeDirectory: mocks.inspectKb,
    listSessions: vi.fn().mockResolvedValue([]),
    getSessionTurns: vi.fn().mockResolvedValue([]),
    createSession: vi.fn(),
    sendTurn: vi.fn(),
    cancelTurn: vi.fn(),
    pickKnowledgeDirectory: vi.fn(),
    startEngineLogin: mocks.startLogin,
    cancelEngineLogin: mocks.cancelLogin,
    openExternalUrl: mocks.openExternalUrl,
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

function LoginFallbackHarness() {
  const [settings, setSettings] = useState<AppSettings>({
    ...INITIAL_SETTINGS,
    agentActiveEngine: "codebuddy",
    agentDefaultCliEngine: "codebuddy",
  });
  const applySettingsFromBackend = (patch: Partial<AppSettings>) =>
    setSettings((prev) => ({ ...prev, ...patch }));
  const agentStore = useAgentStore({
    activeProfileId: "personal",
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
          activeProfileId: "personal",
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
  mocks.inspectKb.mockResolvedValue(MOCK_KB_SCAN);
  document.body.innerHTML = "<div id='mount'></div>";
  root = createRoot(document.getElementById("mount")!);
});

afterEach(async () => {
  await act(async () => root.unmount());
});

it("等待浏览器登录期间展示取消按钮与手动打开/复制授权链接兜底操作", async () => {
  mocks.probe.mockResolvedValue([
    MOCK_AGENT_ENGINES[0],
    {
      ...MOCK_AGENT_ENGINES[1],
      installed: true,
      authenticated: false,
      statusSummary: "已就绪 · 待浏览器授权",
    },
  ]);
  mocks.startLogin.mockImplementation(() => new Promise(() => {}));

  await act(async () => root.render(<LoginFallbackHarness />));

  const loginBtn = [
    ...document.querySelectorAll<HTMLButtonElement>(
      "aside#mail-ai-pane button",
    ),
  ].find((b) => b.textContent?.includes("一键登录授权"))!;
  expect(loginBtn).toBeTruthy();

  await act(async () => loginBtn.click());
  expect(document.body.textContent).toContain("等待浏览器完成登录…");

  const authUrl = "https://copilot.tencent.com/login?platform=CLI&state=test-1";
  await act(async () => {
    emitAgentEvent(AGENT_EVENT_LOGIN_URL, {
      profileId: "personal",
      engine: "codebuddy",
      authUrl,
    });
  });

  const openBtn = [
    ...document.querySelectorAll<HTMLButtonElement>(
      "aside#mail-ai-pane button",
    ),
  ].find((b) => b.textContent?.includes("手动打开登录页"))!;
  expect(openBtn).toBeTruthy();
  await act(async () => openBtn.click());
  expect(mocks.openExternalUrl).toHaveBeenCalledWith(authUrl);

  const cancelBtn = [
    ...document.querySelectorAll<HTMLButtonElement>(
      "aside#mail-ai-pane button",
    ),
  ].find((b) => b.textContent === "取消")!;
  expect(cancelBtn).toBeTruthy();
  await act(async () => cancelBtn.click());

  expect(mocks.cancelLogin).toHaveBeenCalledWith("codebuddy");
  expect(document.body.textContent).toContain("一键登录授权");
});
