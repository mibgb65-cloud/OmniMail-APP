import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { useAgentStore } from "../src/state/useAgentStore";
import { INITIAL_SETTINGS } from "../src/data/settingsDefaults";
import { setDesktopBridgeReady } from "../src/state/storageHelpers";
import {
  AGENT_EVENT_TURN_DELTA,
  emitAgentEvent,
} from "../src/state/agentEventDispatch";
import {
  MOCK_AGENT_ENGINES,
  MOCK_KB_SCAN,
  MOCK_RUNNING_TURN_RESULT as pair,
} from "../src/components/ai/agentCopilotTestFixture";

const api = vi.hoisted(() => ({
  sendTurn: vi.fn(),
  createSession: vi.fn(),
  cancelTurn: vi.fn(),
  getSessionTurns: vi.fn(),
}));
vi.mock("../src/services/backendClient", () => ({
  profileApi: { updateAppSettings: vi.fn() },
  agentApi: {
    ...api,
    probeEngines: async () => MOCK_AGENT_ENGINES,
    inspectKnowledgeDirectory: async () => MOCK_KB_SCAN,
    listSessions: async () => [{ ...pair.session, engine: "omni" }],
  },
  parseBackendError: (error: unknown) => ({ message: String(error) }),
}));

const saved = new Map<string, boolean>();
let root: Root;
let store: ReturnType<typeof useAgentStore>;
function Client({ profile }: { profile: string }) {
  store = useAgentStore({
    activeProfileId: profile,
    aiOpen: !!profile,
    settings: {
      ...INITIAL_SETTINGS,
      aiEnabled: true,
      omniAutoApprove: saved.get(profile),
      agentActiveEngine: "omni",
      agentEngineChosen: true,
    },
    applySettingsFromBackend: (patch) =>
      saved.set(profile, !!patch.omniAutoApprove),
    pushToast: vi.fn(),
  });
  return null;
}
const render = (profile: string) =>
  act(async () => root.render(<Client profile={profile} />));
const select = (id: string) => act(async () => store.selectSession(id));
const previous = {
  ...pair.assistantTurn,
  content: "锁定前的临时正文",
  progress: {
    canSteer: false,
    omni: { seq: 4, streamSeq: 1, mode: "tools", calls: 2, tools: 1 },
  },
};
function delayNext(method: ReturnType<typeof vi.fn>) {
  let finish!: (value?: unknown) => void;
  method.mockReturnValueOnce(
    new Promise((done) => {
      finish = done;
    }),
  );
  return finish;
}

beforeEach(async () => {
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  saved.clear();
  setDesktopBridgeReady(true);
  root = createRoot(document.createElement("div"));
  api.getSessionTurns.mockResolvedValue([]);
  await render("work");
});
afterEach(async () => {
  await act(async () => root.unmount());
  setDesktopBridgeReady(false);
  vi.clearAllMocks();
});

it("重新解锁同一空间后，锁定前的历史读取不能恢复已移除的预览", async () => {
  const finish = delayNext(api.getSessionTurns);
  let pending!: Promise<boolean>;
  await act(async () => {
    pending = store.selectSession("s1");
  });
  await render("");
  await render("work");
  await act(async () => {
    finish([pair.userTurn, previous]);
    await pending;
  });
  expect(store.activeTurns).toEqual([]);
  expect(store.runningTurn).toBeNull();
});

it("锁定前的停止请求迟到时，仍能看到解锁后继续任务的新分片", async () => {
  api.getSessionTurns.mockResolvedValueOnce([pair.userTurn, previous]);
  await select("s1");
  const finish = delayNext(api.cancelTurn);
  let pending!: Promise<void>;
  await act(async () => {
    pending = store.cancelActiveTurn();
  });
  await render("");
  await render("work");
  const preview = (streamSeq: number) =>
    act(async () =>
      emitAgentEvent(AGENT_EVENT_TURN_DELTA, {
        profileId: "work",
        engine: "omni",
        sessionId: "s1",
        turnId: "a1",
        status: "running",
        contentSnapshot: "继续生成" + streamSeq,
        progress: {
          canSteer: false,
          omni: { ...previous.progress.omni, seq: 7, streamSeq },
        },
      }),
    );
  await preview(1);
  await act(async () => {
    finish();
    await pending;
  });
  await preview(2);
  expect(store.activeTurns.at(-1)?.content).toBe("继续生成2");
  expect(store.runningTurn?.turnId).toBe("a1");
});

it("旧提交延迟返回不占用解锁后的输入，也不能覆盖新会话", async () => {
  const finish = delayNext(api.sendTurn);
  let pending!: Promise<boolean>;
  await act(async () => {
    pending = store.sendTurn("锁定前的问题");
  });
  await render("");
  await render("work");
  api.sendTurn.mockResolvedValueOnce({
    session: { ...pair.session, engine: "omni", id: "fresh" },
    userTurn: { ...pair.userTurn, sessionId: "fresh", id: "u2" },
    assistantTurn: {
      ...previous,
      sessionId: "fresh",
      id: "a2",
      content: "新回答",
    },
  });
  await act(async () => store.sendTurn("新问题"));
  await act(async () => {
    finish({ ...pair, assistantTurn: previous });
    await pending;
  });
  expect(store.activeSessionId).toBe("fresh");
  expect(store.activeTurns.at(-1)?.content).toBe("新回答");
});

it("重新解锁恢复最近选择，其他工作空间独立，手动模式同样记忆", async () => {
  await render("work");
  await act(async () => store.approval.set("auto"));
  expect(store.approval.mode).toBe("auto");
  await render("");
  await render("work");
  expect(store.approval.mode).toBe("auto");
  await render("another");
  expect(store.approval.mode).toBe("manual");
  await render("work");
  await act(async () => store.approval.set("manual"));
  await render("");
  await render("work");
  expect(store.approval.mode).toBe("manual");
});

it("新建会话继承全自动，回到原会话时恢复单独选择", async () => {
  const first = store.activeSessionId;
  expect(first).toBeTruthy();
  await act(async () => store.approval.set("auto"));
  api.createSession.mockResolvedValueOnce({
    ...pair.session,
    engine: "omni",
    id: "second",
  });
  await act(async () => store.startNewSession());
  expect(store.activeSessionId).toBe("second");
  expect(store.approval.mode).toBe("auto");
  await act(async () => store.approval.set("manual"));
  await select(first);
  expect(store.approval.mode).toBe("auto");
  await select("second");
  expect(store.approval.mode).toBe("manual");
});
