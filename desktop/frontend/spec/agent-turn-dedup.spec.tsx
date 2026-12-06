import { act } from "react";
import { createRoot } from "react-dom/client";
import { expect, it, vi } from "vitest";
import { AgentTurnList } from "../src/components/ai/AgentTurnList";
import { setCurrentLanguage } from "../src/i18n";
import {
  applyTurnDeltaToTurns,
  mergeSubmittedTurnPair,
} from "../src/state/agentTurnMerge";

it("消除流式事件先于 sendTurn 返回时的重复推理块并收敛遗留 running 轮次", async () => {
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  setCurrentLanguage("zh-CN");
  const earlyStream = applyTurnDeltaToTurns(
    [
      {
        id: "old-asst",
        sessionId: "s1",
        role: "assistant",
        content: "",
        toolTraces: [],
        status: "running",
        createdAt: 1,
      },
    ],
    {
      sessionId: "s1",
      turnId: "new-asst",
      engine: "codex",
      status: "running",
    },
  );
  const { nextTurns } = mergeSubmittedTurnPair(
    earlyStream,
    {
      id: "new-user",
      sessionId: "s1",
      role: "user",
      content: "这个邮件在说什么？",
      toolTraces: [],
      status: "completed",
      createdAt: 2,
    },
    {
      id: "new-asst",
      sessionId: "s1",
      role: "assistant",
      content: "",
      toolTraces: [],
      status: "running",
      createdAt: 3,
    },
  );
  expect(nextTurns.map((t) => `${t.id}:${t.status}`)).toEqual([
    "old-asst:interrupted",
    "new-user:completed",
    "new-asst:running",
  ]);

  const host = document.createElement("div");
  document.body.append(host);
  const root = createRoot(host);
  try {
    await act(async () =>
      root.render(
        <AgentTurnList
          turns={nextTurns}
          onOpenDraft={vi.fn()}
          onFocusApproval={vi.fn()}
        />,
      ),
    );
    const pulses = host.querySelectorAll(".agent-thinking-pulse");
    expect(pulses.length).toBe(1);
    expect(pulses[0].textContent).toContain("正在推理思考…");
    expect(pulses[0].textContent).not.toContain("> 正在推理思考");
  } finally {
    await act(async () => root.unmount());
    host.remove();
  }
});
