import { act, useContext } from "react";
import { createRoot } from "react-dom/client";
import { expect, it, vi } from "vitest";
import { ctx } from "./omniHarness";
import { INITIAL_SETTINGS } from "../src/data/settingsDefaults";
import { setCurrentLanguage } from "../src/i18n";
import { useAgentRuntime } from "../src/state/useAgentRuntime";
import { AgentCopilotPane } from "../src/components/ai/AgentCopilotPane";
import {
  AGENT_EVENT_TURN_DELTA,
  emitAgentEvent,
} from "../src/state/agentEventDispatch";
import {
  installResizeObserverStub,
  MOCK_AGENT_ENGINES,
  MOCK_KB_SCAN,
  MOCK_RUNNING_TURN_RESULT as pair,
  setNativeInputValue,
} from "../src/components/ai/agentCopilotTestFixture";

const history = vi.hoisted(() => vi.fn());
const resolve = vi.hoisted(() => vi.fn());
vi.mock("../bindings/omnimail/services/agentservice", () => ({
  ResolveRunDecision: resolve,
  CancelTurn: vi.fn(),
}));
vi.mock("../src/services/backendClient", () => ({
  agentApi: {
    probeEngines: async () => MOCK_AGENT_ENGINES,
    inspectKnowledgeDirectory: async () => MOCK_KB_SCAN,
    listSessions: async () => [{ ...pair.session, engine: "omni" }],
    getSessionTurns: history,
  },
  profileApi: {},
  parseBackendError: vi.fn(),
}));
vi.mock("../src/state/AppContext", () => ({ useApp: () => useContext(ctx) }));
vi.mock("../src/state/useMcpStore", () => ({ useMcpStore: () => ({}) }));
vi.mock("../src/state/useAgentUiBridge", () => ({
  useAgentUiBridge: () => ({
    getWorkspaceSnapshot: () => ({ screen: "mail", profileId: "work" }),
  }),
}));

function Workspace({ locked }: { locked: boolean }) {
  const workspace = {
    activeProfileId: "work",
    activeProfile: { locked },
    screen: "mail",
    settings: {
      ...INITIAL_SETTINGS,
      aiEnabled: true,
      agentActiveEngine: "omni",
      agentEngineChosen: true,
    },
  };
  const app = {
    workspace,
    aiStore: { aiOpen: true },
    composeStore: {},
    mailStore: {},
    toastStore: {},
  };
  const runtime = useAgentRuntime(app as Parameters<typeof useAgentRuntime>[0]);
  return (
    <ctx.Provider value={{ ...app, ...runtime }}>
      <output>{runtime.agentStore.activeTurns.length}</output>
      <AgentCopilotPane
        onClose={vi.fn()}
        resize={{
          min: 280,
          max: 640,
          width: 320,
          onResize: vi.fn(),
          onDragging: vi.fn(),
        }}
      />
    </ctx.Provider>
  );
}

it("超时后输入继续只恢复原任务，其他文字仍需先处理暂停卡", async () => {
  installResizeObserverStub();
  setCurrentLanguage("zh-CN");
  history.mockResolvedValueOnce([
    pair.userTurn,
    {
      ...pair.assistantTurn,
      status: "interrupted",
      progress: {
        omni: {
          seq: 11,
          pausedBy: "timeout",
          mode: "tools",
          calls: 2,
          tools: 1,
        },
      },
    },
  ]);
  document.body.innerHTML = "<main></main>";
  const root = createRoot(document.querySelector("main")!);
  try {
    await act(async () => root.render(<Workspace locked={false} />));
    expect(document.querySelector(".omni-card")?.textContent).toContain(
      "已保存进度",
    );
    const input = document.querySelector<HTMLTextAreaElement>(
      ".agent-composer-textarea",
    )!;
    const send = document.querySelector<HTMLButtonElement>(".agent-send-btn")!;
    await act(async () => setNativeInputValue(input, "继续写另一封邮件"));
    expect(send.disabled).toBe(true);
    await act(async () => setNativeInputValue(input, "继续"));
    await act(async () => send.click());
    expect(resolve).toHaveBeenCalledWith("a1", 11, "resume", "");
    expect(input.value).toBe("");
  } finally {
    history.mockClear();
    await act(async () => root.unmount());
  }
});

it("流式回复中锁定后清除临时正文，解锁相同空间时只恢复已保存的进度", async () => {
  installResizeObserverStub();
  setCurrentLanguage("zh-CN");
  const assistant = { ...pair.assistantTurn, reasoningText: "" };
  const progress = (seq: number, streamSeq: number) => ({
    canSteer: false,
    omni: { seq, streamSeq, mode: "tools", calls: 2, tools: 1 },
  });
  history
    .mockResolvedValueOnce([
      pair.userTurn,
      { ...assistant, progress: progress(4, 0) },
    ])
    .mockResolvedValueOnce([
      pair.userTurn,
      {
        ...assistant,
        status: "interrupted",
        content: "任务已中断，可以继续。",
        progress: progress(5, 0),
      },
    ]);
  document.body.innerHTML = "<main></main>";
  const root = createRoot(document.querySelector("main")!);
  const render = (locked: boolean) =>
    act(async () => root.render(<Workspace locked={locked} />));
  const preview = (index: number) =>
    act(async () =>
      emitAgentEvent(AGENT_EVENT_TURN_DELTA, {
        profileId: "work",
        engine: "omni",
        sessionId: "s1",
        turnId: "a1",
        status: "running",
        progress: progress(4, index),
        contentSnapshot: "临时回复" + index,
      }),
    );
  try {
    await render(false);
    await preview(1);
    expect(document.body.textContent).toContain("临时回复1");
    await render(true);
    await preview(2);
    expect(document.querySelector("output")?.textContent).toBe("0");
    expect(document.body.textContent).not.toContain("临时回复");
    expect(history).toHaveBeenCalledTimes(1);
    await render(false);
    await preview(3);
    expect(history).toHaveBeenCalledTimes(2);
    expect(document.querySelector(".agent-interrupt-btn")).toBeNull();
    expect(document.querySelector(".omni-card")?.textContent).toContain(
      "任务已中断，要继续吗？",
    );
    expect(document.querySelector(".ai-chat-bubble.assistant")).toBeNull();
    expect(
      document
        .querySelector(".agent-composer-textarea")
        ?.getAttribute("placeholder"),
    ).toBe("请先处理上方的任务");
    expect(document.body.textContent).not.toContain("临时回复");
  } finally {
    await act(async () => root.unmount());
  }
});
