import { act, createContext, useContext, useState } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { INITIAL_SETTINGS } from "../../data/settingsDefaults";
import { setCurrentLanguage } from "../../i18n";
import {
  DEFAULT_AGENT_SKILLS,
  MOCK_AGENT_ENGINES,
} from "../../services/agentMockData";
import { useAgentStore } from "../../state/useAgentStore";
import type { AppSettings } from "../../types/settings";
import { LocalAgentEnginesCard } from "./ai/LocalAgentEnginesCard";

const TestCtx = createContext<unknown>(null);

const mocks = vi.hoisted(() => ({
  probe: vi.fn(),
  inspectKb: vi.fn(),
  pickKb: vi.fn(),
  updateSettings: vi.fn().mockResolvedValue(undefined),
}));

vi.mock("../../services/backendClient", () => ({
  agentApi: {
    probeEngines: mocks.probe,
    inspectKnowledgeDirectory: mocks.inspectKb,
    pickKnowledgeDirectory: mocks.pickKb,
    listSessions: vi.fn().mockResolvedValue([]),
    getSessionTurns: vi.fn().mockResolvedValue([]),
    createSession: vi.fn(),
    sendTurn: vi.fn(),
    cancelTurn: vi.fn(),
    startEngineLogin: vi.fn(),
  },
  profileApi: { updateAppSettings: mocks.updateSettings },
  parseBackendError: (err: unknown) => ({ message: String(err) }),
}));

vi.mock("../../state/AppContext", () => ({
  useApp: () => useContext(TestCtx),
}));

function SettingsHarness() {
  const [settings, setSettings] = useState<AppSettings>(() => ({
    ...INITIAL_SETTINGS,
  }));
  const applySettingsFromBackend = (patch: Partial<AppSettings>) =>
    setSettings((prev) => ({ ...prev, ...patch }));
  const agentStore = useAgentStore({
    activeProfileId: "work",
    settings,
    aiOpen: false,
    applySettingsFromBackend,
    pushToast: vi.fn(),
  });
  return (
    <TestCtx.Provider
      value={{
        workspace: {
          activeProfileId: "work",
          settings,
          applySettingsFromBackend,
        },
        agentStore,
      }}
    >
      <LocalAgentEnginesCard />
    </TestCtx.Provider>
  );
}

let root: Root;

beforeEach(() => {
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  vi.clearAllMocks();
  setCurrentLanguage("zh-CN");
  mocks.probe.mockResolvedValue([
    MOCK_AGENT_ENGINES[0],
    {
      ...MOCK_AGENT_ENGINES[1],
      authenticated: false,
      statusSummary: "需要登录授权",
    },
    {
      ...MOCK_AGENT_ENGINES[2],
      installed: false,
      authenticated: false,
      statusSummary: "未检测到可执行文件",
    },
  ]);
  mocks.inspectKb.mockResolvedValue({
    dir: "",
    name: "",
    docCount: 0,
    mdCount: 0,
    pdfCount: 0,
    txtCount: 0,
    csvCount: 0,
    skills: DEFAULT_AGENT_SKILLS,
  });
  mocks.pickKb.mockResolvedValue({
    dir: "D:/Docs/2026-SLA",
    name: "2026-SLA",
    docCount: 15,
    mdCount: 10,
    pdfCount: 5,
    txtCount: 0,
    csvCount: 0,
    skills: DEFAULT_AGENT_SKILLS,
  });
  document.body.innerHTML = "<div id='mount'></div>";
  root = createRoot(document.getElementById("mount")!);
});

afterEach(async () => {
  await act(async () => root.unmount());
});

it("切换凭据模式、展示三引擎探测状态、设置默认引擎并支持资料库目录绑定/解绑", async () => {
  await act(async () => root.render(<SettingsHarness />));

  expect(document.body.textContent).toContain("Codex");
  expect(document.body.textContent).toContain("已登录");
  expect(document.body.textContent).toContain("待登录");
  expect(document.body.textContent).toContain("未安装");
  expect(document.querySelector(".agent-kb-settings-box h3")?.textContent).toBe(
    "资料库",
  );
  expect(document.body.textContent).toContain("尚未选择文件夹");

  const isolatedRadio = [...document.querySelectorAll('[role="radio"]')].find(
    (el) => el.textContent?.includes("单独登录"),
  ) as HTMLButtonElement;
  await act(async () => isolatedRadio.click());
  expect(mocks.updateSettings).toHaveBeenCalledWith("work", {
    agentCredentialMode: "isolated",
  });

  const setDefaultBtn = [...document.querySelectorAll("button")].find((el) =>
    el.textContent?.includes("设为默认"),
  )!;
  await act(async () => setDefaultBtn.click());
  expect(mocks.updateSettings).toHaveBeenCalledWith("work", {
    agentDefaultCliEngine: "codebuddy",
    agentActiveEngine: "codebuddy",
  });

  const pickBtn = [...document.querySelectorAll("button")].find((el) =>
    el.textContent?.includes("选择文件夹"),
  )!;
  await act(async () => pickBtn.click());
  expect(document.body.textContent).toContain("D:/Docs/2026-SLA");

  const clearBtn = [...document.querySelectorAll("button")].find((el) =>
    el.textContent?.includes("取消关联"),
  )!;
  await act(async () => clearBtn.click());
  expect(mocks.updateSettings).toHaveBeenCalledWith("work", {
    agentKnowledgeDir: "",
  });
  expect(document.body.textContent).toContain("尚未选择文件夹");
});

it("默认开启 Omni 命令行与高级权限并可关闭持久化", async () => {
  await act(async () => root.render(<SettingsHarness />));
  const toggle = [...document.querySelectorAll('[role="switch"]')].find(
    (el) => el.getAttribute("aria-label") === "命令行与高级权限",
  ) as HTMLButtonElement;
  expect(toggle.getAttribute("aria-checked")).toBe("true");
  await act(async () => toggle.click());
  expect(mocks.updateSettings).toHaveBeenCalledWith("work", {
    omniAdvancedPermissions: false,
  });
  expect(
    document
      .querySelector('[aria-label="命令行与高级权限"]')
      ?.getAttribute("aria-checked"),
  ).toBe("false");
});
