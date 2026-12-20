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
import { LocalAgentEnginesCard } from "../src/components/settings/ai/LocalAgentEnginesCard";
import { INITIAL_SETTINGS } from "../src/data/settingsDefaults";
import { setCurrentLanguage } from "../src/i18n";
import { useAgentStore } from "../src/state/useAgentStore";
import type { AppSettings } from "../src/types/settings";

const TestCtx = createContext<unknown>(null);

const mocks = vi.hoisted(() => ({
  probe: vi.fn(),
  inspectKb: vi.fn(),
  sendTurn: vi.fn(),
  updateSettings: vi.fn().mockResolvedValue(undefined),
}));

vi.mock("../src/services/backendClient", () => ({
  agentApi: {
    probeEngines: mocks.probe,
    inspectKnowledgeDirectory: mocks.inspectKb,
    listSessions: vi.fn().mockResolvedValue([]),
    getSessionTurns: vi.fn().mockResolvedValue([]),
    createSession: vi.fn(),
    sendTurn: mocks.sendTurn,
    cancelTurn: vi.fn().mockResolvedValue(undefined),
    pickKnowledgeDirectory: vi.fn(),
    startEngineLogin: vi.fn(),
  },
  profileApi: { updateAppSettings: mocks.updateSettings },
  parseBackendError: (err: unknown) => ({ message: String(err) }),
}));

vi.mock("../src/state/AppContext", () => ({
  useApp: () => useContext(TestCtx),
}));

function SwitcherHarness() {
  const [settings, setSettings] = useState<AppSettings>({
    ...INITIAL_SETTINGS,
    agentActiveEngine: "codex",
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

it("支持侧栏与设置页搜索切换预设模型、输入自定义模型 ID、重置跟随默认并透传至 sendTurn", async () => {
  await act(async () => root.render(<SwitcherHarness />));

  const sidebarTrigger = document.querySelector<HTMLButtonElement>(
    ".agent-composer-bar .agent-model-trigger",
  )!;
  expect(sidebarTrigger.textContent).toContain("GPT-5.4");

  await act(async () => sidebarTrigger.click());
  const searchInput = document.querySelector<HTMLInputElement>(
    ".agent-model-search",
  )!;
  await act(async () => setNativeInputValue(searchInput, "gpt-5.4"));
  const focused = searchInput.getAttribute("aria-activedescendant");
  expect(document.getElementById(focused!)?.getAttribute("title")).toBe(
    "gpt-5.4",
  );
  await act(async () => {
    searchInput.dispatchEvent(
      new KeyboardEvent("keydown", { key: "Enter", bubbles: true }),
    );
  });
  expect(mocks.updateSettings).toHaveBeenCalledWith("work", {
    agentCodexModel: "gpt-5.4",
  });
  await act(async () => sidebarTrigger.click());
  const reopened = document.querySelector<HTMLInputElement>(
    ".agent-model-search",
  )!;
  expect(reopened.value).toBe("");
  await act(async () => setNativeInputValue(reopened, "mini"));
  const miniOpt = [
    ...document.querySelectorAll<HTMLButtonElement>('[role="option"]'),
  ].find((el) => el.textContent?.includes("GPT-5.4 Mini"))!;
  await act(async () => miniOpt.click());
  expect(mocks.updateSettings).toHaveBeenCalledWith("work", {
    agentCodexModel: "gpt-5.4-mini",
  });
  expect(sidebarTrigger.textContent).toContain("GPT-5.4 Mini");

  // 输入自定义模型 ID 并选中
  await act(async () => sidebarTrigger.click());
  const searchInput2 = document.querySelector<HTMLInputElement>(
    ".agent-model-search",
  )!;
  await act(async () => setNativeInputValue(searchInput2, "o4-high-custom"));
  const customOpt = [
    ...document.querySelectorAll<HTMLButtonElement>('[role="option"]'),
  ].find((el) => el.textContent?.includes("o4-high-custom"))!;
  await act(async () => customOpt.click());
  expect(mocks.updateSettings).toHaveBeenCalledWith("work", {
    agentCodexModel: "o4-high-custom",
  });

  // 发送对话轮次时携带选中的模型 ID
  mocks.sendTurn.mockResolvedValueOnce(MOCK_RUNNING_TURN_RESULT);
  const textarea = document.querySelector<HTMLTextAreaElement>(
    ".agent-composer-textarea",
  )!;
  await act(async () => setNativeInputValue(textarea, "总结这封邮件"));
  await act(async () =>
    document.querySelector<HTMLButtonElement>(".agent-send-btn")!.click(),
  );
  expect(mocks.sendTurn).toHaveBeenCalledWith(
    expect.objectContaining({
      engine: "codex",
      model: "o4-high-custom",
      prompt: "总结这封邮件",
    }),
  );

  // 在设置页卡片中切回跟随 CLI 默认 ("")
  const claudeTrigger = [
    ...document.querySelectorAll<HTMLButtonElement>(
      ".agent-engine-setting-row .agent-model-trigger",
    ),
  ][0]!;
  await act(async () => claudeTrigger.click());
  const defaultOpt = [
    ...document.querySelectorAll<HTMLButtonElement>('[role="option"]'),
  ].find((el) => el.textContent?.includes("跟随 CLI 默认"))!;
  await act(async () => defaultOpt.click());
  expect(mocks.updateSettings).toHaveBeenCalledWith("work", {
    agentCodexModel: "",
  });
});
