import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { setCurrentLanguage } from "../../../i18n";
import { McpAuditLogCard } from "./McpAuditLogCard";
import { McpKeyModal } from "./McpKeyModal";
import { accounts, auditLogs } from "./mcpKeyModalFixtures";
const createKeyMock = vi.fn().mockResolvedValue(undefined);
const updateKeyMock = vi.fn().mockResolvedValue(undefined);
const setModeMock = vi.fn();
const pushToastMock = vi.fn();
vi.mock("../../../state/AppContext", () => ({
  useApp: () => ({
    workspace: {
      get accounts() {
        return accounts;
      },
      setOverlay: vi.fn(),
    },
    mcpStore: {
      keyModalMode: { open: true },
      status: {
        activeProfileName: "个人空间",
        todayCallCount: 12,
        pendingApprovalCount: 0,
        hardBlockedTodayCount: 0,
        guardedTodayCount: 2,
      },
      auditFilter: "all" as const,
      get auditLogs() {
        return auditLogs;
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
  document.body.innerHTML =
    "<div id='settings-stage' style='transform: translateY(0)'></div>";
  root = createRoot(document.getElementById("settings-stage")!);
});

afterEach(async () => {
  await act(async () => root.unmount());
});
it("默认不授权任何邮箱，只有显式全选才覆盖新增邮箱；Portal 隔离 Escape", async () => {
  const outerEscSpy = vi.fn();
  window.addEventListener("keydown", outerEscSpy);
  try {
    await act(async () => root.render(<McpKeyModal />));
    const stage = document.getElementById("settings-stage")!;
    expect(stage.querySelector(".modal-backdrop")).toBeNull();
    const backdrop = document.body.querySelector(
      ":scope > .modal-backdrop.mcp-key-modal-backdrop",
    )!;
    expect(backdrop.textContent).toContain("仅限当前工作空间：个人空间");
    const submit = getButton("生成独立密钥");
    expect(submit.disabled).toBe(true);
    expect(backdrop.textContent).toContain("请至少选择一个邮箱");
    expect(backdrop.textContent).toContain("demo@example.test");
    const checkboxes = backdrop.querySelectorAll(
      '.mcp-accounts-grid button[role="checkbox"]',
    );
    expect(checkboxes.length).toBe(14);
    await act(async () => (checkboxes[0] as HTMLButtonElement).click());
    expect(submit.disabled).toBe(false);
    expect(backdrop.textContent).toContain("已选 1 个");
    const all = getControl("switch", "授权整个工作空间的常规邮箱");
    await act(async () => all.click());
    expect(backdrop.textContent).toContain("包含此空间以后新增的常规邮箱");
    expect(backdrop.querySelector(".mcp-accounts-grid")).toBeNull();
    expect(backdrop.querySelector(".mcp-scope-all-state")).not.toBeNull();
    await act(async () => submit.click());
    expect(createKeyMock).toHaveBeenLastCalledWith(
      expect.objectContaining({
        allAccounts: true,
        allowedAccountIds: [],
        scopes: ["read_meta"],
      }),
    );
    await act(async () => all.click());
    expect(submit.disabled).toBe(true);

    await act(pressEscape);
    expect(setModeMock).toHaveBeenCalledWith({ open: false });
    expect(outerEscSpy).not.toHaveBeenCalled();
  } finally {
    window.removeEventListener("keydown", outerEscSpy);
  }
});

it("MCP 可独立授权草稿与审批发信；API 单独签发且不显示写入权限", async () => {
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

  const preset = getControl("combobox", "客户端预设");
  await act(async () => preset.click());
  expect(preset.getAttribute("aria-expanded")).toBe("true");
  await act(pressEscape);
  expect(preset.getAttribute("aria-expanded")).toBe("false");
  expect(setModeMock).not.toHaveBeenCalled();
  await act(async () => preset.click());
  await act(async () => getButton("DeepSeek").click());
  const search =
    document.body.querySelector<HTMLInputElement>("input[type=search]")!;
  await act(async () => {
    Object.getOwnPropertyDescriptor(
      HTMLInputElement.prototype,
      "value",
    )!.set!.call(search, "demo");
    search.dispatchEvent(new Event("input", { bubbles: true }));
  });
  expect(
    document.querySelectorAll('.mcp-accounts-grid [role="checkbox"]'),
  ).toHaveLength(1);
  await act(async () => getControl("checkbox", "demo@example.test").click());
  for (const label of ["管理草稿", "发起发送请求"]) {
    await act(async () => getControl("switch", label).click());
  }
  expect(document.body.textContent).toContain("每次发信需要桌面审批");
  const submitBtn = getButton("生成独立密钥");
  await act(async () => submitBtn.click());
  expect(createKeyMock).toHaveBeenLastCalledWith(
    expect.objectContaining({
      preset: "deepseek",
      name: "DeepSeek Harness",
      transport: "mcp",
      allAccounts: false,
      allowedAccountIds: ["acc-1"],
      scopes: ["read_meta", "write_draft", "send_mail"],
      sendPolicy: "approval",
    }),
  );

  await act(async () => getButton("HTTP API").click());
  expect(getButton("HTTP API").getAttribute("aria-pressed")).toBe("true");
  expect(document.body.textContent).not.toMatch(/发起发送请求|读取空间通讯录/);
  expect(document.body.textContent).toContain("HTTP API 仅提供本机只读访问");
  await act(async () => getControl("switch", "读取净化后的纯文本正文").click());
  await act(async () => submitBtn.click());
  expect(createKeyMock).toHaveBeenLastCalledWith(
    expect.objectContaining({
      transport: "api",
      scopes: ["read_meta", "read_body"],
      sendPolicy: "disabled",
    }),
  );
});

function getButton(text: string): HTMLButtonElement {
  return Array.from(document.body.querySelectorAll("button")).find(
    (button) => button.textContent === text,
  )!;
}
function getControl(role: string, label: string): HTMLButtonElement {
  return document.body.querySelector<HTMLButtonElement>(
    `button[role="${role}"][aria-label="${label}"]`,
  )!;
}
async function pressEscape() {
  window.dispatchEvent(
    new KeyboardEvent("keydown", { key: "Escape", bubbles: true }),
  );
}
