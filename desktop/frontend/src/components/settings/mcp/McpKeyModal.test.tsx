import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { setCurrentLanguage } from "../../../i18n";
import type { EmailAccount } from "../../../types/account";
import type { McpCreateKeyResult } from "../../../types/mcp";
import { McpKeyModal } from "./McpKeyModal";

const createKeyMock = vi.fn().mockResolvedValue(undefined);
const updateKeyMock = vi.fn().mockResolvedValue(undefined);
const setModeMock = vi.fn();
const pushToastMock = vi.fn();

let mockMode: { open: boolean; created?: McpCreateKeyResult } = { open: false };
let mockAccounts: Array<
  Pick<EmailAccount, "id" | "name" | "email" | "provider">
> = [];

vi.mock("../../../state/AppContext", () => ({
  useApp: () => ({
    workspace: {
      get accounts() {
        return mockAccounts;
      },
    },
    mcpStore: {
      get keyModalMode() {
        return mockMode;
      },
      setKeyModalMode: setModeMock,
      createKey: createKeyMock,
      updateKey: updateKeyMock,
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

it("通过 Portal 挂载至 document.body，去重展示 14 账号并支持恢复全部与 Escape 隔离关闭", async () => {
  const outerEscSpy = vi.fn();
  window.addEventListener("keydown", outerEscSpy);
  try {
    await act(async () => {
      root.render(<McpKeyModal />);
    });

    const stage = document.getElementById("settings-stage")!;
    expect(stage.querySelector(".modal-backdrop")).toBeNull();
    const backdrop = document.body.querySelector(
      ":scope > .modal-backdrop.mcp-key-modal-backdrop",
    );
    expect(backdrop).not.toBeNull();
    expect(backdrop?.textContent).toContain("新建 MCP 客户端密钥");
    expect(backdrop?.textContent).toContain("默认全部 14 个邮箱");
    expect(backdrop?.textContent).not.toContain(
      "QQ 邮箱 · 1915992742 · 1915992742@qq.com",
    );
    expect(backdrop?.textContent).toContain("1915992742@qq.com");

    const checkboxes = backdrop!.querySelectorAll(
      '.mcp-accounts-grid button[role="checkbox"]',
    );
    expect(checkboxes.length).toBe(14);
    await act(async () => (checkboxes[0] as HTMLButtonElement).click());
    expect(backdrop?.textContent).toContain("已限定 1 / 14 个");

    const resetBtn = Array.from(backdrop!.querySelectorAll("button")).find(
      (b) => b.textContent === "恢复全部",
    )!;
    await act(async () => resetBtn.click());
    expect(backdrop?.textContent).toContain("默认全部 14 个邮箱");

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

it("新建默认同步包含 send_mail 与桌面审批，切换仅读写草稿时联动禁用发信", async () => {
  await act(async () => {
    root.render(<McpKeyModal />);
  });

  const submitBtn = Array.from(document.body.querySelectorAll("button")).find(
    (b) => b.textContent === "生成独立密钥",
  )!;
  await act(async () => submitBtn.click());
  expect(createKeyMock).toHaveBeenLastCalledWith(
    expect.objectContaining({
      scopes: ["read_meta", "read_body", "write_draft", "send_mail"],
      sendPolicy: "approval",
      allowedAccountIds: [],
    }),
  );

  const draftsTplBtn = Array.from(
    document.body.querySelectorAll(".mcp-seg-btn"),
  ).find((b) => b.textContent === "仅读写草稿") as HTMLButtonElement;
  await act(async () => draftsTplBtn.click());
  await act(async () => submitBtn.click());
  expect(createKeyMock).toHaveBeenLastCalledWith(
    expect.objectContaining({
      scopes: ["read_meta", "read_body", "write_draft"],
      sendPolicy: "disabled",
    }),
  );
});
