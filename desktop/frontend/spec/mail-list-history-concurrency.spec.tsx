import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import type { MailSearchQuery } from "../src/services/backendClient";
import {
  buildBackendSearchQuery,
  EMPTY_ADV_SEARCH,
  MAIL_LIST_PAGE_SIZE,
} from "../src/state/mailFilter";
import {
  MAX_HISTORY_REFRESH_PAGES,
  planHistoryRefreshPages,
} from "../src/state/mailHistoryRefreshMerge";
import { useMailStore } from "../src/state/useMailStore";
import {
  makeHistoryMail,
  makeHistoryPage,
  makeHistoryRange,
  sliceKeysetPage,
  type MailListPage,
} from "./mailListHistoryFixtures";

const api = vi.hoisted(() => ({
  getScopedCounts: vi.fn(async () => ({ folders: { inbox: 10 }, labels: {} })),
  listLabels: vi.fn(async () => []),
  listMessages: vi.fn<(q: MailSearchQuery) => Promise<MailListPage>>(),
  matchMailIds: vi.fn(async (_q: MailSearchQuery, ids: string[]) => ids),
  loadOlderMessages: vi.fn(async () => ({
    fetchedCount: 0,
    hasRemoteMore: false,
    remoteTotal: 0,
  })),
}));

vi.mock("../src/services/backendClient", () => ({
  mailApi: {
    getScopedCounts: api.getScopedCounts,
    listLabels: api.listLabels,
    listMessages: api.listMessages,
    matchMailIds: api.matchMailIds,
    loadOlderMessages: api.loadOlderMessages,
    allowRemoteImages: vi.fn(async () => ""),
    getThreadDetail: vi.fn(async () => null),
    markRead: vi.fn(async () => undefined),
  },
  parseBackendError: (err: unknown) => ({
    message: err instanceof Error ? err.message : String(err),
  }),
}));
vi.mock("../src/state/storageHelpers", () => ({ isWailsDesktop: () => true }));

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

it("loadMore 并发进行中收到历史刷新通知时延后衔接，按新深度刷新且不回退刚加载页", async () => {
  let resolvePage3!: (page: MailListPage) => void;
  let refreshPhase = false;

  api.listMessages.mockImplementation(async (q) => {
    if (!refreshPhase) {
      if (!q.cursor)
        return makeHistoryPage(makeHistoryRange(1, 50), 200, "c1", true, 240);
      if (q.cursor === "c1")
        return makeHistoryPage(makeHistoryRange(51, 50), 200, "c2", true, 240);
      if (q.cursor === "c2") {
        return new Promise<MailListPage>((r) => (resolvePage3 = r));
      }
    }
    if (!q.cursor) {
      const p1 = [
        makeHistoryMail(1),
        makeHistoryMail(2, "hist-new"),
        ...makeHistoryRange(3, 48),
      ];
      return makeHistoryPage(p1, 220, "r1", true, 240);
    }
    if (q.cursor === "r1")
      return makeHistoryPage(makeHistoryRange(51, 50), 220, "r2", true, 240);
    return makeHistoryPage(makeHistoryRange(101, 50), 220, "r3", true, 240);
  });

  await act(async () => root.render(<Harness />));
  await act(async () => await store.loadMore(false));
  expect(store.mails.length).toBe(100);

  let loadPage3Promise!: Promise<void>;
  act(() => {
    loadPage3Promise = store.loadMore(false);
  });
  const callsDuringLoadMore = api.listMessages.mock.calls.length;

  refreshPhase = true;
  act(() => store.refreshAfterMailDelta([], { "acc-qq": ["inbox"] }));
  expect(api.listMessages).toHaveBeenCalledTimes(callsDuringLoadMore);

  await act(async () => {
    resolvePage3(
      makeHistoryPage(makeHistoryRange(101, 50), 200, "c3", true, 240),
    );
    await loadPage3Promise;
  });

  expect(store.mails.length).toBe(150);
  expect(store.mails.some((m) => m.id === "hist-new")).toBe(true);
  expect(store.totalCount).toBe(220);
  expect(store.nextCursor).toBe("r3");
  expect(store.hasMore).toBe(true);
});

it("1100 封深尾在第 1000 封后插入 30 封新历史：不跨过新信、不假报已显示全部且续滚全量不漏", async () => {
  const q = buildBackendSearchQuery({
    activeFolder: "inbox",
    activeAccountId: null,
    activeLabelId: null,
    filterTab: "all",
    searchQuery: "",
    advSearch: EMPTY_ADV_SEARCH,
  });
  expect(q.limit).toBe(MAIL_LIST_PAGE_SIZE);
  expect(planHistoryRefreshPages(1100)).toEqual({
    targetPages: MAX_HISTORY_REFRESH_PAGES,
    exceededCap: true,
  });

  // 初始 1,100 封有序表（时间戳每隔 1000ms 递减）
  let db = makeHistoryRange(1, 1100);
  api.listMessages.mockImplementation(async (query) =>
    sliceKeysetPage(db, query.cursor, query.limit ?? MAIL_LIST_PAGE_SIZE),
  );

  await act(async () => root.render(<Harness />));
  for (let p = 1; p < 22; p++) {
    await act(async () => await store.loadMore(false));
  }
  expect(store.mails.length).toBe(1100);
  expect(store.hasMore).toBe(false);
  expect(store.nextCursor).toBe("");

  // 在第 1,000 封与第 1,001 封之间插入 30 封新回填邮件（总计 1,130 封）
  const boundaryTs = db[999].receivedAtUnixMs;
  const inserted = Array.from({ length: 30 }, (_, i) => ({
    ...makeHistoryMail(1000, `gap-new-${i + 1}`),
    receivedAtUnixMs: boundaryTs - (i + 1) * 10,
  }));
  db = [...db.slice(0, 1000), ...inserted, ...db.slice(1000)];

  const callsBeforeRefresh = api.listMessages.mock.calls.length;
  await act(async () =>
    store.refreshAfterMailDelta([], { "acc-qq": ["inbox"] }),
  );

  // 触及 20 页上限时停在连续已核实的第 1,000 封，暴露真实 nextCursor (hasMore=true)，绝不假报已显示全部
  expect(api.listMessages.mock.calls.length - callsBeforeRefresh).toBe(20);
  expect(store.mails.length).toBe(1000);
  expect(store.totalCount).toBe(1130);
  expect(store.hasMore).toBe(true);
  expect(store.nextCursor).toBe(`${boundaryTs}:mail-1000`);

  // 继续滚动 loadMore 3 页，从第 20 页真实游标无缝补齐全部 130 封（30 封新信 + 原 100 封旧尾），1 封不漏
  await act(async () => await store.loadMore(false));
  await act(async () => await store.loadMore(false));
  await act(async () => await store.loadMore(false));

  expect(store.mails.length).toBe(1130);
  expect(store.hasMore).toBe(false);
  const idSet = new Set(store.mails.map((m) => m.id));
  expect(idSet.size).toBe(1130);
  for (let i = 1; i <= 30; i++) {
    expect(idSet.has(`gap-new-${i}`)).toBe(true);
  }
  expect(idSet.has("mail-1100")).toBe(true);
});
