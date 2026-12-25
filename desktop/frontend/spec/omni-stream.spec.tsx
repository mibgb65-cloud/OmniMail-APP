import { act, useContext } from "react";
import { createRoot } from "react-dom/client";
import { expect, it, vi } from "vitest";
import { ctx, Harness } from "./omniHarness";
import { setCurrentLanguage } from "../src/i18n";
import { agentApi } from "../src/services/backendClient";
import {
  AGENT_EVENT_TURN_DELTA,
  emitAgentEvent,
} from "../src/state/agentEventDispatch";
import {
  applyToolTraceToTurns,
  applyTurnDeltaToTurns,
  mergeSubmittedTurnPair,
} from "../src/state/agentTurnMerge";
import { mergeAgentHistory } from "../src/state/mergeAgentHistory";
import type { AgentTurn, AgentTurnDeltaEvent } from "../src/types/agent";
import {
  installResizeObserverStub,
  MOCK_AGENT_ENGINES,
  MOCK_KB_SCAN,
  MOCK_RUNNING_TURN_RESULT as pair,
} from "../src/components/ai/agentCopilotTestFixture";

vi.mock("../src/services/backendClient", () => ({
  agentApi: {
    probeEngines: async () => [
      { ...MOCK_AGENT_ENGINES.find((e) => e.id === "omni"), preferred: true },
    ],
    inspectKnowledgeDirectory: async () => MOCK_KB_SCAN,
    listSessions: async () => [{ ...pair.session, engine: "omni" }],
    getSessionTurns: async () => [pair.userTurn, saved],
    cancelTurn: vi.fn(async () => {}),
  },
  profileApi: { updateAppSettings: vi.fn() },
  parseBackendError: (err: unknown) => ({ message: String(err) }),
}));
vi.mock("../src/state/AppContext", () => ({ useApp: () => useContext(ctx) }));

function update(
  seq: number,
  streamSeq: number,
  contentSnapshot: string,
  status: AgentTurn["status"] = "running",
): AgentTurnDeltaEvent {
  return {
    profileId: "work",
    sessionId: "s1",
    turnId: "a1",
    engine: "omni",
    status,
    contentSnapshot,
    progress: {
      canSteer: false,
      omni: { seq, streamSeq, calls: 2, tools: 1, mode: "tools" },
    },
  };
}
const saved = applyTurnDeltaToTurns([], update(4, 0, ""))[0];

it("同名工具按调用编号独立结束，迟到的运行事件不能重开已完成的调用", () => {
  let turns = [saved];
  function emit(callId: string, status: string) {
    turns = applyToolTraceToTurns(turns, {
      profileId: "work",
      sessionId: "s1",
      turnId: "a1",
      engine: "omni",
      toolName: "find_free_slots",
      callId,
      status,
      durationMs: 10,
      summary: callId,
    });
  }
  emit("c1", "running");
  emit("c2", "running");
  emit("c2", "allowed");
  emit("c2", "running");
  expect(
    turns[0].toolTraces.map(({ callId, status }) => [callId, status]),
  ).toEqual([
    ["c1", "running"],
    ["c2", "allowed"],
  ]);
  emit("c1", "denied");
  expect(turns[0].toolTraces.map((t) => t.status)).toEqual([
    "denied",
    "allowed",
  ]);
});

it("同一步的正文逐段更新，工具步骤、终态和工作空间切换会挡住旧分片", async () => {
  installResizeObserverStub();
  setCurrentLanguage("zh-CN");
  document.body.innerHTML = "<main></main>";
  const root = createRoot(document.querySelector("main")!);
  const emit = async (event: AgentTurnDeltaEvent) =>
    act(async () => emitAgentEvent(AGENT_EVENT_TURN_DELTA, event));
  const bubble = () =>
    document.querySelector<HTMLElement>(".ai-chat-bubble.assistant");
  try {
    await act(async () => root.render(<Harness />));
    await emit(update(4, 1, "**周三**"));
    expect(bubble()?.dataset.streaming).toBe("true");
    expect(bubble()?.querySelector("strong")?.textContent).toBe("周三");
    await emit(update(4, 3, "周三下午"));
    await emit(update(4, 2, "较早"));
    await emit(update(4, 3, "重复"));
    await emit({ ...update(5, 0, "另一个工作空间"), profileId: "other" });
    expect(bubble()?.textContent).toBe("周三下午");
    await emit(update(5, 0, ""));
    await emit(update(4, 8, "已清除"));
    expect(bubble()).toBeNull();
    await emit(update(6, 1, "核对"));
    await emit(update(7, 0, "核对完成", "completed"));
    await emit(update(6, 9, "迟到"));
    expect(document.querySelectorAll(".ai-chat-bubble.assistant")).toHaveLength(
      1,
    );
    expect(bubble()?.dataset.streaming).toBe("false");
    expect(bubble()?.textContent).toBe("核对完成");
  } finally {
    await act(async () => root.unmount());
  }
});

it("正文先于提交响应到达或加载历史时仍保留最新内容", () => {
  const live = applyTurnDeltaToTurns([], update(4, 3, "最新"));
  const { nextTurns } = mergeSubmittedTurnPair(live, pair.userTurn, saved);
  expect(nextTurns.map((t) => t.content)).toEqual([
    pair.userTurn.content,
    "最新",
  ]);
  expect(mergeAgentHistory([pair.userTurn, saved], live)).toEqual([
    pair.userTurn,
    live[0],
  ]);
  const finished = applyTurnDeltaToTurns(
    live,
    update(5, 0, "已停止", "cancelled"),
  );
  expect(mergeAgentHistory(finished, live)).toEqual(finished);
  const stopped = [
    { ...live[0], status: "cancelled" as const, content: "已停止" },
  ];
  const late = applyTurnDeltaToTurns(live, update(4, 7, "停止前发出的预览"));
  expect(mergeAgentHistory(late, stopped)).toEqual(stopped);
  expect(mergeAgentHistory(finished, stopped)).toEqual(finished);
  expect(applyTurnDeltaToTurns(finished, update(4, 9, "迟到"))).toEqual(
    finished,
  );
});

it("停止请求先于终态通知返回时立即清除临时正文，忽略迟到的分片", async () => {
  installResizeObserverStub();
  setCurrentLanguage("zh-CN");
  document.body.innerHTML = "<main></main>";
  const root = createRoot(document.querySelector("main")!);
  const emit = async (event: AgentTurnDeltaEvent) =>
    act(async () => emitAgentEvent(AGENT_EVENT_TURN_DELTA, event));
  try {
    await act(async () => root.render(<Harness />));
    await emit(update(4, 1, "临时片段"));
    expect(document.body.textContent).toContain("临时片段");
    await act(async () =>
      document
        .querySelector<HTMLButtonElement>(".agent-interrupt-btn")!
        .click(),
    );
    expect(agentApi.cancelTurn).toHaveBeenCalledWith("a1");
    expect(document.body.textContent).not.toContain("临时片段");
    await emit(update(4, 2, "迟到的片段"));
    expect(document.body.textContent).not.toContain("迟到的片段");
    expect(document.querySelector(".agent-interrupt-btn")).toBeNull();
    await emit(update(5, 0, "任务已停止。", "cancelled"));
    expect(document.body.textContent).toContain("任务已停止。");
    expect(document.querySelector(".agent-connect-done")).toBeNull();
    await act(async () => setCurrentLanguage("en-US"));
    expect(document.body.textContent).toContain("Task stopped.");
  } finally {
    await act(async () => root.unmount());
    setCurrentLanguage("zh-CN");
  }
});
