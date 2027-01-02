import { act, useLayoutEffect } from "react";
import { createRoot } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { TopBarImportChip } from "../src/components/shell/TopBarImportChip";
import { useClientImport } from "../src/components/overlays/mail-import/clients/useClientImport";
import { useMailImportStore } from "../src/state/useMailImportStore";
import {
  IDLE_MAIL_IMPORT_STATE,
  type MailImportJobState,
} from "../src/types/mailImport";

const { api, refresh, toast } = vi.hoisted(() => ({
  api: {
    discoverClients: vi.fn(),
    setOverlay: vi.fn(),
    getState: vi.fn(),
    startImport: vi.fn(),
    resetState: vi.fn(),
  },
  refresh: vi.fn(),
  toast: vi.fn(),
}));
vi.mock("../src/services/backendClient", () => ({
  mailImportApi: api,
  parseBackendError: (error: unknown) => error,
}));
vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({
    workspace: {
      setOverlay: api.setOverlay,
      accounts: [{ id: "box", email: "a@example.test" }],
    },
    toastStore: { pushToast: toast },
    mailImportStore: {
      startImport: api.startImport,
      isActive: true,
      job: { ...job, accountId: "box", sources: preview.sources },
    },
  }),
}));

const preview = {
  id: "preview",
  notices: [],
  sources: [
    { id: "found", email: "A@example.test", archiveId: "auto-a" },
    { id: "unknown", email: "", archiveId: "auto-b" },
  ],
};
const job: MailImportJobState = {
  ...IDLE_MAIL_IMPORT_STATE,
  profileId: "home",
  jobId: "batch",
  status: "running",
  startedAtMs: 23,
};
let plan: ReturnType<typeof useClientImport>;
let store: ReturnType<typeof useMailImportStore>;
let root: ReturnType<typeof createRoot>;
let host: HTMLElement;

function Fixture({ scan = false, profile = "home" }) {
  const next = useClientImport(scan);
  const current = useMailImportStore(profile, refresh, toast);
  useLayoutEffect(() => {
    plan = next;
    store = current;
  });
  return null;
}
beforeEach(() => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  vi.useFakeTimers();
  vi.resetAllMocks();
  host = document.createElement("div");
  root = createRoot(host);
  api.getState.mockResolvedValue(IDLE_MAIL_IMPORT_STATE);
  api.resetState.mockResolvedValue(IDLE_MAIL_IMPORT_STATE);
  api.startImport.mockResolvedValue(job);
  api.discoverClients.mockResolvedValue(preview);
});
afterEach(async () => {
  await act(async () => root.unmount());
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

it("从顶栏回到客户端批次时再次导入可匹配所有邮箱", async () => {
  await act(async () => root.render(<TopBarImportChip />));
  await act(async () => host.querySelector("button")!.click());
  expect(api.setOverlay).toHaveBeenCalledExactlyOnceWith({
    type: "mail-import",
    accountId: undefined,
  });
});

it("启动后一次提交所有已匹配邮箱与自动归档，不需要追加步骤", async () => {
  await act(async () => root.render(<Fixture scan />));
  await act(async () => vi.advanceTimersByTimeAsync(1));
  expect(plan.canStart).toBe(true);
  await act(async () => {
    await plan.start();
  });
  expect(api.startImport).toHaveBeenCalledExactlyOnceWith({
    previewId: "preview",
    selections: [
      { sourceId: "found", accountId: "box", automatic: true },
      { sourceId: "unknown", accountId: "auto-b", automatic: true },
    ],
  });
});

it("手动指定的归档优先于地址匹配", async () => {
  await act(async () => root.render(<Fixture scan />));
  await act(async () => vi.advanceTimersByTimeAsync(1));
  await act(async () => plan.assign("found", "auto-a"));
  await act(async () => {
    await plan.start();
  });
  expect(api.startImport.mock.calls[0][0].selections[0]).toEqual({
    sourceId: "found",
    accountId: "auto-a",
    automatic: false,
  });
});

it("切换入口时取消扫描，忽略迟到结果，过期清单自动恢复并保留选择", async () => {
  const pending = Promise.withResolvers<unknown>();
  api.discoverClients.mockReturnValueOnce(pending.promise);
  await act(async () => root.render(<Fixture scan />));
  await act(async () => vi.advanceTimersByTimeAsync(1));
  const signal = api.discoverClients.mock.calls[0][2];
  await act(async () => root.render(<Fixture />));
  expect(signal.aborted).toBe(true);
  await act(async () => root.render(<Fixture scan />));
  await act(async () => vi.advanceTimersByTimeAsync(1));
  await act(async () =>
    pending.resolve({ id: "old", sources: [], notices: [] }),
  );
  expect(plan.rows).toHaveLength(2);
  await act(async () => plan.update(["unknown"], { checked: false }));
  api.discoverClients.mockRejectedValueOnce({
    code: "ERR_INVALID_INPUT",
    message: "stale",
  });
  await act(async () => plan.scan("auto"));
  expect(api.discoverClients).toHaveBeenLastCalledWith(
    "auto",
    "",
    expect.any(AbortSignal),
  );
  expect(plan.selected.map((row) => row.source.id)).toEqual(["found"]);
  expect(plan.canStart).toBe(true);
});

it("快速完成时慢启动响应和旧进度不能重开任务，切换空间后只刷新新的邮箱", async () => {
  const pending = Promise.withResolvers<MailImportJobState>();
  api.startImport.mockReturnValueOnce(pending.promise);
  await act(async () => root.render(<Fixture />));
  const started = store.startImport({
    previewId: "preview",
    selections: [{ sourceId: "found", accountId: "box" }],
  });
  const done = { ...job, status: "completed" as const, importedCount: 3 };
  await act(async () => {
    store.applyProgress(job);
    store.applyProgress(done);
    store.applyProgress(job);
    store.applyProgress(done);
    pending.resolve(job);
    await started;
  });
  expect(store.job).toEqual(done);
  expect(refresh).toHaveBeenCalledTimes(1);
  expect(toast).toHaveBeenCalledTimes(1);
  await act(async () => store.resetJob());
  await act(async () => store.applyProgress(job));
  expect(store.job.status).toBe("idle");
  await act(async () => store.resetForSwitch());
  await act(async () => root.render(<Fixture profile="work" />));
  await act(async () => store.applyProgress(done));
  expect(store.job.status).toBe("idle");
  await act(async () =>
    store.applyProgress({ ...job, profileId: "work", startedAtMs: 5 }),
  );
  expect(store.job.status).toBe("running");
  expect(refresh).toHaveBeenCalledTimes(1);
});
