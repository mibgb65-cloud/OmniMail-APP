import { act } from "react";
import { createRoot } from "react-dom/client";
import { beforeEach, afterEach, it, vi, expect } from "vitest";
import { SyncImports } from "../src/components/overlays/mail-import/sync/SyncImports";
import { FolderSyncModal } from "../src/components/overlays/mail-import/sync/FolderSyncModal";

const api = vi.hoisted(() => ({
  pendingAccounts: vi.fn(),
  previewSync: vi.fn(),
}));
const syncImported = vi.fn();
const setOverlay = vi.fn();
const accounts = ["one", "two", "local"].map((id) => ({
  id,
  email: id + "@example.test",
  protocol: id === "local" ? "local" : "imap",
  provider: id === "local" ? "local-archive" : "outlook",
}));
vi.mock("../src/services/backendClient", () => ({ mailImportApi: api }));
vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({
    workspace: {
      accounts,
      setOverlay,
      folders: [
        {
          id: "imap:demo",
          accountId: "two",
          localOnly: true,
          path: "客户",
          delimiter: "/",
        },
      ],
    },
    mailImportStore: { syncImported, watchReport: () => () => {} },
  }),
}));
const plan = {
  id: "preview",
  accountId: "two",
  email: "two@example.test",
  total: 23,
  folders: 3,
  matched: 11,
  missing: ["客户", "客户/订单"],
  unavailable: [],
  textOnly: 2,
  incomplete: 1,
};
let root: ReturnType<typeof createRoot>;
let host: HTMLElement;
async function click(text: string) {
  const button = Array.from(host.querySelectorAll("button")).find(
    (b) =>
      b.textContent?.trim() === text || b.getAttribute("aria-label") === text,
  );
  expect(button?.disabled).toBe(false);
  await act(async () => button!.click());
}
beforeEach(() => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  vi.stubGlobal(
    "ResizeObserver",
    class {
      observe() {}
      unobserve() {}
      disconnect() {}
    },
  );
  Object.assign(HTMLDialogElement.prototype, {
    showModal: vi.fn(),
    close: vi.fn(),
  });
  vi.resetAllMocks();
  vi.useFakeTimers();
  host = document.createElement("div");
  document.body.appendChild(host);
  root = createRoot(host);
  api.pendingAccounts.mockResolvedValue(["one", "two", "local"]);
  api.previewSync.mockResolvedValue(plan);
  syncImported.mockResolvedValue({ jobId: "sync" });
});
afterEach(async () => {
  await act(async () => root.unmount());
  host.remove();
  vi.useRealTimers();
  Reflect.deleteProperty(HTMLDialogElement.prototype, "showModal");
  Reflect.deleteProperty(HTMLDialogElement.prototype, "close");
  vi.unstubAllGlobals();
});

it("本次导入分邮箱同步，查看缺少的文件夹和取消都不会上传", async () => {
  await act(async () => root.render(<SyncImports jobId="batch" />));
  expect(host.textContent).not.toContain("local@example.test");
  expect(api.pendingAccounts).toHaveBeenCalledWith("batch");
  expect(api.previewSync).not.toHaveBeenCalled();
  await click("同步到 two@example.test");
  expect(api.previewSync).toHaveBeenCalledWith(
    "two",
    "batch",
    expect.any(AbortSignal),
  );
  expect(host.textContent).toContain("客户/订单");
  expect(host.textContent).toContain("附件不完整");
  await click("暂不同步");
  expect(syncImported).not.toHaveBeenCalled();
  await click("同步到 two@example.test");
  await click("仅同步已有文件夹");
  expect(syncImported).toHaveBeenCalledExactlyOnceWith("preview", false);
});

it("手动选择上传时仍需确认创建目录，确认只用本次预览", async () => {
  api.pendingAccounts.mockResolvedValue(["two"]);
  await act(async () =>
    root.render(<SyncImports jobId="batch" reviewAccount="two" />),
  );
  expect(syncImported).not.toHaveBeenCalled();
  await click("创建并同步");
  expect(syncImported).toHaveBeenCalledExactlyOnceWith("preview", true);
});

it("目录齐全时本次导入与历史邮件均可先选择同步位置", async () => {
  api.previewSync.mockResolvedValue({ ...plan, missing: [], matched: 23 });
  await act(async () => root.render(<SyncImports initialAccountId="two" />));
  expect(host.textContent).not.toContain("one@example.test");
  await click("同步到 two@example.test");
  expect(syncImported).not.toHaveBeenCalled();
  expect(host.textContent).toContain("23 封邮件");
  await click("暂不同步");
  await act(async () => root.render(<SyncImports key="new" jobId="new" />));
  await click("同步到 two@example.test");
  expect(syncImported).not.toHaveBeenCalled();
  await click("同步到邮箱");
  expect(syncImported).toHaveBeenCalledExactlyOnceWith("preview", false);
});

it("解释无法同步的目录，重试查询时只展示可选操作", async () => {
  api.previewSync.mockRejectedValueOnce(new Error("internal"));
  api.previewSync.mockResolvedValue({
    ...plan,
    matched: 0,
    folders: 1,
    missing: [],
    unavailable: ["项目/订单"],
  });
  await act(async () => root.render(<SyncImports jobId="batch" />));
  await click("同步到 two@example.test");
  expect(host.textContent).not.toContain("internal");
  await click("重新检查");
  expect(host.textContent).toContain("项目/订单");
  expect(host.querySelectorAll("dialog button")).toHaveLength(1);
  expect(syncImported).not.toHaveBeenCalled();
});

it("退出导入页面后不使用迟到的检查结果启动同步", async () => {
  let reply: (p: typeof plan) => void = () => {};
  api.previewSync.mockReturnValue(
    new Promise((resolve) => {
      reply = resolve;
    }),
  );
  await act(async () => root.render(<SyncImports jobId="batch" />));
  await click("同步到 two@example.test");
  await act(async () => root.render(null));
  await act(async () => reply({ ...plan, missing: [] }));
  expect(api.previewSync.mock.calls[0][2].aborted).toBe(true);
  expect(syncImported).not.toHaveBeenCalled();
});

it("从目录菜单发起的同步仅预览所选目录，允许创建空目录", async () => {
  api.previewSync.mockResolvedValue({
    ...plan,
    total: 0,
    matched: 0,
    folders: 1,
    missing: ["客户"],
  });
  await act(async () =>
    root.render(<FolderSyncModal accountId="two" folderId="imap:demo" />),
  );
  await act(async () => vi.advanceTimersByTimeAsync(1));
  expect(api.previewSync).toHaveBeenCalledWith(
    "two",
    "",
    expect.any(AbortSignal),
    "imap:demo",
  );
  expect(api.pendingAccounts).not.toHaveBeenCalled();
  expect(host.textContent).not.toContain("仅同步已有文件夹");
  await click("创建并同步");
  expect(setOverlay).toHaveBeenCalledWith({
    type: "mail-import",
    accountId: "two",
  });
});
