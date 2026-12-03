import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { INITIAL_MAILS } from "../src/data/mails";
import type { mailApi, MailSearchQuery } from "../src/services/backendClient";

type MailListPage = Awaited<ReturnType<typeof mailApi.listMessages>>;
import { useMailStore } from "../src/state/useMailStore";
import type { MailItem } from "../src/types/mail";

const api = vi.hoisted(() => ({
  getScopedCounts: vi.fn(async () => ({ folders: { inbox: 12 }, labels: {} })),
  listLabels: vi.fn(async () => []),
  listMessages: vi.fn<(q: MailSearchQuery) => Promise<MailListPage>>(),
  matchMailIds: vi.fn(async (_q: MailSearchQuery, ids: string[]) => ids),
  loadOlderMessages: vi.fn(async () => ({
    fetchedCount: 10,
    hasRemoteMore: true,
    remoteTotal: 240,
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

function makeMail(index: number, idOverride?: string): MailItem {
  const base = INITIAL_MAILS[0];
  return {
    ...base,
    id: idOverride ?? `mail-${index}`,
    accountId: "acc-qq",
    folder: "inbox",
    subject: `Mail ${index}`,
    receivedAtUnixMs: 1_700_000_000_000 - index * 1000,
    unread: index % 2 === 0,
  };
}

function makeRange(start: number, count: number): MailItem[] {
  return Array.from({ length: count }, (_, i) => makeMail(start + i));
}

function makePage(
  items: MailItem[],
  totalCount: number,
  nextCursor: string,
  hasRemoteMore: boolean,
  remoteTotalCount: number,
): MailListPage {
  return { items, totalCount, nextCursor, hasRemoteMore, remoteTotalCount };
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

it("触底显示 120 封时收到 inbox 历史变更静默刷新 3 页并保留选中项与滚动位", async () => {
  let stage: "before" | "after" = "before";
  api.listMessages.mockImplementation(async (q) => {
    if (stage === "before") {
      if (!q.cursor) return makePage(makeRange(1, 50), 120, "c1", false, 120);
      if (q.cursor === "c1")
        return makePage(makeRange(51, 50), 120, "c2", false, 120);
      return makePage(makeRange(101, 20), 120, "", false, 120);
    }
    if (!q.cursor) {
      const first = [
        makeMail(1),
        makeMail(2, "hist-mid-1"),
        ...makeRange(3, 48),
      ];
      return makePage(first, 160, "c1-new", true, 240);
    }
    if (q.cursor === "c1-new") {
      return makePage(makeRange(51, 50), 160, "c2-new", true, 240);
    }
    return makePage(makeRange(101, 50), 160, "c3-new", true, 240);
  });

  await act(async () => root.render(<Harness />));
  await act(async () => await store.loadMore(false));
  await act(async () => await store.loadMore(false));
  expect(store.mails.length).toBe(120);
  expect(store.hasMore).toBe(false);
  expect(store.hasRemoteMore).toBe(false);

  act(() => {
    store.openMail("mail-80");
    store.listScroll.onScrollPosition(2400);
  });
  expect(store.selectedMail?.id).toBe("mail-80");
  expect(store.listScroll.showPill).toBe(true);

  stage = "after";
  await act(async () => {
    store.refreshAfterMailDelta([], { "acc-qq": ["inbox"] });
  });

  expect(store.mails.length).toBe(150);
  expect(store.mails.some((m) => m.id === "hist-mid-1")).toBe(true);
  expect(store.totalCount).toBe(160);
  expect(store.hasMore).toBe(true);
  expect(store.hasRemoteMore).toBe(true);
  expect(store.selectedMail?.id).toBe("mail-80");
  expect(store.listScroll.newCount).toBe(0);
  expect(store.listScroll.showPill).toBe(true);

  // 同批到达实时 addedIds + historyFolders 时保留实时新信胶囊追踪
  await act(async () => {
    store.refreshAfterMailDelta(["rt-1"], { "acc-qq": ["inbox"] });
  });
  expect(api.matchMailIds).toHaveBeenCalledTimes(1);
  expect(store.listScroll.newCount).toBe(1);
});

it("无关账号或文件夹不触发重查、未读视图保持冻结、错误可重试且以最新分页 hasRemoteMore 为准", async () => {
  api.listMessages.mockResolvedValue(
    makePage(makeRange(1, 20), 20, "", false, 20),
  );
  await act(async () => root.render(<Harness />));
  act(() => store.selectAccount("acc-qq"));
  await act(async () => Promise.resolve());

  const callsBefore = api.listMessages.mock.calls.length;
  await act(async () => {
    store.refreshAfterMailDelta([], {
      "acc-other": ["inbox"],
      "acc-qq": ["sent"],
    });
  });
  expect(api.listMessages).toHaveBeenCalledTimes(callsBefore);

  // 触底历史刷新失败保留列表，点击重试可恢复
  api.listMessages.mockRejectedValueOnce(new Error("SQLITE_BUSY"));
  await act(async () => {
    store.refreshAfterMailDelta([], { "acc-qq": ["inbox"] });
  });
  expect(store.mails.length).toBe(20);
  expect(store.loadMoreError).toContain("SQLITE_BUSY");

  api.listMessages.mockResolvedValueOnce(
    makePage(makeRange(1, 25), 25, "", true, 240),
  );
  await act(async () => await store.loadMore(true));
  expect(store.loadMoreError).toBe("");
  expect(store.mails.length).toBe(25);
  expect(store.hasRemoteMore).toBe(true);

  // loadOlderMessages 返回过时 hasRemoteMore=true 时，以紧随的 listMessages=false 为准
  api.loadOlderMessages.mockResolvedValueOnce({
    fetchedCount: 5,
    hasRemoteMore: true,
    remoteTotal: 240,
  });
  api.listMessages.mockResolvedValueOnce(
    makePage(makeRange(26, 5), 30, "", false, 30),
  );
  await act(async () => await store.loadMore(true));
  expect(store.hasRemoteMore).toBe(false);

  // 未读视图收到历史变更保持冻结不重查列表
  await act(async () => store.setFilterTab("unread"));
  const unreadCalls = api.listMessages.mock.calls.length;
  await act(async () => {
    store.refreshAfterMailDelta([], { "acc-qq": ["inbox"] });
  });
  expect(api.listMessages).toHaveBeenCalledTimes(unreadCalls);
});
