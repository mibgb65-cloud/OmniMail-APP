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

it("思考摘要与 MCP 工具轨迹均保持常驻手风琴过渡壳体、箭头旋转标记，并消除重复回声轨迹", async () => {
  const turns: AgentTurn[] = [
    {
      id: "u1",
      sessionId: "s1",
      role: "user",
      content: "总结当前邮件",
      toolTraces: [],
      status: "completed",
      createdAt: 1_800_000_000,
    },
    {
      id: "a1",
      sessionId: "s1",
      role: "assistant",
      content: "已完成邮件要点归纳。",
      reasoningText: "先检查工作区焦点，再读取当前邮件会话全文。",
      toolTraces: [
        {
          toolName: "Run mcp_omnimail_get_workspace_context",
          summary: "Run mcp_omnimail_get_workspace_context",
          status: "allowed",
          durationMs: 0,
        },
        {
          toolName: "Run mcp_omnimail_get_workspace_context",
          summary: "Run mcp_omnimail_get_workspace_context",
          status: "allowed",
          durationMs: 0,
        },
        {
          toolName: "get_workspace_context",
          summary: "读取当前工作区视图上下文 · mail",
          status: "allowed",
          durationMs: 1301,
        },
        {
          toolName: "Run mcp_omnimail_get_thread",
          summary: "Run mcp_omnimail_get_thread",
          status: "allowed",
          durationMs: 0,
        },
        {
          toolName: "get_thread",
          summary: "读取邮件会话",
          status: "allowed",
          durationMs: 960,
        },
      ],
      status: "completed",
      createdAt: 1_800_000_002,
    },
  ];

  await act(async () =>
    root.render(
      <AgentTurnList
        turns={turns}
        onOpenDraft={vi.fn()}
        onFocusApproval={vi.fn()}
      />,
    ),
  );

  // 1. 冗余的 Run mcp_omnimail_* 回声被收敛为权威审计的 2 步
  expect(document.querySelector(".agent-trace-head")?.textContent).toContain(
    "MCP 工具协同与界面遥控轨迹 (2 步)",
  );
  expect(document.querySelectorAll(".agent-trace-row")).toHaveLength(2);

  // 2. MCP 工具轨迹手风琴展开/收起保持 DOM 常驻，仅切换 data-open 与旋转箭头状态
  const traceHead =
    document.querySelector<HTMLButtonElement>(".agent-trace-head")!;
  const traceShell = document.querySelector<HTMLElement>(
    ".agent-trace-card .agent-collapse-shell",
  )!;
  const traceChevron = document.querySelector<HTMLElement>(
    ".agent-trace-card .agent-collapse-chevron",
  )!;
  expect(traceShell.getAttribute("data-open")).toBe("true");
  expect(traceChevron.getAttribute("data-open")).toBe("true");

  await act(async () => traceHead.click());
  expect(traceHead.getAttribute("aria-expanded")).toBe("false");
  expect(traceShell.getAttribute("data-open")).toBe("false");
  expect(traceShell.getAttribute("aria-hidden")).toBe("true");
  expect(traceChevron.getAttribute("data-open")).toBe("false");
  expect(document.querySelectorAll(".agent-trace-row")).toHaveLength(2);

  // 3. 推理思考摘要同样采用常驻平滑折叠壳体与旋转箭头
  const reasonToggle = document.querySelector<HTMLButtonElement>(
    ".agent-reasoning-toggle",
  )!;
  const reasonShell = document.querySelector<HTMLElement>(
    ".agent-reasoning-box .agent-collapse-shell",
  )!;
  const reasonChevron = document.querySelector<HTMLElement>(
    ".agent-reasoning-box .agent-collapse-chevron",
  )!;
  expect(reasonShell.getAttribute("data-open")).toBe("false");
  expect(reasonChevron.getAttribute("data-open")).toBe("false");

  await act(async () => reasonToggle.click());
  expect(reasonToggle.getAttribute("aria-expanded")).toBe("true");
  expect(reasonShell.getAttribute("data-open")).toBe("true");
  expect(reasonChevron.getAttribute("data-open")).toBe("true");
});
