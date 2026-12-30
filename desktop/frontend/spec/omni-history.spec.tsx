import { act, useContext } from "react";
import { createRoot } from "react-dom/client";
import { expect, it, vi } from "vitest";
import { ctx, Harness } from "./omniHarness";
import { setCurrentLanguage } from "../src/i18n";
import {
  AGENT_EVENT_TURN_DELTA,
  emitAgentEvent,
} from "../src/state/agentEventDispatch";
import { mergeAgentHistory } from "../src/state/mergeAgentHistory";
import type { AgentTurn } from "../src/types/agent";
import {
  installResizeObserverStub,
  MOCK_AGENT_ENGINES,
  MOCK_KB_SCAN,
  MOCK_RUNNING_TURN_RESULT as pair,
} from "../src/components/ai/agentCopilotTestFixture";

const getSessionTurns = vi.hoisted(() => vi.fn());
vi.mock("../src/services/backendClient", () => ({
  agentApi: {
    probeEngines: async () => [
      { ...MOCK_AGENT_ENGINES.find((e) => e.id === "omni"), preferred: true },
    ],
    inspectKnowledgeDirectory: async () => MOCK_KB_SCAN,
    listSessions: async (engine: string) =>
      engine === "omni" ? [{ ...pair.session, engine }] : [],
    getSessionTurns,
  },
  profileApi: { updateAppSettings: vi.fn() },
  parseBackendError: (err: unknown) => ({ message: String(err) }),
}));
vi.mock("../src/state/AppContext", () => ({ useApp: () => useContext(ctx) }));

const prompt = { ...pair.userTurn, hasEarlier: true, content: "现在的问题" };
const reply: AgentTurn = {
  ...pair.assistantTurn,
  reasoningText: "",
  content: "第一段",
  progress: {
    canSteer: false,
    omni: { mode: "tools", seq: 4, streamSeq: 1, calls: 2, tools: 1 },
  },
};
const earlier: AgentTurn[] = [
  { ...pair.userTurn, id: "q0", content: "上次的问题" },
  {
    ...reply,
    id: "a0",
    content: "上次的回答",
    status: "completed",
    createdAt: 1,
  },
];

it("翻页途中正文继续更新，失败可重试，最后一页显示后移除入口", async () => {
  installResizeObserverStub();
  setCurrentLanguage("zh-CN");
  let resolve!: (turns: AgentTurn[]) => void;
  getSessionTurns
    .mockResolvedValueOnce([prompt, reply])
    .mockRejectedValueOnce(Error("加载失败"))
    .mockReturnValueOnce(
      new Promise<AgentTurn[]>((done) => {
        resolve = done;
      }),
    );
  document.body.innerHTML = "<main></main>";
  const root = createRoot(document.querySelector("main")!);
  const button = () =>
    document.querySelector<HTMLButtonElement>(".ai-scroll .mail-chat-older");
  try {
    await act(async () => root.render(<Harness />));
    expect(getSessionTurns).toHaveBeenCalledWith("s1", "omni");
    expect(button()?.textContent).toBe("查看更早的消息");
    // 清除旧记录的记忆可能影响很多页，只更新已显示的消息。
    await act(async () =>
      emitAgentEvent(AGENT_EVENT_TURN_DELTA, {
        profileId: "work",
        sessionId: "s1",
        turnId: "older-page",
        engine: "omni",
        status: "completed",
        progress: {
          canSteer: false,
          omni: { ...reply.progress!.omni!, seq: 8, streamSeq: 0 },
        },
      }),
    );
    expect(document.querySelectorAll(".omni-progress")).toHaveLength(1);
    await act(async () => button()!.click());
    expect(button()?.disabled).toBe(false);
    await act(async () => button()!.click());
    expect(getSessionTurns).toHaveBeenLastCalledWith("s1", "omni", prompt.id);
    expect(button()?.disabled).toBe(true);
    await act(async () =>
      emitAgentEvent(AGENT_EVENT_TURN_DELTA, {
        profileId: "work",
        sessionId: "s1",
        turnId: reply.id,
        engine: "omni",
        status: "running",
        contentSnapshot: "第一段，第二段",
        progress: {
          canSteer: false,
          omni: { ...reply.progress!.omni!, streamSeq: 2 },
        },
      }),
    );
    // 翻页请求已读到旧内容、尚未返回时，清除相关记忆。
    await act(async () =>
      emitAgentEvent(AGENT_EVENT_TURN_DELTA, {
        profileId: "work",
        sessionId: "s1",
        turnId: "a0",
        engine: "omni",
        status: "completed",
        progress: {
          canSteer: false,
          omni: { ...reply.progress!.omni!, seq: 5, streamSeq: 0 },
        },
      }),
    );
    const old = {
      ...reply.progress!.omni!,
      memoryCount: 2,
      summary: "已清除的记忆",
    };
    await act(async () =>
      resolve([
        earlier[0],
        { ...earlier[1], progress: { canSteer: false, omni: old } },
      ]),
    );
    expect(document.body.textContent).not.toContain(old.summary);
    expect(button()).toBeNull();
    expect(
      [...document.querySelectorAll(".ai-chat-bubble.assistant")].map(
        (el) => el.textContent,
      ),
    ).toEqual(["上次的回答", "第一段，第二段"]);
    expect(document.querySelectorAll(".agent-interrupt-btn")).toHaveLength(1);
  } finally {
    await act(async () => root.unmount());
  }
});

it("等待用户选择邮件时，收起资料清单并显示澄清问题", async () => {
  installResizeObserverStub();
  const detail = "你指的是哪封邮件？";
  const omni = {
    ...reply.progress!.omni!,
    waiting: { kind: "request_input", detail, expiresAt: Date.now() + 30000 },
    sources: [{ ref: "S2", kind: "mail", id: "m2", label: "邮件" }],
  };
  getSessionTurns.mockResolvedValueOnce([
    prompt,
    { ...reply, status: "waiting_input", progress: { omni } },
  ]);
  document.body.innerHTML = "<main></main>";
  const root = createRoot(document.querySelector("main")!);
  try {
    await act(async () => root.render(<Harness />));
    expect(document.querySelector(".omni-card")?.textContent).toContain(detail);
    expect(document.querySelector(".omni-card textarea")).not.toBeNull();
    const sources = document.querySelector(".omni-progress details");
    expect(sources?.hasAttribute("open")).toBe(false);
  } finally {
    await act(async () => root.unmount());
  }
});

it("重新加载最新页时保留已展开的旧问答，同毫秒写入的旧记录不会排到最新回复之后", () => {
  const page = [prompt, reply];
  const live = {
    ...reply,
    content: "第二段",
    progress: {
      canSteer: false,
      omni: { ...reply.progress!.omni!, streamSeq: 2 },
    },
  };
  const history = mergeAgentHistory(page, [...earlier, prompt, live]);
  expect(history.map((item) => item.id)).toEqual(["q0", "a0", "u1", "a1"]);
  expect(history.at(-1)?.content).toBe("第二段");
  expect(history.filter((item) => item.hasEarlier)).toHaveLength(0);
  expect(mergeAgentHistory(page, earlier)).toEqual(page);
});
