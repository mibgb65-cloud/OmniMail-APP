import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { installResizeObserverStub } from "../src/components/ai/agentCopilotTestFixture";
import { AgentTurnList } from "../src/components/ai/AgentTurnList";
import { setCurrentLanguage } from "../src/i18n";
import type { AgentTurn } from "../src/types/agent";
let root: Root;
beforeEach(() => {
  installResizeObserverStub();
  setCurrentLanguage("zh-CN");
  document.body.innerHTML = "<div id='mount'></div>";
  root = createRoot(document.getElementById("mount")!);
});
afterEach(async () => {
  await act(async () => root.unmount());
});
const running: AgentTurn = {
  id: "a1",
  sessionId: "s1",
  role: "assistant",
  content: "",
  toolTraces: [],
  status: "running",
  createdAt: 1_800_000_000,
};
async function show(changes: Partial<AgentTurn> = {}) {
  await act(async () =>
    root.render(
      <AgentTurnList
        turns={[{ ...running, ...changes }]}
        onOpenDraft={vi.fn()}
        onFocusApproval={vi.fn()}
      />,
    ),
  );
}
it("等待只显示思考中，工具运行、提问、回答和中断接替等待状态", async () => {
  const progress = {
    mcpStatus: "ready",
    canSteer: true,
    usage: {
      totalTokens: 4690,
      inputTokens: 4100,
      outputTokens: 590,
      cachedInputTokens: 200,
      reasoningOutputTokens: 30,
    },
  };
  await show({ progress });
  expect(document.body.textContent).toBe("思考中");
  expect(document.querySelector('[role="status"]')?.textContent).toBe("思考中");
  expect(
    document.querySelector(
      ".agent-reasoning-toggle,.agent-thinking-wave,.agent-thinking-elapsed,.agent-thinking-sweep-bar",
    ),
  ).toBeNull();
  const tool = {
    toolName: "get_workspace_context",
    summary: "读取工作区",
    status: "running",
    durationMs: 0,
  };
  await show({ toolTraces: [tool] });
  expect(document.body.textContent).not.toContain("思考中");
  expect(document.body.textContent).toContain("读取工作区");
  await show({ toolTraces: [{ ...tool, status: "allowed" }] });
  expect(document.body.textContent).toContain("思考中");
  await show({
    progress: {
      ...progress,
      requestId: "q",
      questions: [
        { id: "q1", header: "邮件", question: "查询哪些邮件？", isOther: true },
      ],
    },
  });
  expect(document.body.textContent).toContain("查询哪些邮件？");
  expect(document.body.textContent).not.toContain("思考中");
  await show({ content: "总结", progress });
  expect(document.body.textContent).toBe("总结");
  await show({ content: "总结", status: "completed", progress });
  expect(document.body.textContent).toContain("4,690 tokens");
  for (const status of ["interrupted", "failed"] as const) {
    await show({ status });
    expect(document.querySelector(".agent-thinking-label")).toBeNull();
  }
});
it("收起旧会话中黏连的摘要，展开后以 Markdown 分段显示", async () => {
  const reasoningText =
    "**Preparing workspace context****Locating workspace access****Locating the skill file**";
  await show({ reasoningText });
  const toggle = document.querySelector<HTMLButtonElement>(
    ".agent-reasoning-toggle",
  )!;
  expect(toggle.textContent).toBe("思考中");
  expect(toggle.getAttribute("aria-expanded")).toBe("false");
  expect(document.body.textContent).not.toContain("Preparing");
  await show({ status: "completed", reasoningText, content: "邮件摘要" });
  expect(toggle.textContent).toBe("思考摘要");
  await act(async () => toggle.click());
  const body = document.querySelector(".agent-reasoning-body")!;
  expect(body.querySelectorAll("strong")).toHaveLength(3);
  expect(body.textContent).not.toContain("**");
  await act(async () => toggle.click());
  expect(body.textContent).toBe("");
});

it("仅在回合启动时显示相应连接动作，进入生成后切回思考文字", async () => {
  for (const [connectionStage, label] of [
    ["connect", "正在连接 Codex"],
    ["skill", "正在加载所选技能"],
    ["start", "正在新建 Codex 会话"],
    ["resume", "正在恢复 Codex 会话"],
    ["tools", "正在准备当前任务的工具"],
  ]) {
    await show({ progress: { connectionStage, canSteer: false } });
    expect(document.body.textContent).toBe(label);
    expect(document.querySelector(".agent-connect-spinner")).not.toBeNull();
  }
  await show({ progress: { canSteer: true } });
  expect(document.body.textContent).toBe("思考中");
  expect(document.querySelector(".agent-connect-spinner")).toBeNull();
});
