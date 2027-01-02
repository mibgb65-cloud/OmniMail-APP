import { act, useContext } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { ctx, Harness, prompt, send, pending } from "./omniHarness";
import { setCurrentLanguage } from "../src/i18n";
import { setDesktopBridgeReady } from "../src/state/storageHelpers";
import {
  AGENT_EVENT_MODELS_UPDATED,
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

const mock = vi.hoisted(() => ({
  send: vi.fn(),
  history: vi.fn(),
  model: vi.fn(),
}));
vi.mock("../bindings/omnimail/services/agentservice", () => ({
  AutomationModels: mock.model,
}));
vi.mock("../src/services/backendClient", () => ({
  agentApi: {
    probeEngines: async () => [
      {
        ...MOCK_AGENT_ENGINES.find((item) => item.id === "omni"),
        preferred: true,
        models: [{ id: "fixture", label: "fixture", efforts: ["low", "high"] }],
      },
    ],
    inspectKnowledgeDirectory: async () => MOCK_KB_SCAN,
    listSessions: async () => [{ ...pair.session, engine: "omni" }],
    getSessionTurns: mock.history,
    sendTurn: mock.send,
  },
  profileApi: { updateAppSettings: vi.fn() },
  parseBackendError: (err: unknown) => ({ message: String(err) }),
}));
vi.mock("../src/state/AppContext", () => ({ useApp: () => useContext(ctx) }));

let root: Root;
beforeEach(() => {
  installResizeObserverStub();
  setCurrentLanguage("zh-CN");
  document.body.innerHTML = "<main></main>";
  root = createRoot(document.querySelector("main")!);
  mock.history.mockResolvedValue([]);
  mock.send.mockResolvedValue({
    ...pair,
    session: { ...pair.session, engine: "omni" },
    assistantTurn: pending,
  });
});
afterEach(async () => {
  await act(async () => root.unmount());
  setDesktopBridgeReady(false);
  vi.clearAllMocks();
  localStorage.clear();
  vi.useRealTimers();
});

const picker = () =>
  document.querySelector<HTMLButtonElement>('[aria-label="思考强度"]');
async function openMenu() {
  await act(async () => picker()!.click());
  return [...document.querySelectorAll<HTMLButtonElement>('[role="option"]')];
}

it("仅列出模型提供的档位，重开侧栏保留选择，按所选强度发送", async () => {
  await act(async () => root.render(<Harness />));
  expect(picker()?.textContent).toContain("默认");
  const options = await openMenu();
  expect(
    options.map((el) => el.querySelector(".select-opt-label")?.textContent),
  ).toEqual(["默认", "低", "高"]);
  await act(async () => options[2].click());
  await act(async () => root.render(<Harness key="reopen" />));
  expect(picker()?.textContent).toContain("高");
  await act(async () => setNativeInputValue(prompt(), "核对"));
  await send();
  expect(mock.send).toHaveBeenCalledWith(
    expect.objectContaining({
      engine: "omni",
      effort: "high",
      model: "fixture",
    }),
  );
  expect(document.querySelector(".omni-thinking")).toBeNull();
});

it("重新获取模型时按返回顺序列出自定义档位与默认值，撤下过期选择", async () => {
  setDesktopBridgeReady(true);
  const model = {
    id: "fixture",
    efforts: ["focused-v2", "none", "max"],
    defaultEffort: "max",
  };
  mock.model.mockResolvedValue([model]);
  await act(async () => root.render(<Harness />));
  expect(mock.model).toHaveBeenCalledWith("work", "");
  const options = await openMenu();
  expect(
    options.map((el) => el.querySelector(".select-opt-label")?.textContent),
  ).toEqual(["默认", "focused-v2", "关闭", "最高"]);
  expect(options[0].textContent).toContain("模型默认思考强度 · 最高");
  await act(async () => options[1].click());
  expect(picker()?.textContent).toContain("focused-v2");
  const refresh = () =>
    act(async () => emitAgentEvent(AGENT_EVENT_MODELS_UPDATED, undefined));
  mock.model.mockResolvedValue([{ id: "fixture", efforts: ["low"] }]);
  await refresh();
  expect(picker()?.textContent).toContain("默认");
  mock.model.mockResolvedValue([{ id: "fixture" }]);
  await refresh();
  expect(picker()).toBeNull();
  await act(async () => setNativeInputValue(prompt(), "核对"));
  await send();
  expect(mock.send.mock.calls[0][0]).not.toHaveProperty("effort");
});

it("运行时显示活动工具、已读统计、用时和可展开记录，流式回答或暂停时停止", async () => {
  vi.useFakeTimers({ toFake: ["Date", "setInterval", "clearInterval"] });
  const omni = {
    seq: 2,
    tools: 1,
    calls: 1,
    mode: "tools",
    startedAt: Date.now(),
    effort: "high",
    approvalMode: "manual",
    activeTool: "search_messages",
    sources: [
      {
        kind: "mail",
        ref: "M1",
        label: "示例",
        id: "one",
        accountId: "a",
        read: true,
      },
    ],
  };
  mock.history.mockResolvedValue([
    pair.userTurn,
    {
      ...pair.assistantTurn,
      progress: { omni },
      toolTraces: [
        {
          toolName: "read_selected_mail",
          status: "allowed",
          durationMs: 5,
          summary: "已完成",
        },
      ],
    },
  ]);
  await act(async () => root.render(<Harness />));
  const panel = () => document.querySelector(".omni-thinking");
  expect(panel()?.textContent).toContain("正在搜索邮件");
  expect(panel()?.textContent).toContain("已读 1 项");
  expect(panel()?.querySelectorAll(".omni-thinking-pulse i")).toHaveLength(3);
  expect(document.body.textContent).not.toContain(
    pair.assistantTurn.reasoningText,
  );
  await act(async () => vi.advanceTimersByTime(3000));
  expect(panel()?.textContent).toContain("3 秒");
  const trace = document.querySelector<HTMLButtonElement>(".agent-trace-head")!;
  expect(trace.textContent).toContain("查看所选资料");
  await act(async () => trace.click());
  expect(trace.getAttribute("aria-expanded")).toBe("true");
  const emit = async (seq: number, status: string, contentSnapshot: string) =>
    act(async () =>
      emitAgentEvent(AGENT_EVENT_TURN_DELTA, {
        profileId: "work",
        sessionId: "s1",
        turnId: "a1",
        engine: "omni",
        status,
        contentSnapshot,
        progress: { omni: { ...omni, seq, activeTool: "" } },
      }),
    );
  await emit(3, "running", "");
  expect(panel()?.textContent).toContain("正在整理结果");
  await emit(4, "running", "已找到");
  expect(panel()).toBeNull();
  await emit(5, "running", "");
  expect(panel()).not.toBeNull();
  await emit(6, "interrupted", "");
  expect(panel()).toBeNull();
  expect(vi.getTimerCount()).toBe(0);
});
