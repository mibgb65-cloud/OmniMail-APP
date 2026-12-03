import { act, useCallback, useRef, useState } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { INITIAL_MAILS } from "../src/data/mails";
import type { ScopedMailCounts } from "../src/services/backendClient";
import { useMailLabels } from "../src/state/useMailLabels";
import { useMailScopedCounts } from "../src/state/useMailScopedCounts";
import type { MailItem } from "../src/types/mail";

function deferred<T>() {
  let resolve!: (value: T) => void;
  let reject!: (err: unknown) => void;
  const promise = new Promise<T>((res, rej) => {
    resolve = res;
    reject = rej;
  });
  return { promise, resolve, reject };
}

const api = vi.hoisted(() => ({
  getScopedCounts: vi.fn<() => Promise<ScopedMailCounts>>(),
  listLabels: vi.fn(async () => [
    { id: "lbl-1", name: "项目", color: "#2563eb" },
  ]),
  applyLabels: vi.fn<() => Promise<void>>(),
  saveLabel: vi.fn(),
  deleteLabel: vi.fn(async () => undefined),
}));

vi.mock("../src/services/backendClient", () => ({ mailApi: api }));
vi.mock("../src/state/storageHelpers", () => ({ isWailsDesktop: () => true }));

const baseMails: MailItem[] = [
  { ...INITIAL_MAILS[0], id: "m1", labels: [] },
  { ...INITIAL_MAILS[0], id: "m2", labels: ["lbl-1"] },
  { ...INITIAL_MAILS[0], id: "m3", labels: [] },
];

type HarnessHandle = {
  toggle: (ids: string[], labelId: string) => void;
  refresh: () => Promise<void>;
  setOptimistic: (count: number) => void;
  getCounts: () => {
    folders: Record<string, number>;
    labels: Record<string, number>;
  };
};

let handle: HarnessHandle;

function Harness() {
  const [mails, setMails] = useState<MailItem[]>(baseMails);
  const [, setActiveLabelId] = useState<string | null>(null);
  const buildQuery = useCallback(
    () => ({ keyword: "", folder: "inbox", tab: "all" }),
    [],
  );
  const activeQueryRef = useRef<typeof buildQuery | null>(buildQuery);
  const counts = useMailScopedCounts(buildQuery, null, activeQueryRef, mails);
  const labels = useMailLabels(
    mails,
    setMails,
    setActiveLabelId,
    counts.setLabelCounts,
    counts.refreshCounts,
  );
  handle = {
    toggle: labels.toggleMailLabel,
    refresh: counts.refreshCounts,
    setOptimistic: (n) =>
      counts.setLabelCounts((prev) => ({ ...prev, "lbl-1": n })),
    getCounts: () => ({
      folders: counts.folderCounts,
      labels: counts.labelCounts,
    }),
  };
  return <output id="cnt">{counts.labelCounts["lbl-1"] ?? 0}</output>;
}

let root: Root;

beforeEach(() => {
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  vi.clearAllMocks();
  api.getScopedCounts.mockResolvedValue({
    folders: { inbox: 3 },
    labels: { "lbl-1": 5 },
  });
  api.applyLabels.mockResolvedValue(undefined);
  root = createRoot(document.body.appendChild(document.createElement("div")));
});

afterEach(() => {
  act(() => {
    root.unmount();
    document.body.replaceChildren();
  });
});

async function runToggle(
  ids: string[],
  expectedOpt: number,
  serverCount: number,
  fail = false,
) {
  const pending = deferred<void>();
  api.applyLabels.mockReturnValueOnce(pending.promise);
  api.getScopedCounts.mockResolvedValueOnce({
    folders: { inbox: 3 },
    labels: { "lbl-1": serverCount },
  });
  act(() => handle.toggle(ids, "lbl-1"));
  expect(handle.getCounts().labels["lbl-1"]).toBe(expectedOpt);
  await act(async () => {
    if (fail) pending.reject(new Error("db busy"));
    else pending.resolve();
    await Promise.resolve();
  });
  expect(handle.getCounts().labels["lbl-1"]).toBe(serverCount);
}

it("useMailLabels 三态乐观增减准确，且 applyLabels 失败后触发对账恢复真实计数", async () => {
  await act(async () => root.render(<Harness />));
  await act(async () => handle.refresh());
  expect(handle.getCounts().labels["lbl-1"]).toBe(5);

  // unchecked -> add (+1), indeterminate -> add (+1), checked -> remove (-3)
  await runToggle(["m1"], 6, 6);
  await runToggle(["m1", "m2", "m3"], 7, 7);
  await runToggle(["m1", "m2", "m3"], 4, 4);
  // 失败分支：乐观值 +1，但 finally 触发 refreshCounts 恢复真实值 4
  await runToggle(["m1"], 5, 4, true);
});

it("useMailScopedCounts 乱序返回与乐观改写期间由序号保护不覆盖新值", async () => {
  await act(async () => root.render(<Harness />));
  const slow = deferred<ScopedMailCounts>();
  const fast = deferred<ScopedMailCounts>();
  api.getScopedCounts
    .mockReturnValueOnce(slow.promise)
    .mockReturnValueOnce(fast.promise);

  const pSlow = handle.refresh();
  const pFast = handle.refresh();
  await act(async () => {
    fast.resolve({ folders: { inbox: 9 }, labels: { "lbl-1": 9 } });
    await pFast;
  });
  expect(handle.getCounts()).toEqual({
    folders: { inbox: 9 },
    labels: { "lbl-1": 9 },
  });

  // 先发的慢请求晚返回，不能把新计数回退为 1
  await act(async () => {
    slow.resolve({ folders: { inbox: 1 }, labels: { "lbl-1": 1 } });
    await pSlow;
  });
  expect(handle.getCounts()).toEqual({
    folders: { inbox: 9 },
    labels: { "lbl-1": 9 },
  });

  // 乐观写入递增序号，早于写入发出的在途刷新返回后不可覆盖乐观值
  const inFlight = deferred<ScopedMailCounts>();
  api.getScopedCounts.mockReturnValueOnce(inFlight.promise);
  const pInFlight = handle.refresh();
  act(() => handle.setOptimistic(10));
  expect(handle.getCounts().labels["lbl-1"]).toBe(10);
  await act(async () => {
    inFlight.resolve({ folders: { inbox: 9 }, labels: { "lbl-1": 9 } });
    await pInFlight;
  });
  expect(handle.getCounts().labels["lbl-1"]).toBe(10);
});
