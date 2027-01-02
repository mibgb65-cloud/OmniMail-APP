import { act, type ReactNode } from "react";
import { createRoot } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { ImportStep } from "../src/components/onboarding/setup/ImportStep";
import { useMailImportStore } from "../src/state/useMailImportStore";
import { mapSnapshot } from "../src/services/mailImportMapping";
import {
  IDLE_MAIL_IMPORT_STATE,
  isMailImportProgressPayload,
} from "../src/types/mailImport";

const api = vi.hoisted(() => ({
  getState: vi.fn(),
  resetState: vi.fn(),
  startImport: vi.fn(),
  discoverClients: vi.fn(),
}));
const toast = vi.fn();
const next = vi.fn();
const open = vi.fn();
let store: ReturnType<typeof useMailImportStore>;
vi.mock("../src/services/backendClient", () => ({
  mailImportApi: api,
  parseBackendError: (err: unknown) => err,
}));
vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({
    workspace: {
      accounts: [{ id: "box", email: "one@example.test", provider: "outlook" }],
    },
    mailImportStore: store,
    toastStore: { pushToast: toast },
  }),
}));
vi.mock("../src/components/onboarding/setup/SetupLayout", () => ({
  SetupIntro: ({ children }: { children: ReactNode }) => <div>{children}</div>,
  SetupPanel: ({
    title,
    children,
    action,
    secondary,
  }: {
    title: string;
    children: ReactNode;
    action: ReactNode;
    secondary: ReactNode;
  }) => (
    <section>
      {title}
      {children}
      {secondary}
      {action}
    </section>
  ),
}));

const source = {
  name: "one@example.test",
  client: "Foxmail",
  accountId: "box",
  imported: 0,
  skipped: 0,
  failed: 0,
  status: "running" as const,
};
const running = {
  ...IDLE_MAIL_IMPORT_STATE,
  jobId: "batch",
  startedAtMs: 22,
  status: "running" as const,
  sources: [source],
  currentSource: "mail.db#42",
};
const done = mapSnapshot({
  ...running,
  status: "completed",
  finishedAtMs: 34,
  importedCount: 12,
  skippedDuplicate: 3,
  missingBodyCount: 2,
  incompleteCount: 1,
  textOnlyCount: 12,
  sources: [
    {
      ...source,
      status: "completed",
      imported: 12,
      skipped: 3,
      missingBody: 2,
      incomplete: 1,
      textOnly: 12,
    },
  ],
});
let host: HTMLElement;
let root: ReturnType<typeof createRoot>;
function Fixture({ visible = true }) {
  store = useMailImportStore("home", () => {}, toast, open);
  return visible ? <ImportStep onBack={() => {}} onNext={next} /> : null;
}
async function click(label: string) {
  const button = Array.from(host.querySelectorAll("button")).find(
    (b) => b.textContent?.trim() === label,
  );
  expect(button?.disabled).toBe(false);
  await act(async () => button!.click());
}
beforeEach(async () => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  vi.useFakeTimers();
  vi.resetAllMocks();
  host = document.createElement("div");
  root = createRoot(host);
  api.getState.mockResolvedValue(IDLE_MAIL_IMPORT_STATE);
  api.resetState.mockResolvedValue(IDLE_MAIL_IMPORT_STATE);
  api.startImport.mockResolvedValue(running);
  api.discoverClients.mockResolvedValue({
    id: "plan",
    notices: [],
    sources: [
      {
        ...source,
        id: "fox",
        email: source.name,
        archiveId: "offline",
        format: "MIME",
        path: "/Storage/private",
      },
    ],
  });
  await act(async () => root.render(<Fixture />));
  await act(async () => vi.advanceTimersByTimeAsync(1));
});
afterEach(async () => {
  await act(async () => root.unmount());
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

it("开始导入、收到进度和完成事件均停留在当前步骤，只在主动点击下一步后前进", async () => {
  expect(host.textContent).not.toMatch(/MIME|缓存|数据库|Storage/);
  await click("开始导入");
  expect(api.startImport).toHaveBeenCalledOnce();
  expect(next).not.toHaveBeenCalled();
  expect(host.querySelector('[role="progressbar"]')).toBeTruthy();
  expect(host.textContent).not.toContain("mail.db");
  await act(async () => store.applyProgress(done));
  expect(next).not.toHaveBeenCalled();
  expect(toast).not.toHaveBeenCalled();
  expect(host.textContent).toContain("导入结果");
  expect(host.textContent).toContain("已导入 12 封邮件");
  expect(host.textContent).toContain("2 封邮件缺少正文");
  expect(host.textContent).toContain("附件不完整");
  expect(host.querySelector('[role="progressbar"]')).toBeNull();
  await click("下一步");
  expect(next).toHaveBeenCalledOnce();
});

it("后台导入结束只提醒一次，点击通知可查看结果", async () => {
  await click("开始导入");
  await click("下一步");
  expect(next).toHaveBeenCalledOnce();
  await act(async () => root.render(<Fixture visible={false} />));
  await act(async () => {
    store.applyProgress(done);
    store.applyProgress(done);
  });
  expect(toast).toHaveBeenCalledOnce();
  const notice = toast.mock.calls[0][0];
  expect(notice).toMatchObject({
    title: "已导入 12 封邮件",
    tone: "warning",
    actionLabel: "查看结果",
  });
  notice.onAction();
  expect(open).toHaveBeenCalledOnce();
});

it("快速完成时不跳转，拒绝无效的导入数量", async () => {
  api.startImport.mockResolvedValue(done);
  await click("开始导入");
  expect(next).not.toHaveBeenCalled();
  expect(toast).not.toHaveBeenCalled();
  expect(isMailImportProgressPayload(done)).toBe(true);
  expect(isMailImportProgressPayload({ ...done, missingBodyCount: -1 })).toBe(
    false,
  );
  expect(
    isMailImportProgressPayload({
      ...done,
      sources: [{ ...source, textOnly: "x" }],
    }),
  ).toBe(false);
});
