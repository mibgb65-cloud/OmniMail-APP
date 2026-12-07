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
  vi.useRealTimers();
  await act(async () => root.unmount());
});

it("覆盖首包思考光环与计时、MCP 工具旋转中转思考接力、流式光标及完成后收敛全阶段动效", async () => {
  vi.useFakeTimers();
  const startMs = 1_800_000_000_000;
  vi.setSystemTime(startMs);

  const userTurn: AgentTurn = {
    id: "u1",
    sessionId: "s1",
    role: "user",
    content: "请总结当前邮件",
    toolTraces: [],
    status: "completed",
    createdAt: Math.floor(startMs / 1000),
  };

  // 1. 等待首包阶段：展示呼吸星芒光环、声波柱、流光扫光条与实时读秒
  await act(async () =>
    root.render(
      <AgentTurnList
        turns={[
          userTurn,
          {
            id: "a1",
            sessionId: "s1",
            role: "assistant",
            content: "",
            toolTraces: [],
            status: "running",
            createdAt: Math.floor(startMs / 1000),
          },
        ]}
        onOpenDraft={vi.fn()}
        onFocusApproval={vi.fn()}
      />,
    ),
  );
  expect(document.querySelector(".agent-thinking-orb")).not.toBeNull();
  expect(document.querySelectorAll(".agent-thinking-wave > span")).toHaveLength(
    3,
  );
  expect(document.querySelector(".agent-thinking-sweep-bar")).not.toBeNull();
  expect(document.body.textContent).toContain(
    "正在连接智能体沙箱与工作区上下文",
  );

  await act(async () => {
    vi.advanceTimersByTime(2600);
  });
  expect(document.querySelector(".agent-thinking-elapsed")?.textContent).toBe(
    "2.6s",
  );
  expect(document.body.textContent).toContain("正在深度分析邮件与协同工具");

  // 2. MCP 工具执行中：隐藏思考等待卡，工具行展示旋转动画图标
  await act(async () =>
    root.render(
      <AgentTurnList
        turns={[
          userTurn,
          {
            id: "a1",
            sessionId: "s1",
            role: "assistant",
            content: "",
            toolTraces: [
              {
                toolName: "get_workspace_context",
                summary: "正在读取工作区焦点",
                status: "running",
                durationMs: 0,
              },
            ],
            status: "running",
            createdAt: Math.floor(startMs / 1000),
          },
        ]}
        onOpenDraft={vi.fn()}
        onFocusApproval={vi.fn()}
      />,
    ),
  );
  expect(document.querySelector(".agent-thinking-pulse")).toBeNull();
  expect(document.querySelector(".agent-spin-icon")).not.toBeNull();

  // 3. 工具完成但模型正文尚未返回：重新接力展示思考动效卡片，避免视觉假死
  await act(async () =>
    root.render(
      <AgentTurnList
        turns={[
          userTurn,
          {
            id: "a1",
            sessionId: "s1",
            role: "assistant",
            content: "",
            toolTraces: [
              {
                toolName: "get_workspace_context",
                summary: "已读取焦点邮件",
                status: "allowed",
                durationMs: 18,
              },
            ],
            status: "running",
            createdAt: Math.floor(startMs / 1000),
          },
        ]}
        onOpenDraft={vi.fn()}
        onFocusApproval={vi.fn()}
      />,
    ),
  );
  expect(document.querySelector(".agent-spin-icon")).toBeNull();
  expect(document.querySelector(".agent-thinking-pulse")).not.toBeNull();

  // 4. 正文流式生成中：展示流式光标，完成后自动移除所有动态光标与声波
  await act(async () =>
    root.render(
      <AgentTurnList
        turns={[
          userTurn,
          {
            id: "a1",
            sessionId: "s1",
            role: "assistant",
            content: "Apple 账户审核已完成",
            reasoningText: "核对发件人与正文结论",
            toolTraces: [],
            status: "running",
            createdAt: Math.floor(startMs / 1000),
          },
        ]}
        onOpenDraft={vi.fn()}
        onFocusApproval={vi.fn()}
      />,
    ),
  );
  expect(document.querySelector(".agent-stream-caret")).not.toBeNull();

  await act(async () =>
    root.render(
      <AgentTurnList
        turns={[
          userTurn,
          {
            id: "a1",
            sessionId: "s1",
            role: "assistant",
            content: "Apple 账户审核已完成，可以重新购买。",
            reasoningText: "核对发件人与正文结论",
            toolTraces: [],
            status: "completed",
            createdAt: Math.floor(startMs / 1000),
          },
        ]}
        onOpenDraft={vi.fn()}
        onFocusApproval={vi.fn()}
      />,
    ),
  );
  expect(document.querySelector(".agent-stream-caret")).toBeNull();
  expect(document.querySelector(".agent-thinking-pulse")).toBeNull();
});
