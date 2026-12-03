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
  mergeHistoryRefreshWindow,
  planHistoryRefreshPages,
} from "../src/state/mailHistoryRefreshMerge";
import { useMailStore } from "../src/state/useMailStore";
import {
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

  // 在 loadMore 飞行中触发历史刷新：仅标 pending，不抢发请求
  refreshPhase = true;
  act(() => store.refreshAfterMailDelta([], { "acc-qq": ["inbox"] }));
  expect(api.listMessages).toHaveBeenCalledTimes(callsDuringLoadMore);

  // loadMore 完成后自动衔接执行 3 页历史刷新，列表保持 150 封且不回退游标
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

it("超 20 页深滚刷新时保留 1000 封之后的尾部条目与深尾游标，且共享分页大小常量一致", async () => {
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

  let stage: "initial" | "refresh" = "initial";
  api.listMessages.mockImplementation(async (query) => {
    const idx = query.cursor ? Number(query.cursor.replace("p", "")) : 0;
    const start = idx * MAIL_LIST_PAGE_SIZE + 1;
    if (stage === "initial") {
      const next = idx + 1 < 22 ? `p${idx + 1}` : "c22-deep";
      return makeHistoryPage(
        makeHistoryRange(start, 50),
        1200,
        next,
        true,
        1500,
      );
    }
    const items =
      idx === 0
        ? [
            makeHistoryMail(1),
            makeHistoryMail(2, "hist-top"),
            ...makeHistoryRange(3, 48),
          ]
        : makeHistoryRange(start, 50);
    return makeHistoryPage(items, 1250, `p${idx + 1}`, false, 1500);
  });

  await act(async () => root.render(<Harness />));
  for (let p = 1; p < 22; p++) {
    await act(async () => await store.loadMore(false));
  }
  expect(store.mails.length).toBe(1100);
  expect(store.nextCursor).toBe("c22-deep");
  expect(store.hasRemoteMore).toBe(true);

  stage = "refresh";
  const callsBeforeRefresh = api.listMessages.mock.calls.length;
  await act(async () =>
    store.refreshAfterMailDelta([], { "acc-qq": ["inbox"] }),
  );

  expect(api.listMessages.mock.calls.length - callsBeforeRefresh).toBe(20);
  expect(store.mails.length).toBe(1100);
  expect(store.mails.some((m) => m.id === "hist-top")).toBe(true);
  expect(store.mails[store.mails.length - 1].id).toBe("mail-1100");
  expect(store.nextCursor).toBe("c22-deep");
  expect(store.hasRemoteMore).toBe(true);
  expect(store.totalCount).toBe(1250);

  // 若本地已无后续游标（preserveTail=false），不拼接旧尾部
  const truncated = mergeHistoryRefreshWindow(
    makeHistoryRange(1, 1100),
    makeHistoryRange(1, 300),
    false,
  );
  expect(truncated.preservedTail).toBe(false);
  expect(truncated.items.length).toBe(300);
});
