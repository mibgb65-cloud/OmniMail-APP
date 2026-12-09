import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import type { MailSearchQuery } from "../src/services/backendClient";
import { parseMailDeltaEvent } from "../src/state/historyMailDelta";
import { createMailDeltaCoalescer } from "../src/state/mailDeltaCoalescer";
import { useMailStore } from "../src/state/useMailStore";
import {
  createDeferred,
  makeHistoryMail,
  makeHistoryPage,
  makeHistoryRange,
  type MailListPage,
} from "./mailListHistoryFixtures";

const api = vi.hoisted(() => ({
  getScopedCounts: vi.fn(async () => ({ folders: { inbox: 10 }, labels: {} })),
  listLabels: vi.fn(async () => []),
  listMessages: vi.fn<(q: MailSearchQuery) => Promise<MailListPage>>(),
  matchMailIds: vi.fn(async (_q: MailSearchQuery, ids: string[]) => ids),
}));

vi.mock("../src/services/backendClient", () => ({
  mailApi: {
    getScopedCounts: api.getScopedCounts,
    listLabels: api.listLabels,
    listMessages: api.listMessages,
    matchMailIds: api.matchMailIds,
    allowRemoteImages: vi.fn(async () => ""),
    getThreadDetail: vi.fn(async () => null),
    markRead: vi.fn(async () => undefined),
  },
  parseBackendError: (err: unknown) => ({
    message: err instanceof Error ? err.message : String(err),
  }),
}));
vi.mock("../src/state/storageHelpers", () => ({ isWailsDesktop: () => true }));

function singlePage(idx: number, id: string): MailListPage {
  return makeHistoryPage([makeHistoryMail(idx, id)], 1, "", false, 1);
}

let store!: ReturnType<typeof useMailStore>;
function Harness() {
  store = useMailStore(true, true);
  return null;
}

let root: Root;

beforeEach(() => {
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  vi.clearAllMocks();
  root = createRoot(document.body.appendChild(document.createElement("div")));
});

afterEach(() => {
  act(() => {
    root.unmount();
    document.body.replaceChildren();
  });
});

it("A→B 切范围、revision 重置、普通 reload 打断时旧在途刷新绝不吞掉当前范围 pending 历史刷新", async () => {
  // 1. A→B 切换：A 在途历史刷新未返回时切到 B，B 首次 reload 期间来历史通知
  const inboxInit = makeHistoryPage(makeHistoryRange(1, 5), 5, "", false, 5);
  const inboxStaleHist = createDeferred<MailListPage>();
  const sentReload = createDeferred<MailListPage>();
  let sentHistCalls = 0;

  api.listMessages.mockImplementation(async (q) => {
    if (q.folder === "inbox") {
      return api.listMessages.mock.calls.length === 1
        ? inboxInit
        : inboxStaleHist.promise;
    }
    sentHistCalls++;
    return sentHistCalls === 1
      ? sentReload.promise
      : singlePage(99, "sent-hist");
  });

  await act(async () => root.render(<Harness />));
  act(() => store.refreshAfterMailDelta([], { "acc-qq": ["inbox"] }));
  await act(async () => store.selectFolder("sent"));
  act(() => store.refreshAfterMailDelta([], { "acc-qq": ["sent"] }));
  await act(async () => {
    inboxStaleHist.resolve(inboxInit);
    await Promise.resolve();
  });
  await act(async () => {
    sentReload.resolve(singlePage(1, "sent-old"));
    await Promise.resolve();
  });
  expect(sentHistCalls).toBe(2);
  expect(store.mails.map((m) => m.id)).toEqual(["sent-hist"]);

  // 2. 同范围 revision 重置（resetMailState）：旧 revision 在途刷新返回不吞新 revision pending
  const oldRevHist = createDeferred<MailListPage>();
  const newRevReload = createDeferred<MailListPage>();
  let revStage = 0;
  api.listMessages.mockImplementation(async () => {
    revStage++;
    if (revStage === 1) return oldRevHist.promise;
    if (revStage === 2) return newRevReload.promise;
    return singlePage(2, "rev2-hist");
  });
  act(() => store.refreshAfterMailDelta([], { "acc-qq": ["sent"] }));
  await act(async () => store.resetMailState());
  act(() => store.refreshAfterMailDelta([], { "acc-qq": ["inbox"] }));
  await act(async () => {
    oldRevHist.resolve(inboxInit);
    await Promise.resolve();
  });
  await act(async () => {
    newRevReload.resolve(singlePage(3, "rev2-init"));
    await Promise.resolve();
  });
  expect(revStage).toBe(3);
  expect(store.mails.map((m) => m.id)).toEqual(["rev2-hist"]);

  // 3. 普通 reloadMessages 打断在途历史刷新：reload 期间再来历史通知，旧刷新返回不吞新 pending
  const staleHist = createDeferred<MailListPage>();
  const normalReload = createDeferred<MailListPage>();
  let reloadStage = 0;
  api.listMessages.mockImplementation(async () => {
    reloadStage++;
    if (reloadStage === 1) return staleHist.promise;
    if (reloadStage === 2) return normalReload.promise;
    return singlePage(4, "after-reload-hist");
  });
  act(() => store.refreshAfterMailDelta([], { "acc-qq": ["inbox"] }));
  let reloadTask!: Promise<void>;
  act(() => {
    reloadTask = store.reloadMessages();
  });
  act(() => store.refreshAfterMailDelta([], { "acc-qq": ["inbox"] }));
  await act(async () => {
    staleHist.resolve(inboxInit);
    await Promise.resolve();
  });
  await act(async () => {
    normalReload.resolve(singlePage(5, "reloaded"));
    await reloadTask;
  });
  expect(reloadStage).toBe(3);
  expect(store.mails.map((m) => m.id)).toEqual(["after-reload-hist"]);
});

it("250ms 窗口内普通 updatedIds/removedIds 与无关账号 historyFolders 同批合并不吞普通列表刷新", async () => {
  let stage: "before" | "after" = "before";
  api.listMessages.mockImplementation(async () =>
    stage === "before"
      ? makeHistoryPage(makeHistoryRange(1, 3), 3, "", false, 3)
      : makeHistoryPage(makeHistoryRange(2, 2), 2, "", false, 2),
  );
  await act(async () => root.render(<Harness />));
  act(() => store.selectAccount("acc-qq"));
  await act(async () => Promise.resolve());
  expect(store.mails.length).toBe(3);

  let flushCb: (() => void) | null = null;
  const coalescer = createMailDeltaCoalescer(
    (ids, history, meta) => store.refreshAfterMailDelta(ids, history, meta),
    250,
    (cb) => {
      flushCb = cb as () => void;
      return 1 as unknown as ReturnType<typeof setTimeout>;
    },
    () => {
      flushCb = null;
    },
  );

  // 同批混入：普通删除事件（无 addedIds）+ 无关账号/文件夹历史事件
  stage = "after";
  coalescer.push(
    parseMailDeltaEvent({ accountId: "acc-qq", removedIds: ["mail-1"] }),
  );
  coalescer.push(
    parseMailDeltaEvent({ accountId: "acc-other", historyFolders: ["sent"] }),
  );
  await act(async () => flushCb?.());

  expect(store.mails.map((m) => m.id)).toEqual(["mail-2", "mail-3"]);
  expect(store.totalCount).toBe(2);
});
