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

vi.mock("../src/components/ai/OmniAiSingleMailSection", () => ({
  OmniAiSingleMailSection: () => <div data-testid="omni-pane" />,
}));

vi.mock("../src/state/AppContext", () => ({
  useApp: () => useContext(TestCtx),
}));

function EnterpriseHarness() {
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
      <LocalAgentEnginesCard />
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

it("识别本机已装 WorkBuddy 桌面端时展示清晰引导，并支持切换企业专属域名先落库再登录", async () => {
  mocks.probe.mockResolvedValue([
    MOCK_AGENT_ENGINES[0],
    {
      ...MOCK_AGENT_ENGINES[1],
      installed: false,
      canAutoInstall: true,
      desktopDetected: true,
      authenticated: false,
      statusSummary: "已检测到本机 WorkBuddy · 点击即可启用协同组件并登录",
    },
  ]);

  await act(async () => root.render(<EnterpriseHarness />));

  expect(document.body.textContent).toContain(
    "已检测到本机 WorkBuddy · 需启用协同组件",
  );
  expect(document.body.textContent).toContain("待启用组件");

  // 展开侧栏账号环境 CustomSelect 并切换至「企业专属域名 / 私有化部署」
  const modeBtn = document.querySelector<HTMLButtonElement>(
    'button[aria-label="选择 WorkBuddy 账号版本与登录环境"]',
  )!;
  expect(modeBtn).toBeTruthy();
  await act(async () => modeBtn.click());

  const selfHostedOption = [
    ...document.querySelectorAll<HTMLElement>('[role="option"]'),
  ].find((el) => el.textContent?.includes("企业专属域名 / 私有化部署"))!;
  expect(selfHostedOption).toBeTruthy();
  await act(async () => selfHostedOption.click());
  expect(mocks.updateSettings).toHaveBeenCalledWith({
    agentCodebuddyAuthMode: "selfhosted",
  });

  // 输入企业域名后直接点击「一键安装并扫码授权」，确保域名先落盘再触发登录
  const urlInput = document.querySelector<HTMLInputElement>(
    "aside#mail-ai-pane input[type='url']",
  )!;
  expect(urlInput).toBeTruthy();
  const setter = Object.getOwnPropertyDescriptor(
    HTMLInputElement.prototype,
    "value",
  )?.set;
  await act(async () => {
    setter?.call(urlInput, "https://corp.sso.copilot.tencent.com");
    urlInput.dispatchEvent(new Event("input", { bubbles: true }));
  });

  const loginBtn = [
    ...document.querySelectorAll<HTMLButtonElement>(
      "aside#mail-ai-pane button",
    ),
  ].find((b) => b.textContent?.includes("一键安装并扫码授权"))!;
  await act(async () => loginBtn.click());

  expect(mocks.updateSettings).toHaveBeenCalledWith({
    agentCodebuddyAuthMode: "selfhosted",
    agentCodebuddyEndpoint: "https://corp.sso.copilot.tencent.com",
  });
  expect(mocks.startLogin).toHaveBeenCalledWith("codebuddy");
});
