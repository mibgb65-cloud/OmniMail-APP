import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { beforeEach, afterEach, expect, it, vi } from "vitest";
import { AgentCompanion } from "../src/components/ai/collaboration/AgentCompanion";
import { showCompanion } from "../src/components/ai/collaboration/useCompanion";
import {
  emitAgentEvent,
  AGENT_EVENT_ACTIVITY,
} from "../src/state/agentEventDispatch";
import type { CompanionFrame } from "../bindings/omnimail/models";
import type { AgentTurn } from "../src/types/agent";

const sync = vi.hoisted(() =>
  vi
    .fn<(revision: number, view: CompanionFrame | null) => Promise<boolean>>()
    .mockResolvedValue(true),
);
vi.mock("../bindings/omnimail/desktopservice", () => ({
  SyncAgentCompanion: sync,
}));
vi.mock("../src/state/storageHelpers", () => ({ isWailsDesktop: () => true }));
vi.mock("@wailsio/runtime", () => ({ Events: { On: () => () => {} } }));
vi.mock("../src/state/AppContext", () => ({ useApp: () => app }));

let root: Root;
const turn: AgentTurn = {
  id: "turn",
  sessionId: "session",
  status: "running",
  role: "assistant",
  content: "",
  createdAt: 5,
  toolTraces: [],
};
const identity = {
  profileId: "profile",
  sessionId: turn.sessionId,
  turnId: turn.id,
};
const app = {
  agentBridge: { openMail: vi.fn() },
  workspace: { activeProfileId: "profile", settings: { theme: "light" } },
  agentStore: {
    runningTurn: { ...identity, engine: "codex" },
    activeTurns: [turn],
    activeSessionId: turn.sessionId,
    pendingPermissions: [],
    activeEngine: "codex",
    cancelActiveTurn: vi.fn(async () => {}),
  },
  aiStore: { setAiOpen: vi.fn() },
};
const current = () => sync.mock.calls.at(-1)?.[1];
const action = async (action: string, callId = "", turnId = turn.id) =>
  act(async () =>
    emitAgentEvent("omnimail:companion:action", {
      ...identity,
      action,
      callId,
      turnId,
    }),
  );
const activity = async (callId: string) =>
  act(async () =>
    emitAgentEvent(AGENT_EVENT_ACTIVITY, {
      ...identity,
      callId,
      tool: "read_attachment",
      mailId: "private-mail-id",
      status: "allowed",
      title: "test.xlsx",
      preview: callId + "-preview",
    }),
  );

beforeEach(async () => {
  vi.clearAllMocks();
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  document.body.innerHTML = "<div id='mount'></div>";
  root = createRoot(document.getElementById("mount")!);
  app.agentStore.activeTurns = [turn];
  await act(async () => root.render(<AgentCompanion />));
});
afterEach(async () => {
  await act(async () => root.unmount());
  expect(current()).toBeNull();
});

it("收起时只发状态，回看只传选中资料，关闭后新事件不会自行打开", async () => {
  expect(document.querySelector(".agent-companion")).toBeNull();
  await activity("one");
  await activity("two");
  expect(current()).toMatchObject({ expanded: false, steps: [] });
  await action("expand", "", "stale");
  expect(current()?.expanded).toBe(false);
  await action("expand");
  expect(current()?.steps?.map((s) => s.preview)).toEqual([
    undefined,
    "two-preview",
  ]);
  expect(JSON.stringify(current())).not.toContain("private-mail-id");
  await action("pin", "one");
  expect(current()?.steps?.map((s) => s.preview)).toEqual([
    "one-preview",
    undefined,
  ]);
  await action("close");
  await activity("three");
  expect(current()).toBeNull();
  expect(app.agentStore.cancelActiveTurn).not.toHaveBeenCalled();
  await act(async () => emitAgentEvent(showCompanion, { turnId: turn.id }));
  expect(current()?.currentId).toBe("three");
  await action("stop");
  expect(app.agentStore.cancelActiveTurn).toHaveBeenCalledOnce();
});
it("Omni 回复逐段显示，可固定查看工具资料，折叠后移除正文", async () => {
  await activity("one");
  await action("expand");
  const stream = async (streamSeq: number, content: string) => {
    app.agentStore.activeTurns = [
      {
        ...turn,
        content,
        progress: {
          canSteer: false,
          omni: { seq: 3, streamSeq, calls: 2, tools: 1, mode: "tools" },
        },
      },
    ];
    await act(async () => root.render(<AgentCompanion />));
  };
  await stream(1, "第一句");
  expect(current()).toMatchObject({
    message: "第一句",
    currentId: "",
    canStop: true,
  });
  await action("pin", "one");
  await stream(2, "第一句。第二句。");
  expect(current()?.currentId).toBe("one");
  expect(current()?.message).toBeUndefined();
  await action("pin");
  expect(current()?.message).toBe("第一句。第二句。");
  await stream(3, "前文".repeat(400) + "最新一段 🌏");
  expect(current()?.message).toMatch(/最新一段 🌏$/);
  expect(Array.from(current()!.message!).length).toBeLessThanOrEqual(641);
  await action("collapse");
  expect(current()?.message).toBeUndefined();
});
it("处理完成优先展示回复，可回看资料再返回结果，下一轮恢复图标", async () => {
  await activity("one");
  await action("expand");
  app.agentStore.activeTurns = [
    { ...turn, status: "completed", content: "汇总结果" },
  ];
  await act(async () => root.render(<AgentCompanion />));
  expect(current()).toMatchObject({
    message: "汇总结果",
    currentId: "",
    canStop: false,
  });
  await action("pin", "one");
  expect(current()?.currentId).toBe("one");
  await action("locate", "one");
  expect(app.agentBridge.openMail).toHaveBeenCalledWith("private-mail-id");
  await action("expand");
  await action("pin");
  expect(current()?.message).toBe("汇总结果");
  await action("chat");
  expect(app.aiStore.setAiOpen).toHaveBeenCalledWith(true);
  await action("expand");
  const second = { ...turn, id: "next" };
  app.agentStore.runningTurn.turnId = second.id;
  app.agentStore.activeTurns = [second];
  await act(async () => root.render(<AgentCompanion />));
  expect(current()).toMatchObject({
    turnId: "next",
    expanded: false,
    steps: [],
  });
  app.agentStore.runningTurn.turnId = turn.id;
});
