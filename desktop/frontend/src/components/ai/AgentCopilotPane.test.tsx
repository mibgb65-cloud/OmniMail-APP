import { act, createContext, useContext, useState } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { INITIAL_SETTINGS } from "../../data/settingsDefaults";
import { setCurrentLanguage } from "../../i18n";
import {
  AGENT_EVENT_TOOL_TRACE,
  AGENT_EVENT_TURN_DELTA,
  emitAgentEvent,
} from "../../state/agentEventDispatch";
import { useAgentStore } from "../../state/useAgentStore";
import type { AppSettings } from "../../types/settings";
import { AgentCopilotPane } from "./AgentCopilotPane";
import {
  installResizeObserverStub,
  MOCK_AGENT_ENGINES,
  MOCK_KB_SCAN,
  MOCK_RUNNING_TURN_RESULT,
  setNativeInputValue,
} from "./agentCopilotTestFixture";

const TestCtx = createContext<unknown>(null);
const RESIZE_STUB = {
  min: 280,
  max: 640,
  width: 400,
  onResize: vi.fn(),
  onDragging: vi.fn(),
};

const mocks = vi.hoisted(() => ({
  probe: vi.fn(),
  inspectKb: vi.fn(),
  sendTurn: vi.fn(),
  cancelTurn: vi.fn().mockResolvedValue(undefined),
  openDraft: vi.fn(),
  focusApproval: vi.fn(),
}));

vi.mock("../../services/backendClient", () => ({
  agentApi: {
    probeEngines: mocks.probe,
    inspectKnowledgeDirectory: mocks.inspectKb,
    listSessions: vi.fn().mockResolvedValue([]),
    getSessionTurns: vi.fn().mockResolvedValue([]),
    createSession: vi.fn(),
    sendTurn: mocks.sendTurn,
    cancelTurn: mocks.cancelTurn,
    pickKnowledgeDirectory: vi.fn(),
    startEngineLogin: vi.fn(),
  },
  profileApi: { updateAppSettings: vi.fn().mockResolvedValue(undefined) },
  parseBackendError: (err: unknown) => ({ message: String(err) }),
}));

vi.mock("../../state/AppContext", () => ({
  useApp: () => useContext(TestCtx),
}));

function Harness() {
  const [settings, setSettings] = useState<AppSettings>({
    ...INITIAL_SETTINGS,
    agentActiveEngine: "omni",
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
          settings,
          setOverlay: vi.fn(),
          applySettingsFromBackend,
        },
        agentStore,
        composeStore: { openSavedDraft: mocks.openDraft },
        mcpStore: { setFocusedApprovalId: mocks.focusApproval },
      }}
    >
      <div onContextMenu={(event) => event.preventDefault()}>
        <AgentCopilotPane onClose={vi.fn()} resize={RESIZE_STUB} />
      </div>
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

it("支持首选智能体、/ 技能菜单、推理折叠、MCP 轨迹实时更新与中断本轮", async () => {
  await act(async () => root.render(<Harness />));
  expect(document.querySelector(".agent-copilot-header")?.textContent).toBe(
    "Codex",
  );
  expect(document.body.textContent).toContain("资料库：报价库（只读）");
  expect(document.body.textContent).toContain("参考资料库起草回复");

  const input = document.querySelector<HTMLTextAreaElement>(
    ".agent-composer-textarea",
  )!;
  await act(async () => setNativeInputValue(input, "/reply-with-kb"));
  expect(document.querySelector(".agent-slash-menu")?.textContent).toContain(
    "/reply-with-library",
  );
  await act(async () =>
    document.querySelector<HTMLButtonElement>(".agent-slash-item")!.click(),
  );
  expect(
    document.querySelector(".agent-active-skill-chip")?.textContent,
  ).toContain("/reply-with-library");

  mocks.sendTurn.mockResolvedValueOnce(MOCK_RUNNING_TURN_RESULT);
  await act(async () => setNativeInputValue(input, "回复陈总"));
  await act(async () =>
    document
      .querySelector<HTMLButtonElement>(".ai-composer .btn-primary")!
      .click(),
  );
  const userTurn = document.querySelector(".agent-user-bubble")!;
  expect(userTurn.classList.contains("selectable")).toBe(true);
  const menu = () =>
    new MouseEvent("contextmenu", { bubbles: true, cancelable: true });
  window.getSelection()!.selectAllChildren(userTurn);
  expect(userTurn.dispatchEvent(menu())).toBe(true);
  window.getSelection()!.removeAllRanges();
  expect(userTurn.dispatchEvent(menu())).toBe(false);
  expect(userTurn.textContent).toContain("/reply-with-library");
  expect(userTurn.textContent).not.toContain("/reply-with-kb");
  expect(document.body.textContent).toContain("思考中");
  const rToggle = document.querySelector<HTMLButtonElement>(
    ".agent-reasoning-toggle",
  )!;
  expect(rToggle.getAttribute("aria-expanded")).toBe("false");
  await act(async () => rToggle.click());
  expect(rToggle.getAttribute("aria-expanded")).toBe("true");
  expect(document.body.textContent).toContain("正在检索 SLA 条款…");

  await act(async () => {
    emitAgentEvent(AGENT_EVENT_TOOL_TRACE, {
      profileId: "work",
      sessionId: "s1",
      turnId: "a1",
      engine: "codex",
      toolName: "ui_open_compose_prefill",
      summary: "已弹出写信窗草稿",
      status: "allowed",
      durationMs: 36,
      draftId: "draft-88",
      createdAt: Date.now(),
    });
    emitAgentEvent(AGENT_EVENT_TURN_DELTA, {
      profileId: "work",
      sessionId: "s1",
      turnId: "a1",
      engine: "codex",
      status: "running",
      contentDelta: "已为您填入企业版报价。",
    });
  });

  const trace = document.querySelector<HTMLButtonElement>(".agent-trace-head")!;
  expect(trace.getAttribute("aria-expanded")).toBe("false");
  await act(async () => trace.click());
  const step = document.querySelector<HTMLElement>(".agent-trace-row")!;
  expect(step.title).toContain("ui_open_compose_prefill");
  expect(step.textContent).toContain("起草并打开写信窗口");
  await act(async () =>
    [...document.querySelectorAll("button")]
      .find((b) => b.textContent?.includes("查看草稿"))!
      .click(),
  );
  expect(mocks.openDraft).toHaveBeenCalledWith("draft-88");

  await act(async () =>
    document.querySelector<HTMLButtonElement>(".agent-interrupt-btn")!.click(),
  );
  expect(mocks.cancelTurn).toHaveBeenCalledWith("a1");
  expect(document.body.textContent).toContain("已停止执行");
});
