import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { AgentToolTraceCard } from "../src/components/ai/AgentToolTraceCard";
import { setCurrentLanguage } from "../src/i18n";

let root: Root;
beforeEach(() => {
  setCurrentLanguage("zh-CN");
  document.body.innerHTML = "<main></main>";
  root = createRoot(document.querySelector("main")!);
});
afterEach(async () => {
  await act(async () => root.unmount());
});

it("参数错误显示实际工具和原因，兼容旧记录及用户拒绝", async () => {
  const reason = "参数 pageSize 不符合要求（maximum=5）。";
  await act(async () =>
    root.render(
      <AgentToolTraceCard
        onOpenDraft={vi.fn()}
        onFocusApproval={vi.fn()}
        traces={[
          {
            toolName: "search_mailbox",
            status: "invalid",
            summary: reason,
            durationMs: 0,
          },
          {
            toolName: "invalid_call",
            status: "denied",
            summary: "请使用本次已选资料的编号，例如 M1。",
            durationMs: 0,
          },
          {
            toolName: "get_message",
            status: "denied",
            summary: "已跳过",
            durationMs: 0,
          },
        ]}
      />,
    ),
  );
  const head = document.querySelector<HTMLButtonElement>(".agent-trace-head")!;
  await act(async () => head.click());
  const rows = [...document.querySelectorAll(".agent-trace-row")];
  expect(rows[0].textContent).toContain("搜索邮件");
  expect(rows[0].textContent).toContain("参数需修正");
  expect(rows[0].querySelector(".agent-step-reason")?.textContent).toBe(reason);
  expect(rows[1].textContent).toContain("参数需修正");
  expect(rows[1].textContent).toContain("M1");
  expect(rows[2].textContent).toContain("已拒绝");
});

it("仅参数纠错时操作记录标示纠错过程", async () => {
  await act(async () =>
    root.render(
      <AgentToolTraceCard
        onOpenDraft={vi.fn()}
        onFocusApproval={vi.fn()}
        traces={[
          {
            toolName: "search_mailbox",
            status: "invalid",
            summary: "参数有误",
            durationMs: 0,
          },
          {
            toolName: "search_mailbox",
            status: "allowed",
            summary: "已完成",
            durationMs: 1,
          },
        ]}
      />,
    ),
  );
  expect(document.querySelector(".agent-trace-head")?.textContent).toContain(
    "含参数修正",
  );
});
