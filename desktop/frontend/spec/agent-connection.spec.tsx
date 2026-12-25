import { act, createContext, useContext } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { INITIAL_SETTINGS } from "../src/data/settingsDefaults";
import { setCurrentLanguage } from "../src/i18n";
import { useAgentStore } from "../src/state/useAgentStore";
import { AgentCopilotPane } from "../src/components/ai/AgentCopilotPane";
import {
  installResizeObserverStub,
  MOCK_AGENT_ENGINES,
  MOCK_KB_SCAN,
  MOCK_RUNNING_TURN_RESULT,
  setNativeInputValue,
} from "../src/components/ai/agentCopilotTestFixture";

const agentApi = vi.hoisted(() => ({
  probeEngines: vi.fn(),
  listSessions: vi.fn(),
  getSessionTurns: vi.fn(),
  inspectKnowledgeDirectory: vi.fn(),
}));
const ctx = createContext<unknown>(null);
vi.mock("../src/services/backendClient", () => ({
  agentApi,
  profileApi: {},
  parseBackendError: vi.fn(),
}));
vi.mock("../src/state/AppContext", () => ({ useApp: () => useContext(ctx) }));

let root: Root;
let store: ReturnType<typeof useAgentStore>;
function Pane({
  profile,
  open,
  engine = "codex",
}: {
  profile: string;
  open: boolean;
  engine?: "codex" | "omni";
}) {
  const workspace = {
    activeProfileId: profile,
    settings: {
      ...INITIAL_SETTINGS,
      agentActiveEngine: engine,
      agentEngineChosen: true,
    },
    applySettingsFromBackend: vi.fn(),
    pushToast: vi.fn(),
  };
  store = useAgentStore({ ...workspace, aiOpen: open });
  return (
    <ctx.Provider
      value={{ workspace, agentStore: store, aiStore: { aiOpen: open } }}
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
    </ctx.Provider>
  );
}
async function render(profile = "work", open = true) {
  await act(async () => root.render(<Pane profile={profile} open={open} />));
}
const input = () =>
  document.querySelector<HTMLTextAreaElement>(".agent-composer-textarea")!;
const status = () => document.querySelector(".agent-connect")?.textContent;
beforeEach(() => {
  installResizeObserverStub();
  vi.resetAllMocks();
  setCurrentLanguage("zh-CN");
  agentApi.probeEngines.mockResolvedValue(MOCK_AGENT_ENGINES);
  agentApi.listSessions.mockResolvedValue([]);
  agentApi.getSessionTurns.mockResolvedValue([]);
  agentApi.inspectKnowledgeDirectory.mockResolvedValue(MOCK_KB_SCAN);
  document.body.innerHTML = "<div id='root'></div>";
  root = createRoot(document.getElementById("root")!);
});
afterEach(async () => {
  await act(async () => root.unmount());
});

it("首次展开时探测并恢复对话，收起再展开复用现有会话", async () => {
  let resolveProbe!: (result: unknown) => void;
  let resolveTurns!: (result: unknown) => void;
  agentApi.probeEngines.mockReturnValueOnce(
    new Promise((resolve) => {
      resolveProbe = resolve;
    }),
  );
  agentApi.listSessions.mockResolvedValueOnce([
    MOCK_RUNNING_TURN_RESULT.session,
  ]);
  agentApi.getSessionTurns.mockReturnValueOnce(
    new Promise((resolve) => {
      resolveTurns = resolve;
    }),
  );
  await render("work", false);
  expect(agentApi.probeEngines).not.toHaveBeenCalled();
  await render();
  expect(status()).toContain("正在连接 Codex");
  expect(document.querySelector(".ai-card-tinted")).toBeNull();
  await act(async () => resolveProbe(MOCK_AGENT_ENGINES));
  expect(status()).toContain("正在加载会话记录");
  expect(input()).toBeNull();
  await act(async () => resolveTurns([MOCK_RUNNING_TURN_RESULT.userTurn]));
  expect(status()).toContain("已恢复上次对话");
  expect(document.querySelector(".agent-user-bubble")).not.toBeNull();
  await act(async () => setNativeInputValue(input(), "待补充"));
  await render("work", false);
  await render();
  expect(agentApi.probeEngines).toHaveBeenCalledTimes(1);
  expect(input().value).toBe("待补充");
  await act(async () => store.refreshProbe());
  expect(input().value).toBe("待补充");
});

it("故障可分别重试，真实未登录才显示登录引导", async () => {
  agentApi.probeEngines.mockRejectedValueOnce(Error("offline"));
  agentApi.listSessions.mockRejectedValueOnce(Error("unavailable"));
  await render();
  expect(status()).toContain("暂时无法连接 Codex");
  const retry = () =>
    act(async () =>
      document
        .querySelector<HTMLButtonElement>(".agent-connect button")!
        .click(),
    );
  await retry();
  expect(status()).toContain("会话记录加载失败");
  await retry();
  expect(input()).not.toBeNull();
  agentApi.probeEngines.mockResolvedValueOnce([
    { ...MOCK_AGENT_ENGINES[0], authenticated: false },
  ]);
  await act(async () => store.refreshProbe());
  expect(document.querySelector(".ai-card-tinted")).not.toBeNull();
  expect(status()).toBeUndefined();
});

it("同一工作空间切换引擎时，各自保留输入和技能", async () => {
  const omni = (profile = "work") =>
    act(async () => root.render(<Pane profile={profile} open engine="omni" />));
  await omni();
  await act(async () => setNativeInputValue(input(), "/triage"));
  await act(async () =>
    document.querySelector<HTMLButtonElement>(".agent-slash-item")!.click(),
  );
  const skill = () =>
    document.querySelector(".agent-active-skill-chip")?.textContent;
  expect(skill()).toContain("/triage");
  await act(async () => setNativeInputValue(input(), "Omni 待发送"));
  await render();
  expect(input().value).toBe("");
  expect(skill()).toBeUndefined();
  await act(async () => setNativeInputValue(input(), "另一份输入"));
  await omni();
  expect(input().value).toBe("Omni 待发送");
  expect(skill()).toContain("/triage");
  await render();
  expect(input().value).toBe("另一份输入");
  await omni("other");
  expect(input().value).toBe("");
  expect(skill()).toBeUndefined();
});

it("切换工作空间后丢弃之前返回的引擎状态和历史记录", async () => {
  let resolveProbe!: (result: unknown) => void;
  let resolveHistory!: (result: unknown) => void;
  agentApi.probeEngines.mockReturnValueOnce(
    new Promise((resolve) => {
      resolveProbe = resolve;
    }),
  );
  agentApi.listSessions.mockReturnValueOnce(
    new Promise((resolve) => {
      resolveHistory = resolve;
    }),
  );
  await render();
  await render("personal");
  await act(async () => {
    resolveProbe([]);
    resolveHistory([MOCK_RUNNING_TURN_RESULT.session]);
  });
  expect(store.activeEngineStatus?.authenticated).toBe(true);
  expect(store.activeSessionId).toBe("");
  expect(agentApi.getSessionTurns).not.toHaveBeenCalled();
  expect(input()).not.toBeNull();
});
