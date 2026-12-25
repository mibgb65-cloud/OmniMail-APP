import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { setCurrentLanguage } from "../src/i18n";
import {
  installResizeObserverStub,
  setNativeInputValue,
} from "../src/components/ai/agentCopilotTestFixture";
import { McpSettingsTab } from "../src/components/settings/mcp/McpSettingsTab";
import { accounts } from "../src/components/settings/mcp/mcpKeyModalFixtures";
import { mockMailTools } from "../src/services/mcpMockCatalog";
import type { McpCreateKeyInput } from "../src/types/mcp";

const api = vi.hoisted(() => ({
  createClientKey: vi.fn(),
  importPlugin: vi.fn(),
}));
vi.mock("../src/services/backendClient", () => ({
  mcpApi: api,
  parseBackendError: (err: Error) => err,
}));
vi.mock("../src/state/storageHelpers", () => ({ isWailsDesktop: () => true }));
vi.mock("../bindings/omnimail/services/agentservice", () => ({
  ListMailMcpTools: async () => mockMailTools(),
}));
vi.mock("../bindings/omnimail/services/mcpservice", () => ({
  ImportPlugin: api.importPlugin,
}));
const workspace = { activeProfileId: "sample", accounts: [...accounts] };
const store = {
  status: { enabled: true, running: true },
  refreshAll: vi.fn(),
  keyModalMode: { open: false },
};
vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({ workspace, mcpStore: store }),
}));
let root: Root;
const render = () =>
  act(async () =>
    root.render(<McpSettingsTab section="connect" onSectionChange={vi.fn()} />),
  );
const button = (label: string) =>
  Array.from(document.querySelectorAll("button")).find(
    (el) =>
      el.getAttribute("aria-label") === label ||
      el.textContent?.trim() === label,
  )!;
const click = (label: string) => act(async () => button(label).click());
const checked = (label: string) => button(label).getAttribute("aria-checked");
const search = (query: string) =>
  act(async () =>
    setNativeInputValue(
      document.querySelector<HTMLInputElement>(
        '.quick-accounts input[type="search"]',
      )!,
      query,
    ),
  );
const connect = "安装 Codex 插件";
const all = "允许访问全部普通邮箱";
const contacts = "读取工作空间通讯录";
const otp = "读取验证码和密码重置邮件原文";
beforeEach(async () => {
  installResizeObserverStub();
  setCurrentLanguage("zh-CN");
  vi.resetAllMocks();
  workspace.accounts = [
    ...accounts,
    {
      ...accounts[0],
      id: "private",
      provider: "muse",
      email: "private@example.test",
    },
  ];
  api.createClientKey.mockImplementation(async (input: McpCreateKeyInput) => ({
    client: { ...input, id: "sample" },
    plainToken: "",
    endpointUrl: "",
  }));
  api.importPlugin.mockResolvedValue({ target: "codex", name: "Codex" });
  document.body.innerHTML = "<div id='mount'></div>";
  root = createRoot(document.getElementById("mount")!);
  await render();
});
afterEach(async () => act(async () => root.unmount()));

it("搜索多选保留已有邮箱，安装失败重试沿用同一授权，完成后恢复常用设置", async () => {
  expect(button(connect).disabled).toBe(true);
  expect(document.body.textContent).toContain("7 项权限 · 17 个接口");
  expect(button("private@example.test")).toBeUndefined();
  await click(accounts[0].email);
  await search("user14");
  await click("全选搜索结果");
  await search("");
  expect(checked(accounts[0].email)).toBe("true");
  expect(checked(accounts[13].email)).toBe("true");
  api.importPlugin.mockRejectedValueOnce(Error("安装失败"));
  await click(connect);
  expect(api.createClientKey).toHaveBeenCalledWith(
    expect.objectContaining({
      allowedAccountIds: ["acc-1", "acc-14"],
      allAccounts: false,
      scopes: expect.arrayContaining([
        "read_meta",
        "read_body",
        "read_folders",
        "read_attachments",
        "read_calendar",
        "write_draft",
        "ui_control",
      ]),
      sendPolicy: "disabled",
      allowOtpPlaintext: false,
    }),
  );
  expect(button(accounts[0].email).disabled).toBe(true);
  expect(button("恢复常用权限").disabled).toBe(true);
  await click("重试");
  expect(api.createClientKey).toHaveBeenCalledTimes(1);
  expect(api.importPlugin).toHaveBeenCalledTimes(2);
  await click("完成");
  expect(button(connect).disabled).toBe(true);
  expect(document.body.textContent).toContain("7 项权限 · 17 个接口");
});

it("选择当前所有邮箱仅提交指定 ID，切回多选时取消工作空间权限", async () => {
  await click("全选当前邮箱");
  expect(button(contacts).disabled).toBe(true);
  await click(all);
  await click(contacts);
  await click("读取资料库");
  await click("读取工作空间数据");
  expect(document.body.textContent).toContain("10 项权限 · 22 个接口");
  await click(all);
  expect(checked(contacts)).toBe("false");
  await click("申请发信");
  await click(otp);
  await click("读取邮件正文");
  expect(checked(otp)).toBe("false");
  expect(button(otp).disabled).toBe(true);
  await click(connect);
  const submitted = api.createClientKey.mock.calls[0][0];
  expect(submitted.allowedAccountIds).toEqual(accounts.map(({ id }) => id));
  expect(submitted.allAccounts).toBe(false);
  expect(submitted.scopes).toHaveLength(6);
  expect(submitted.allowOtpPlaintext).toBe(false);
  expect(submitted.sendPolicy).toBe("approval");
});

it("全部常规邮箱可选择全部 15 项常规授权，预览与生成配置一致", async () => {
  await click(all);
  for (const label of [
    contacts,
    "读取资料库",
    "读取工作空间数据",
    "整理邮件、标签与提醒",
    "管理规则、联系人与常用设置",
    "申请发信",
    "创建或更新日程",
    "提交自动化（需确认）",
    otp,
  ])
    await click(label);
  expect(document.body.textContent).toContain("15 项权限 · 36 个接口");
  expect(document.querySelectorAll(".access-endpoint")).toHaveLength(36);
  await click("其他客户端");
  await click("生成连接配置");
  expect(api.createClientKey).toHaveBeenCalledWith(
    expect.objectContaining({
      preset: "generic",
      allAccounts: true,
      allowedAccountIds: [],
      sendPolicy: "approval",
      allowOtpPlaintext: true,
    }),
  );
  expect(api.createClientKey.mock.calls[0][0].scopes).toHaveLength(15);
});

it("最小范围、恢复常用权限和账号移除都会更新可提交的授权", async () => {
  await click(accounts[0].email);
  await click("读取邮件正文");
  await click("恢复常用权限");
  expect(checked("读取附件和内嵌图片")).toBe("true");
  expect(checked(accounts[0].email)).toBe("true");
  for (const el of document.querySelectorAll<HTMLButtonElement>(
    '.quick-scopes [role="checkbox"][aria-checked="true"]',
  )) {
    if (el.getAttribute("aria-checked") === "true")
      await act(async () => el.click());
  }
  expect(button(connect).disabled).toBe(true);
  await click("恢复常用权限");
  workspace.accounts = accounts.slice(1);
  await render();
  expect(button(connect).disabled).toBe(true);
});
