import { act, createContext, useContext, useState } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import {
  installResizeObserverStub,
  setNativeInputValue,
} from "../src/components/ai/agentCopilotTestFixture";
import { McpSettingsTab } from "../src/components/settings/mcp/McpSettingsTab";
import {
  accounts,
  auditLogs,
} from "../src/components/settings/mcp/mcpKeyModalFixtures";
import {
  findSection,
  mcpTopics,
  aiTopics,
} from "../src/components/settings/settingsTopics";
import { setCurrentLanguage, t } from "../src/i18n";
import { useMcpStore } from "../src/state/useMcpStore";
import type { McpAuditLog } from "../src/types/mcp";

const Context = createContext<unknown>(null);
const api = vi.hoisted(() => ({
  getStatus: vi.fn(),
  listClientKeys: vi.fn(),
  listPendingApprovals: vi.fn(),
  listAuditLogs: vi.fn(),
  clearAuditLogs: vi.fn(),
  createClientKey: vi.fn(),
  updateServerConfig: vi.fn(),
}));
vi.mock("../src/state/AppContext", () => ({
  useApp: () => useContext(Context),
}));
vi.mock("../src/services/backendClient", () => ({
  mcpApi: api,
  parseBackendError: (e: Error) => e,
}));
vi.mock("../src/state/useMcpRuntimeEvents", () => ({
  useMcpRuntimeEvents: () => {},
}));
const status = {
  activeProfileName: "测试空间",
  port: 42891,
  enabled: true,
  running: true,
  guardedTodayCount: 1,
  todayCallCount: 2,
  pendingApprovalCount: 0,
};
const deps = {
  activeProfileId: "test",
  applySettingsFromBackend: vi.fn(),
  openSavedDraft: vi.fn(),
  pushToast: vi.fn(),
};
function Harness() {
  const [section, onSectionChange] = useState(() =>
    findSection("", mcpTopics(t)),
  );
  const mcpStore = useMcpStore(deps);
  const workspace = { accounts, profiles: [], activeProfileId: "test" };
  return (
    <Context.Provider
      value={{ workspace, mcpStore, toastStore: { pushToast: deps.pushToast } }}
    >
      <McpSettingsTab section={section} onSectionChange={onSectionChange} />
    </Context.Provider>
  );
}
let root: Root;
const button = (text: string) =>
  Array.from(document.querySelectorAll("button")).find(
    (el) => el.textContent?.trim() === text,
  )!;
const click = (label: string) => act(async () => button(label).click());
const control = (label: string) =>
  document.querySelector<HTMLButtonElement>(`button[aria-label="${label}"]`)!;
beforeEach(async () => {
  vi.resetAllMocks();
  installResizeObserverStub();
  setCurrentLanguage("zh-CN");
  api.getStatus.mockResolvedValue(status);
  api.listClientKeys.mockResolvedValue([]);
  api.listPendingApprovals.mockResolvedValue([]);
  api.listAuditLogs.mockResolvedValue(auditLogs);
  document.body.innerHTML = "<div id='mount'></div>";
  root = createRoot(document.getElementById("mount")!);
  await act(async () => root.render(<Harness />));
});
afterEach(async () => {
  await act(async () => root.unmount());
});
it("快速接入的附件和正文权限联动，直接创建 API 密钥时单独选择只读权限", async () => {
  await click("快速接入");
  const body = control("读取邮件正文");
  const attachment = control("读取附件和内嵌图片");
  expect(attachment.getAttribute("aria-checked")).toBe("true");
  expect(body.getAttribute("aria-checked")).toBe("true");
  await act(async () => body.click());
  expect(attachment.getAttribute("aria-checked")).toBe("false");
  await act(async () => attachment.click());
  expect(body.getAttribute("aria-checked")).toBe("true");
  await click("创建 API 密钥");
  const selected = document.querySelector(
    '.mcp-key-editor [aria-pressed="true"]',
  );
  expect(selected?.textContent).toBe("HTTP API");
  expect(
    document.querySelector('.mcp-key-editor [aria-label="管理草稿"]'),
  ).toBeNull();
  expect(button("创建密钥").disabled).toBe(true);
  const account = document.querySelector<HTMLButtonElement>(
    '.mcp-key-editor [aria-label="demo@example.test"]',
  )!;
  await act(async () => account.click());
  await click("创建密钥");
  expect(api.createClientKey).toHaveBeenCalledWith(
    expect.objectContaining({
      transport: "api",
      scopes: ["read_meta"],
      allAccounts: false,
      allowedAccountIds: ["acc-1"],
      sendPolicy: "disabled",
    }),
  );
});
it("密钥编辑预览随草稿依赖和接入方式切换", async () => {
  await click("新建密钥");
  const dialog = document.querySelector(".mcp-key-editor")!;
  const totals = () => dialog.querySelector(".access-totals")?.textContent;
  expect(totals()).toContain("2 个接口");
  await act(async () => control("查看当前页面与界面操作").click());
  expect(totals()).toContain("5 个接口");
  expect(dialog.textContent).toContain("未开启“管理草稿”");
  await act(async () => control("管理草稿").click());
  expect(totals()).toContain("12 个接口");
  expect(dialog.textContent).not.toContain("未开启“管理草稿”");
  const apiButton = Array.from(dialog.querySelectorAll("button")).find(
    (el) => el.textContent === "HTTP API",
  )!;
  await act(async () => apiButton.click());
  expect(totals()).toContain("2 个接口");
  expect(dialog.textContent).not.toContain("get_workspace_context");
  expect(dialog.textContent).toContain("GET /api/v1/threads/{id}");
});
it("端口无效时禁止保存，保存后两个服务地址同步更新", async () => {
  expect(findSection("端口", mcpTopics(t))).toBe("service");
  expect(findSection("记忆", aiTopics(t))).toBe("memory");
  await click("本地服务");
  const field = document.querySelector<HTMLInputElement>("#mcp-port")!;
  await act(async () => setNativeInputValue(field, "65536"));
  expect(button("保存端口").disabled).toBe(true);
  expect(api.updateServerConfig).not.toHaveBeenCalled();
  api.updateServerConfig.mockResolvedValue({ ...status, port: 49999 });
  await act(async () => setNativeInputValue(field, "49999"));
  await click("保存端口");
  expect(api.updateServerConfig).toHaveBeenCalledWith(true, 49999);
  expect(document.body.textContent).toContain("127.0.0.1:49999/mcp");
  expect(document.body.textContent).toContain("127.0.0.1:49999/api/v1");
});
it("较慢的筛选结果不会覆盖新选择，取消清空会保留记录", async () => {
  await click("调用记录");
  let finish!: (logs: McpAuditLog[]) => void;
  api.listAuditLogs
    .mockReturnValueOnce(
      new Promise<McpAuditLog[]>((resolve) => {
        finish = resolve;
      }),
    )
    .mockResolvedValueOnce([{ ...auditLogs[0], clientName: "第二次筛选" }]);
  await click("待审批 0");
  await click("拦截与已隐藏 1");
  await act(async () => finish(auditLogs));
  expect(document.body.textContent).toContain("第二次筛选");
  await click("清空记录");
  await click("取消");
  expect(api.clearAuditLogs).not.toHaveBeenCalled();
});
it("外部客户端页不再展示接口目录，内置智能体目录保留搜索和详细说明", async () => {
  expect(document.querySelector(".access-directory")).toBeNull();
  await click("内置智能体");
  const dir = document.querySelector(".access-directory")!;
  expect(dir.textContent).not.toContain("各文件夹的邮件总数");
  const search = dir.querySelector<HTMLInputElement>("input[type=search]")!;
  await act(async () => setNativeInputValue(search, "各文件夹的邮件总数"));
  expect(dir.querySelectorAll(".access-endpoint")).toHaveLength(1);
  expect(dir.textContent).toContain("list_folders");
  expect(dir.textContent).toContain("各文件夹的邮件总数");
  await act(async () => setNativeInputValue(search, ""));
  await act(async () => control("详细说明").click());
  expect(dir.textContent).toContain("各文件夹的邮件总数");
});
