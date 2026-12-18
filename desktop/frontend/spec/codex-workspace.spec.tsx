import { act } from "react";
import { createRoot } from "react-dom/client";
import { it, expect, vi } from "vitest";
import { useAgentStore } from "../src/state/useAgentStore";
import {
  AGENT_EVENT_TURN_DELTA,
  emitAgentEvent,
} from "../src/state/agentEventDispatch";
import { INITIAL_SETTINGS } from "../src/data/settingsDefaults";
import {
  MOCK_AGENT_ENGINES,
  MOCK_KB_SCAN,
  MOCK_RUNNING_TURN_RESULT,
} from "../src/components/ai/agentCopilotTestFixture";

const send = vi.hoisted(() => vi.fn());
vi.mock("../src/services/backendClient", () => ({
  agentApi: {
    probeEngines: async () => MOCK_AGENT_ENGINES,
    inspectKnowledgeDirectory: async () => MOCK_KB_SCAN,
    listSessions: async () => [],
    getSessionTurns: async () => [],
    sendTurn: send,
  },
  parseBackendError: (error: unknown) => ({ message: String(error) }),
}));

let store: ReturnType<typeof useAgentStore>;
let selected = "mail-A";
function Harness() {
  store = useAgentStore({
    activeProfileId: "test",
    settings: { ...INITIAL_SETTINGS, agentActiveEngine: "codex" },
    applySettingsFromBackend: vi.fn(),
    pushToast: vi.fn(),
    getWorkspaceSnapshot: () => ({ screen: "mail", selectedMailId: selected }),
  });
  return null;
}
function finish(id: string, status = "completed") {
  emitAgentEvent(AGENT_EVENT_TURN_DELTA, {
    profileId: "test",
    sessionId: "s1",
    turnId: id,
    engine: "codex",
    status,
    remoteSessionId: "remote-1",
  });
}
function turn(n: number) {
  const first = MOCK_RUNNING_TURN_RESULT;
  return {
    session: { ...first.session, remoteSessionId: "" },
    userTurn: { ...first.userTurn, id: "u" + n },
    assistantTurn: { ...first.assistantTurn, id: "a" + n },
  };
}

it("终态先于 RPC 结果时保留远端线程，失败后手动恢复并按入队时的邮件和模型执行", async () => {
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  const root = createRoot(document.createElement("div"));
  try {
    await act(async () => root.render(<Harness />));
    send.mockResolvedValueOnce(turn(1));
    await act(async () => {
      await store.sendTurn("第一轮");
    });
    await act(async () => {
      store.items.enqueue("排队的任务", "high", "gpt-5.4");
    });
    selected = "mail-B";
    await act(async () => finish("a1", "failed"));
    expect(store.items.paused).toBe(true);
    send.mockImplementationOnce(async () => {
      finish("a2");
      return turn(2);
    });
    await act(async () => {
      await store.sendTurn("另一个任务");
    });
    expect(send).toHaveBeenCalledTimes(2);
    expect(store.runningTurn).toBeNull();
    expect(store.sessionsByEngine.codex[0].remoteSessionId).toBe("remote-1");
    send.mockResolvedValueOnce(turn(3));
    await act(async () => store.items.resume());
    expect(send).toHaveBeenCalledTimes(3);
    expect(send).toHaveBeenLastCalledWith(
      expect.objectContaining({
        sessionId: "s1",
        prompt: "排队的任务",
        effort: "high",
        model: "gpt-5.4",
        pinWorkspace: true,
        workspaceContext: { screen: "mail", selectedMailId: "mail-A" },
      }),
    );
    expect(store.items.queue).toHaveLength(0);
    await act(async () => finish("a3"));
    expect(store.runningTurn).toBeNull();
    expect(store.activeTurns.map((x) => x.id)).toEqual([
      "u1",
      "a1",
      "u2",
      "a2",
      "u3",
      "a3",
    ]);
  } finally {
    await act(async () => root.unmount());
  }
});
