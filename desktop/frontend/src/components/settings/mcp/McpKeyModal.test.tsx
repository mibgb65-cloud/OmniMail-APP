import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { setCurrentLanguage } from "../../../i18n";
import type { EmailAccount } from "../../../types/account";
import type { McpAuditLog, McpCreateKeyResult } from "../../../types/mcp";
import { McpAuditLogCard } from "./McpAuditLogCard";
import { McpKeyModal } from "./McpKeyModal";

const createKeyMock = vi.fn().mockResolvedValue(undefined);
const updateKeyMock = vi.fn().mockResolvedValue(undefined);
const setModeMock = vi.fn();
const pushToastMock = vi.fn();

let mockMode: { open: boolean; created?: McpCreateKeyResult } = { open: false };
let mockAccounts: Array<
  Pick<EmailAccount, "id" | "name" | "email" | "provider">
> = [];
let mockLogs: McpAuditLog[] = [];

vi.mock("../../../state/AppContext", () => ({
  useApp: () => ({
    workspace: {
      get accounts() {
        return mockAccounts;
      },
      setOverlay: vi.fn(),
    },
    mcpStore: {
      get keyModalMode() {
        return mockMode;
      },
      status: {
        todayCallCount: 12,
        pendingApprovalCount: 0,
        hardBlockedTodayCount: 0,
        guardedTodayCount: 2,
      },
      auditFilter: "all" as const,
      get auditLogs() {
        return mockLogs;
      },
      approvals: [],
      setKeyModalMode: setModeMock,
      createKey: createKeyMock,
      updateKey: updateKeyMock,
      changeAuditFilter: vi.fn(),
      clearLogs: vi.fn(),
      setFocusedApprovalId: vi.fn(),
    },
    toastStore: { pushToast: pushToastMock },
  }),
}));

let root: Root;

beforeEach(() => {
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  if (!("ResizeObserver" in globalThis)) {
    Object.assign(globalThis, {
      ResizeObserver: class {
        observe() {}
        unobserve() {}
        disconnect() {}
      },
    });
  }
  vi.clearAllMocks();
  setCurrentLanguage("zh-CN");
  mockMode = { open: true };
  mockLogs = [
    {
      id: "log-1",
      clientId: "c1",
      clientName: "deepseek-harness",
      toolName: "search_messages",
      targetSummary: "检索邮件「验证码」· 返回 10 封",
      status: "redacted",
      createdAt: 1796026701000,
    },
  ];
  mockAccounts = Array.from({ length: 14 }, (_, idx) => ({
    id: `acc-${idx + 1}`,
    name: idx === 0 ? "QQ 邮箱 · 1915992742" : `Gmail · user${idx + 1}`,
    email: idx === 0 ? "1915992742@qq.com" : `user${idx + 1}@gmail.com`,
    provider: idx === 0 ? "qq" : "gmail",
  }));
  document.body.innerHTML =
    "<div id='settings-stage' style='transform: translateY(0)'></div>";
  root = createRoot(document.getElementById("settings-stage")!);
});

afterEach(async () => {
  await act(async () => root.unmount());
});

it("Portal 挂载至 body，默认收起高级选项，展开后去重展示 14 账号并隔离 Escape", async () => {
  const outerEscSpy = vi.fn();
  window.addEventListener("keydown", outerEscSpy);
  try {
    await act(async () => root.render(<McpKeyModal />));
    const stage = document.getElementById("settings-stage")!;
    expect(stage.querySelector(".modal-backdrop")).toBeNull();
    const backdrop = document.body.querySelector(
      ":scope > .modal-backdrop.mcp-key-modal-backdrop",
    )!;
    expect(backdrop.textContent).toContain("默认全部 14 个常规邮箱");
    expect(backdrop.querySelector(".mcp-accounts-grid")).toBeNull();

    await act(async () =>
      (backdrop.querySelector(".mcp-adv-trigger") as HTMLButtonElement).click(),
    );
    expect(backdrop.textContent).not.toContain(
      "QQ 邮箱 · 1915992742 · 1915992742@qq.com",
    );
    expect(backdrop.textContent).toContain("1915992742@qq.com");
    const checkboxes = backdrop.querySelectorAll(
      '.mcp-accounts-grid button[role="checkbox"]',
    );
    expect(checkboxes.length).toBe(14);
    await act(async () => (checkboxes[0] as HTMLButtonElement).click());
    expect(backdrop.textContent).toContain("已限定 1 / 14 个");

    const resetBtn = Array.from(backdrop.querySelectorAll("button")).find(
      (b) => b.textContent === "恢复全部",
    )!;
    await act(async () => resetBtn.click());
    expect(backdrop.textContent).toContain("默认全部 14 个常规邮箱");

    await act(async () => {
      window.dispatchEvent(
        new KeyboardEvent("keydown", { key: "Escape", bubbles: true }),
      );
    });
    expect(setModeMock).toHaveBeenCalledWith({ open: false });
    expect(outerEscSpy).not.toHaveBeenCalled();
  } finally {
    window.removeEventListener("keydown", outerEscSpy);
  }
});

it("支持三选一授权模式与 DeepSeek 预设联动，审计记录默认折叠按需展开", async () => {
  await act(async () =>
    root.render(
      <>
        <McpAuditLogCard />
        <McpKeyModal />
      </>,
    ),
  );
  const stage = document.getElementById("settings-stage")!;
  expect(stage.querySelector(".mcp-audit-list")).toBeNull();
  await act(async () =>
    (stage.querySelector(".mcp-audit-toggle-btn") as HTMLButtonElement).click(),
  );
  expect(stage.textContent).toContain("deepseek-harness");
  expect(stage.textContent).toContain("已脱敏");

  const deepseekBtn = Array.from(
    document.body.querySelectorAll(".mcp-seg-btn"),
  ).find((b) => b.textContent === "DeepSeek") as HTMLButtonElement;
  await act(async () => deepseekBtn.click());

  const submitBtn = Array.from(document.body.querySelectorAll("button")).find(
    (b) => b.textContent === "生成独立密钥",
  )!;
  await act(async () => submitBtn.click());
  expect(createKeyMock).toHaveBeenLastCalledWith(
    expect.objectContaining({
      preset: "deepseek",
      name: "DeepSeek Harness",
      scopes: ["read_meta", "read_body", "write_draft", "send_mail"],
      sendPolicy: "approval",
    }),
  );

  const draftsCard = Array.from(
    document.body.querySelectorAll('.mcp-policy-card[role="radio"]'),
  ).find((b) => b.textContent?.includes("读写草稿")) as HTMLButtonElement;
  await act(async () => draftsCard.click());
  await act(async () => submitBtn.click());
  expect(createKeyMock).toHaveBeenLastCalledWith(
    expect.objectContaining({
      scopes: ["read_meta", "read_body", "write_draft"],
      sendPolicy: "disabled",
    }),
  );
});
