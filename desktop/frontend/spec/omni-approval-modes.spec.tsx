import { act, useContext } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { ctx, Harness, click, prompt, send, pending } from "./omniHarness";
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

const trigger = () =>
  document.querySelector<HTMLButtonElement>(".omni-approval-trigger")!;
const options = () => [
  ...document.querySelectorAll<HTMLButtonElement>(
    '.omni-approval-menu [role="menuitemradio"]',
  ),
];
async function choose(index: number) {
  await act(async () => trigger().click());
  await act(async () => options()[index].click());
}

it("菜单仅提供两档、支持键盘切换和 Esc，所选模式随提交发送", async () => {
  await act(async () => root.render(<Harness />));
  expect(trigger().textContent).toContain("手动确认");
  const key = (node: Element, key: string) =>
    act(async () => {
      node.dispatchEvent(
        new KeyboardEvent("keydown", { key, bubbles: true, cancelable: true }),
      );
    });
  await key(trigger(), "ArrowDown");
  expect(options()).toHaveLength(2);
  expect(options()[0].getAttribute("aria-checked")).toBe("true");
  expect(document.activeElement).toBe(options()[0]);
  await key(options()[0], "ArrowDown");
  expect(document.activeElement).toBe(options()[1]);
  await act(async () => options()[1].click());
  expect(mock.save).toHaveBeenCalledWith("work", { omniAutoApprove: true });
  expect(trigger().dataset.mode).toBe("auto");
  expect(document.activeElement).toBe(trigger());
  await act(async () => trigger().click());
  expect(options()[1].getAttribute("aria-checked")).toBe("true");
  await key(options()[1], "Escape");
  expect(options()).toHaveLength(0);
  expect(document.activeElement).toBe(trigger());
  await act(async () => setNativeInputValue(prompt(), "整理邮件"));
  await send();
  expect(mock.send.mock.calls[0][0]).toMatchObject({
    approvalMode: "auto",
    engine: "omni",
  });
  await choose(0);
  expect(trigger().dataset.mode).toBe("manual");
  expect(mock.save).toHaveBeenCalledWith("work", { omniAutoApprove: false });
  expect(mock.resolve).not.toHaveBeenCalled();
  expect(document.body.textContent).toContain("仅共享忙闲");
});

it("保存失败时保留手动确认", async () => {
  await act(async () => root.render(<Harness />));
  mock.save.mockRejectedValueOnce(new Error("save failed"));
  await choose(1);
  expect(trigger().dataset.mode).toBe("manual");
});

it("排队时固定每一项的选择，切到手动后仍按原模式出队", async () => {
  mock.history.mockResolvedValue([
    pair.userTurn,
    {
      ...pair.assistantTurn,
      status: "running",
      progress: {
        omni: {
          seq: 1,
          approvalMode: "manual",
          mode: "tools",
          calls: 1,
          tools: 0,
        },
      },
    },
  ]);
  await act(async () => root.render(<Harness />));
  await choose(1);
  await act(async () => setNativeInputValue(prompt(), "稍后整理"));
  await click("排队执行");
  await act(async () =>
    document.querySelector<HTMLButtonElement>(".agent-model-trigger")!.click(),
  );
  const search = document.querySelector<HTMLInputElement>(
    ".agent-model-search",
  )!;
  await act(async () => setNativeInputValue(search, "other-model"));
  await act(async () =>
    document.querySelector<HTMLButtonElement>(".agent-model-option")!.click(),
  );
  expect(mock.save).toHaveBeenCalledWith("work", {
    agentOmniModel: "other-model",
  });
  await choose(0);
  expect(
    document.querySelector('.omni-queue-mode[data-mode="auto"]')?.textContent,
  ).toContain("全自动");
  expect(mock.send).not.toHaveBeenCalled();
  await act(async () => {
    emitAgentEvent(AGENT_EVENT_TURN_DELTA, {
      profileId: "work",
      sessionId: "s1",
      turnId: "a1",
      engine: "omni",
      status: "completed",
      contentSnapshot: "结束",
      progress: { omni: { seq: 2, mode: "tools", calls: 1, tools: 0 } },
    });
  });
  expect(mock.send).toHaveBeenCalledTimes(1);
  expect(mock.send.mock.calls[0][0]).toMatchObject({
    approvalMode: "auto",
    prompt: "稍后整理",
    model: "fixture",
    pinWorkspace: true,
  });
  expect(trigger().dataset.mode).toBe("manual");
});
