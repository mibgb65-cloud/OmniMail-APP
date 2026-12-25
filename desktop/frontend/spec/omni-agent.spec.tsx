import { act, useContext } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import {
  ctx,
  Harness,
  button,
  click,
  prompt,
  send,
  openReferences,
  pending,
} from "./omniHarness";
import { setCurrentLanguage } from "../src/i18n";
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
const mock = vi.hoisted(() => ({
  send: vi.fn(),
  resolve: vi.fn(),
  probe: vi.fn(),
  history: vi.fn(),
  cancel: vi.fn(),
  save: vi.fn(),
}));
vi.mock("../src/services/backendClient", () => ({
  agentApi: {
    probeEngines: mock.probe,
    inspectKnowledgeDirectory: vi.fn(async () => MOCK_KB_SCAN),
    listSessions: vi.fn(async () => [{ ...pair.session, engine: "omni" }]),
    getSessionTurns: mock.history,
    sendTurn: mock.send,
    cancelTurn: mock.cancel,
  },
  profileApi: { updateAppSettings: mock.save },
  parseBackendError: (err: unknown) => ({ message: String(err) }),
}));
vi.mock("../bindings/omnimail/services/agentservice", () => ({
  ResolveRunDecision: mock.resolve,
  CancelTurn: mock.cancel,
}));
vi.mock("../src/state/AppContext", () => ({ useApp: () => useContext(ctx) }));

let root: Root;
beforeEach(async () => {
  installResizeObserverStub();
  vi.clearAllMocks();
  setCurrentLanguage("zh-CN");
  mock.probe.mockResolvedValue([
    { ...MOCK_AGENT_ENGINES.find((x) => x.id === "omni"), preferred: true },
  ]);
  mock.send.mockResolvedValue({
    ...pair,
    session: { ...pair.session, engine: "omni" },
    assistantTurn: pending,
  });
  mock.history.mockResolvedValue([]);
  document.body.innerHTML = "<main></main>";
  root = createRoot(document.querySelector("main")!);
});
afterEach(async () => act(async () => root.unmount()));

it("默认引用当前邮件，问答由用户逐次附加", async () => {
  await act(async () => root.render(<Harness />));
  expect(document.body.textContent).toContain("当前邮件");
  await act(async () => setNativeInputValue(prompt(), "列出待办"));
  await send();
  expect(mock.send.mock.calls[0][0]).toMatchObject({
    workspaceContext: { selectedMailId: "m1" },
    includeChat: false,
  });
});

it("仅有内置引擎时能取消跟随当前邮件，按一次提交编号发出纯文本任务", async () => {
  await act(async () => root.render(<Harness />));
  expect(document.body.textContent).toContain("Omni AI");
  expect(document.body.textContent).not.toContain("最多请求当前模型");
  expect(document.querySelector('[title*="最多请求当前模型"]')).toBeNull();
  expect(document.querySelector(".omni-sharing")).toBeNull();
  await openReferences();
  await click("取消自动引用");
  expect(document.body.textContent).toContain("未引用资料");
  await act(async () => setNativeInputValue(prompt(), "仅用这句话"));
  await send();
  expect(mock.send).toHaveBeenCalledWith(
    expect.objectContaining({
      engine: "omni",
      model: "fixture",
      submissionId: expect.any(String),
      workspaceContext: { profileId: "work", screen: "mail", references: [] },
      includeChat: false,
    }),
  );
});

it("转交保留手写内容与已有资料，只有明确勾选才附带历史", async () => {
  await act(async () => root.render(<Harness />));
  await act(async () => setNativeInputValue(prompt(), "我写的"));
  await click("选一");
  await click("转交");
  await act(async () => {
    await new Promise((resolve) => setTimeout(resolve, 20));
  });
  expect(prompt().value).toBe("我写的\n\n请核对时间");
  await openReferences();
  const box = document.querySelector<HTMLElement>(
    '[aria-label="本次附上邮件问答"]',
  )!;
  await act(async () => box.click());
  await send();
  expect(mock.send.mock.calls[0][0].includeChat).toBe(true);
  expect(
    mock.send.mock.calls[0][0].workspaceContext.references.map(
      (r: { id: string }) => r.id,
    ),
  ).toEqual(["m1", "m2"]);
});

it("从历史恢复许可卡，点击与序号绑定，迟到的进度不能覆盖已完成的回答", async () => {
  mock.history.mockResolvedValue([pair.userTurn, pending]);
  await act(async () => root.render(<Harness />));
  expect(document.body.textContent).toContain("仅共享忙闲");
  await click("允许本次");
  expect(mock.resolve).toHaveBeenCalledWith("a1", 4, "allow", "");
  const emit = (seq: number, status: string, content: string) =>
    emitAgentEvent(AGENT_EVENT_TURN_DELTA, {
      profileId: "work",
      sessionId: "s1",
      turnId: "a1",
      engine: "omni",
      status,
      contentSnapshot: content,
      progress: {
        omni: { seq, calls: 2, tools: 2, tokens: 30, mode: "tools" },
      },
    });
  await act(async () => {
    emit(8, "completed", "已核对");
    emit(7, "running", "迟到");
  });
  expect(document.body.textContent).toContain("已核对");
  expect(document.body.textContent).not.toMatch(/模型请求|工具调用|tokens/);
  expect(document.querySelector(".omni-progress")?.childElementCount).toBe(0);
  expect(document.body.textContent).not.toContain("迟到");
  expect(button("允许本次")).toBeUndefined();
});

it("移除当前邮件也会撤回附上问答的选择", async () => {
  await act(async () => root.render(<Harness />));
  const checkbox = () =>
    document.querySelector<HTMLElement>('[aria-label="本次附上邮件问答"]');
  await openReferences();
  await act(async () => checkbox()!.click());
  expect(button("含问答")).toBeDefined();
  await openReferences();
  await click("取消自动引用");
  expect(button("含问答")).toBeUndefined();
  await openReferences();
  expect(checkbox()).toBeNull();
  await click("恢复自动引用");
  await openReferences();
  expect(checkbox()?.getAttribute("aria-checked")).toBe("false");
});

it("历史中的终态阻止旧事件重新占用输入框", async () => {
  const done = {
    ...pending,
    status: "completed",
    content: "已完成",
    progress: { omni: { seq: 9, calls: 2, tools: 1, mode: "tools" } },
  };
  mock.history.mockResolvedValue([pair.userTurn, done]);
  await act(async () => root.render(<Harness />));
  await act(async () =>
    emitAgentEvent(AGENT_EVENT_TURN_DELTA, {
      profileId: "work",
      sessionId: "s1",
      turnId: "a1",
      engine: "omni",
      status: "running",
      contentSnapshot: "过期内容",
      progress: { omni: { seq: 8, calls: 1, tools: 1, mode: "tools" } },
    }),
  );
  expect(document.body.textContent).not.toContain("过期内容");
  await act(async () => setNativeInputValue(prompt(), "下一条"));
  await send();
  expect(mock.send).toHaveBeenCalledWith(
    expect.objectContaining({ prompt: "下一条" }),
  );
});
