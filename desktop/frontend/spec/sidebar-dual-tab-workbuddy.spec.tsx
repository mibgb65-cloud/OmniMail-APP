import { act, createContext, useContext, useState } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import {
  installResizeObserverStub,
  MOCK_AGENT_ENGINES,
  MOCK_KB_SCAN,
} from "../src/components/ai/agentCopilotTestFixture";
import { AgentCopilotPane } from "../src/components/ai/AgentCopilotPane";
import { LocalAgentEnginesCard } from "../src/components/settings/ai/LocalAgentEnginesCard";
import { INITIAL_SETTINGS } from "../src/data/settingsDefaults";
import { setCurrentLanguage } from "../src/i18n";
import { useAgentStore } from "../src/state/useAgentStore";
import type { AppSettings } from "../src/types/settings";

const TestCtx = createContext<unknown>(null);

const mocks = vi.hoisted(() => ({
  probe: vi.fn(),
  inspectKb: vi.fn(),
  startLogin: vi.fn().mockResolvedValue({ loginId: "l1", engine: "codebuddy" }),
  updateSettings: vi.fn().mockResolvedValue(undefined),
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
  },
  profileApi: { updateAppSettings: mocks.updateSettings },
  parseBackendError: (err: unknown) => ({ message: String(err) }),
}));

vi.mock("../src/state/AppContext", () => ({
  useApp: () => useContext(TestCtx),
}));

function AgentSidebarHarness() {
  const [settings, setSettings] = useState<AppSettings>({
    ...INITIAL_SETTINGS,
    agentActiveEngine: "omni",
    agentDefaultCliEngine: "codex",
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
        onClose={vi.fn()}
        resize={{
          min: 280,
          max: 640,
          width: 400,
          onResize: vi.fn(),
          onDragging: vi.fn(),
        }}
      />
      <LocalAgentEnginesCard />
    </TestCtx.Provider>
  );
}

let root: Root;

beforeEach(() => {
  installResizeObserverStub();
  vi.clearAllMocks();
  setCurrentLanguage("zh-CN");
  mocks.probe.mockResolvedValue(MOCK_AGENT_ENGINES);
  mocks.inspectKb.mockResolvedValue(MOCK_KB_SCAN);
  document.body.innerHTML = "<div id='mount'></div>";
  root = createRoot(document.getElementById("mount")!);
});

afterEach(async () => {
  await act(async () => root.unmount());
});

it("旧空间的 Omni 配置直接打开首选智能体，设置页切换后实时联动", async () => {
  await act(async () => root.render(<AgentSidebarHarness />));

  const sidebar = document.querySelector(".agent-copilot-pane")!;
  expect(sidebar.querySelector("[role=combobox]")?.textContent).toBe("Codex");
  expect(sidebar.textContent).not.toContain("Omni AI");
  expect(sidebar.querySelector("[role=tablist]")).toBeNull();
  const wbRow = [
    ...document.querySelectorAll<HTMLElement>(".agent-engine-setting-row"),
  ].find((el) => el.textContent?.includes("WorkBuddy / CodeBuddy"))!;
  expect(wbRow).toBeTruthy();
  const setDefaultBtn = [...wbRow.querySelectorAll("button")].find((b) =>
    b.textContent?.includes("设为默认"),
  )!;
  await act(async () => setDefaultBtn.click());
  expect(sidebar.querySelector("[role=combobox]")?.textContent).toBe(
    "WorkBuddy",
  );
  expect(mocks.updateSettings).toHaveBeenCalledWith("work", {
    agentActiveEngine: "codebuddy",
    agentDefaultCliEngine: "codebuddy",
  });
  expect(
    document.querySelector(".agent-composer-bar .agent-model-trigger")
      ?.textContent,
  ).toContain("Auto · 智能路由");
});

it("WorkBuddy 未安装独立 CLI 但可自动引导时展示「安装并扫码授权」按钮并打开登录页", async () => {
  mocks.probe
    .mockResolvedValueOnce([
      MOCK_AGENT_ENGINES[0],
      {
        ...MOCK_AGENT_ENGINES[1],
        installed: false,
        canAutoInstall: true,
        authenticated: false,
        statusSummary: "尚未安装独立 CodeBuddy CLI · 支持一键安装并扫码授权",
      },
    ])
    .mockResolvedValueOnce(MOCK_AGENT_ENGINES);

  await act(async () => root.render(<AgentSidebarHarness />));
  const wbRow = [
    ...document.querySelectorAll<HTMLElement>(".agent-engine-setting-row"),
  ].find((el) => el.textContent?.includes("WorkBuddy / CodeBuddy"))!;
  const setDefaultBtn = [...wbRow.querySelectorAll("button")].find((b) =>
    b.textContent?.includes("设为默认"),
  )!;
  await act(async () => setDefaultBtn.click());

  const installBtn = [...document.querySelectorAll("button")].find((b) =>
    b.textContent?.includes("安装并扫码授权"),
  )!;
  expect(installBtn).toBeTruthy();
  await act(async () => installBtn.click());
  expect(mocks.startLogin).toHaveBeenCalledWith("codebuddy");
  expect(
    document.querySelector(".agent-composer-bar .agent-model-trigger")
      ?.textContent,
  ).toContain("Auto · 智能路由");
});
