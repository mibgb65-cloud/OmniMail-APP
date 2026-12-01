import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { setCurrentLanguage } from "../../i18n";
import type { McpSendApproval } from "../../types/mcp";
import {
  formatApprovalCountdown,
  McpSendApprovalDock,
} from "./McpSendApprovalDock";

const approveMock = vi.fn().mockResolvedValue(undefined);
const editMock = vi.fn().mockResolvedValue(undefined);
const rejectMock = vi.fn().mockResolvedValue(undefined);
const refreshMock = vi.fn().mockResolvedValue(undefined);
const setFocusMock = vi.fn();

let mockApprovals: McpSendApproval[] = [];
let mockFocusedId = "";

vi.mock("../../state/AppContext", () => ({
  useApp: () => ({
    composeStore: { draft: null },
    connectStore: { tasks: [] },
    mcpStore: {
      get approvals() {
        return mockApprovals;
      },
      get focusedApprovalId() {
        return mockFocusedId;
      },
      setFocusedApprovalId: setFocusMock,
      approveRequest: approveMock,
      openApprovalInCompose: editMock,
      rejectRequest: rejectMock,
      refreshAll: refreshMock,
    },
  }),
}));

function makeApproval(
  id: string,
  subject: string,
  expiresAt: number,
): McpSendApproval {
  return {
    id,
    clientId: "cli-1",
    clientName: "Claude Code",
    clientPreset: "claude_code",
    draftId: `draft-${id}`,
    accountId: "acc-1",
    fromEmail: "alex@company.com",
    providerLabel: "企业邮箱",
    to: ["sarah.chen@partner.io"],
    cc: ["ops@company.com"],
    bcc: [],
    subject,
    bodyPreview: "请确认附件条款。",
    state: "pending_approval",
    createdAt: Date.now() - 10_000,
    expiresAt,
  };
}

let root: Root;

beforeEach(() => {
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  vi.clearAllMocks();
  mockApprovals = [];
  mockFocusedId = "";
  setCurrentLanguage("zh-CN");
  document.body.innerHTML = "<div id='mount'></div>";
  root = createRoot(document.getElementById("mount")!);
});

afterEach(async () => {
  await act(async () => root.unmount());
});

it("计算 10 分钟倒计时与归零过期态", () => {
  expect(formatApprovalCountdown(1_000_000 + 582_000, 1_000_000)).toEqual({
    expired: false,
    clock: "09:42",
  });
  expect(formatApprovalCountdown(1_000_000, 1_000_500)).toEqual({
    expired: true,
    clock: "00:00",
  });
});

it("支持多条待审批请求切换，并正确触发批准/写信窗微调/拒绝回调", async () => {
  const future = Date.now() + 300_000;
  mockApprovals = [
    makeApproval("apr-1", "Re: Q4 商务合同确认", future),
    makeApproval("apr-2", "项目周报汇总", future),
  ];

  await act(async () => {
    root.render(<McpSendApprovalDock />);
  });

  const dock = document.querySelector(".mcp-approval-dock");
  expect(dock?.getAttribute("aria-live")).toBe("polite");
  expect(dock?.textContent).toContain("1 / 2");
  expect(dock?.textContent).toContain("Re: Q4 商务合同确认");

  const nextBtn = document.querySelector(
    'button[aria-label="下一条待审批请求"]',
  ) as HTMLButtonElement;
  await act(async () => nextBtn.click());
  expect(dock?.textContent).toContain("2 / 2");
  expect(dock?.textContent).toContain("项目周报汇总");

  const approveBtn = document.querySelector(
    ".mcp-dock-btn.is-approve",
  ) as HTMLButtonElement;
  const editBtn = document.querySelector(
    ".mcp-dock-btn.is-secondary",
  ) as HTMLButtonElement;
  const rejectBtn = document.querySelector(
    ".mcp-dock-btn.is-reject",
  ) as HTMLButtonElement;

  await act(async () => approveBtn.click());
  expect(approveMock).toHaveBeenCalledWith("apr-2");

  await act(async () => editBtn.click());
  expect(editMock).toHaveBeenCalledWith("apr-2");

  await act(async () => rejectBtn.click());
  expect(rejectMock).toHaveBeenCalledWith("apr-2");
});

it("倒计时归零后禁用批准与写信微调按钮，仅保留拒绝清理", async () => {
  mockApprovals = [makeApproval("apr-exp", "已过期请求", Date.now() - 2_000)];

  await act(async () => {
    root.render(<McpSendApprovalDock />);
  });

  expect(document.body.textContent).toContain("已超时");
  const approveBtn = document.querySelector(
    ".mcp-dock-btn.is-approve",
  ) as HTMLButtonElement;
  const editBtn = document.querySelector(
    ".mcp-dock-btn.is-secondary",
  ) as HTMLButtonElement;
  expect(approveBtn.disabled).toBe(true);
  expect(editBtn.disabled).toBe(true);
});
