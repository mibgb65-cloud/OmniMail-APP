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
import type { McpClientKey } from "../src/types/mcp";

const catalog = vi.hoisted(() => vi.fn());
vi.mock("../bindings/omnimail/services/agentservice", () => ({
  ListMailMcpTools: catalog,
}));
vi.mock("../src/state/storageHelpers", () => ({ isWailsDesktop: () => true }));
const direct: McpClientKey = {
  id: "sample",
  name: "Codex",
  preset: "codex",
  tokenPrefix: "demo",
  transport: "mcp",
  allAccounts: false,
  allowedAccountIds: ["acc-1", "acc-2"],
  scopes: [
    "read_meta",
    "read_folders",
    "read_body",
    "write_draft",
    "send_mail",
  ],
  sendPolicy: "direct_controlled",
  hourlySendLimit: 7,
  allowOtpPlaintext: true,
  createdAt: 0,
  updatedAt: 0,
};
const store = {
  status: { running: true },
  refreshAll: vi.fn(),
  keys: [direct],
  keyModalMode: { open: false },
};
vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({ workspace: { accounts }, mcpStore: store }),
}));
let root: Root;
const render = (section: "keys" | "internal" = "keys") =>
  act(async () =>
    root.render(<McpSettingsTab section={section} onSectionChange={vi.fn()} />),
  );
const active = () => document.querySelector('[role="tabpanel"]:not([hidden])')!;
const endpoints = (element: Element) =>
  Array.from(
    element.querySelectorAll(".access-endpoint code"),
    (el) => el.textContent,
  );
const click = (label: string) =>
  act(async () =>
    Array.from(active().querySelectorAll("button"))
      .find((el) => el.textContent === label)!
      .click(),
  );
beforeEach(() => {
  installResizeObserverStub();
  vi.resetAllMocks();
  catalog.mockImplementation(() => Promise.resolve(mockMailTools()));
  setCurrentLanguage("zh-CN");
  store.keys = [direct];
  document.body.innerHTML = "<div id='mount'></div>";
  root = createRoot(document.getElementById("mount")!);
});
afterEach(async () => {
  await act(async () => root.unmount());
});

it("旧密钥显示实际直发配额、验证码和授权邮箱，正文不授予文件读取", async () => {
  await render();
  const key = active().querySelector(".mcp-client-row")!;
  expect(key.textContent).toContain("5 项权限 · 13 个接口");
  expect(key.textContent).toContain("每小时 7 封");
  expect(key.textContent).toContain("验证码及密码重置邮件可读原文");
  expect(key.textContent).toContain("demo@example.test");
  expect(key.textContent).not.toContain("user3@example.test");
  expect(key.textContent).not.toContain("提交草稿供桌面审批");
  expect(endpoints(key)).toEqual(
    expect.arrayContaining([
      "get_thread",
      "delete_draft",
      "send_draft",
      "cancel_outbox_job",
    ]),
  );
  expect(endpoints(key)).not.toContain("read_attachment");
});

it("外部访问按组合授权筛选，API 密钥仅列出授权的 GET 路径", async () => {
  store.keys = [
    {
      ...direct,
      scopes: ["ui_control", "send_mail", "read_contacts"],
      sendPolicy: "disabled",
      allowOtpPlaintext: false,
    },
    {
      ...direct,
      id: "api",
      transport: "api",
      scopes: ["read_body"],
      sendPolicy: "disabled",
      allowOtpPlaintext: false,
    },
  ];
  await render();
  const keys = active().querySelectorAll(".mcp-client-row");
  expect(endpoints(keys[0])).toEqual([
    "get_workspace_context",
    "ui_navigate",
    "ui_highlight_messages",
  ]);
  expect(endpoints(keys[1])).toEqual(["GET /api/v1/threads/{id}"]);
  expect(endpoints(keys[0])).not.toContain("run_automation");
  expect(active().querySelector(".access-directory")).toBeNull();
});

it("业务资料的说明只显示密钥可读的关联数据", async () => {
  store.keys = [
    {
      ...direct,
      allAccounts: true,
      allowedAccountIds: [],
      scopes: ["read_business", "read_contacts", "read_calendar"],
      allowOtpPlaintext: false,
      sendPolicy: "disabled",
    },
  ];
  await render();
  const key = active().querySelector(".mcp-client-row")!;
  expect(key.textContent).toContain(
    "联系人、分组、备用邮箱、企业通讯录和黑名单",
  );
  expect(key.textContent).toContain("全部日程与待办");
  expect(key.textContent).not.toContain("邮件参与者");
  expect(key.textContent).not.toContain("远端文件夹");
});

it("内置目录按运行方式和搜索筛选，切换语言更新说明", async () => {
  await render("internal");
  expect(endpoints(active())).toHaveLength(43);
  expect(endpoints(active())).toContain("read_automations");
  expect(endpoints(active())).toContain("configure_automation");
  expect(active().textContent).toContain("发送邮件需逐封审批");
  await click("后台自动化");
  expect(endpoints(active())).toHaveLength(28);
  expect(endpoints(active())).not.toContain("delete_draft");
  expect(endpoints(active())).not.toContain("update_business_preferences");
  expect(endpoints(active())).not.toContain("read_automations");
  expect(endpoints(active())).not.toContain("configure_automation");
  expect(endpoints(active())).toContain("update_messages");
  expect(endpoints(active())).toContain("send_draft");
  const input = active().querySelector<HTMLInputElement>("input[type=search]")!;
  await act(async () => setNativeInputValue(input, "READ_LINKED_MAILBOX"));
  expect(endpoints(active())).toEqual(["read_linked_mailbox"]);
  await act(async () => setCurrentLanguage("en-US"));
  expect(active().textContent).toContain("Built-in only");
  expect(active().textContent).toContain("28 endpoints");
});

it("目录加载失败保留密钥操作，重试以后按服务端返回的工具精确展示", async () => {
  catalog.mockRejectedValueOnce(Error("unavailable"));
  await render();
  expect(active().textContent).toContain("撤销授权");
  expect(endpoints(active())).toEqual([]);
  catalog.mockResolvedValueOnce(
    mockMailTools().filter((tool) => tool.name === "list_folders"),
  );
  const retry = document.querySelector<HTMLButtonElement>(
    '[role="alert"] button',
  )!;
  await act(async () => retry.click());
  expect(endpoints(active().querySelector(".access-grant")!)).toEqual([
    "list_folders",
  ]);
});
