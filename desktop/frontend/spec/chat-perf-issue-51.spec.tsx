import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { INITIAL_ACCOUNTS } from "../src/data/accounts";
import { useChatStreamScroll } from "../src/components/mail/chat/useChatStreamScroll";
import { useChatViewData } from "../src/state/useChatViewData";
import type { EmailAccount } from "../src/types/account";
import {
  makeChatBubble,
  makeChatDetail,
  makeChatListPayload,
} from "./chatPerfFixtures";

const api = vi.hoisted(() => ({
  listConversations: vi.fn(),
  getConversationDetail: vi.fn(),
  getConversationPage: vi.fn(),
  markConversationRead: vi.fn(async () => []),
}));

vi.mock("../src/services/backendClient", () => ({ chatApi: api }));
vi.mock("../src/state/storageHelpers", () => ({ isWailsDesktop: () => true }));

let latestData: ReturnType<typeof useChatViewData>;
let latestScroll: ReturnType<typeof useChatStreamScroll>;

function Harness({
  accounts,
  mailDeltaTick,
}: {
  accounts: EmailAccount[];
  mailDeltaTick: number;
}) {
  const data = useChatViewData({
    enabled: true,
    activeTab: "direct",
    vipPinBoost: true,
    searchQuery: "",
    activeAccountId: null,
    activeFolder: "inbox",
    activeLabelId: null,
    mails: [],
    contacts: [],
    accounts,
    mailDeltaTick,
    markMailRead: vi.fn(),
  });
  const scroll = useChatStreamScroll({
    peerKey: data.detail?.conversation.peerKey ?? "",
    messages: data.detail?.messages ?? [],
    hasMoreOlder: data.hasMoreOlder,
    loadingOlder: data.loadingOlder,
    onLoadOlder: data.loadOlderMessages,
  });
  latestData = data;
  latestScroll = scroll;
  return <div ref={scroll.scrollRef} data-testid="scroller" />;
}

let root: Root;

beforeEach(() => {
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  vi.clearAllMocks();
  api.listConversations.mockResolvedValue(makeChatListPayload());
  api.getConversationDetail.mockResolvedValue(
    makeChatDetail([makeChatBubble("m3", 300), makeChatBubble("m4", 400)], {
      hasMoreOlder: true,
      nextBeforeCursor: "cur-1",
      totalMessageCount: 4,
    }),
  );
  api.getConversationPage.mockResolvedValue({
    messages: [makeChatBubble("m1", 100), makeChatBubble("m2", 200)],
    hasMoreOlder: false,
    nextBeforeCursor: "",
    totalMessageCount: 4,
  });
  root = createRoot(document.body.appendChild(document.createElement("div")));
});

afterEach(() => {
  act(() => {
    root.unmount();
    document.body.replaceChildren();
  });
});

it("桌面模式下 accounts 连续跳变不触发对话重查，仅有效 MailDelta 才刷新", async () => {
  const baseAcc = INITIAL_ACCOUNTS[0];
  await act(async () =>
    root.render(<Harness accounts={[baseAcc]} mailDeltaTick={0} />),
  );
  expect(api.listConversations).toHaveBeenCalledTimes(1);
  expect(api.getConversationDetail).toHaveBeenCalledTimes(1);

  for (let i = 1; i <= 5; i++) {
    await act(async () =>
      root.render(
        <Harness
          accounts={[{ ...baseAcc, unreadCount: i, status: "syncing" }]}
          mailDeltaTick={0}
        />,
      ),
    );
  }
  expect(api.listConversations).toHaveBeenCalledTimes(1);
  expect(api.getConversationDetail).toHaveBeenCalledTimes(1);

  await act(async () =>
    root.render(<Harness accounts={[baseAcc]} mailDeltaTick={1} />),
  );
  expect(api.listConversations).toHaveBeenCalledTimes(2);
  expect(api.getConversationDetail).toHaveBeenCalledTimes(2);
});

it("向上分页前置插入并保持滚动锚点，随后增量刷新保留已加载历史页", async () => {
  await act(async () =>
    root.render(<Harness accounts={[INITIAL_ACCOUNTS[0]]} mailDeltaTick={0} />),
  );
  expect(latestData.detail?.messages.map((m) => m.id)).toEqual(["m3", "m4"]);

  const el = document.querySelector<HTMLDivElement>(
    '[data-testid="scroller"]',
  )!;
  let fakeHeight = 600;
  Object.defineProperty(el, "scrollHeight", { get: () => fakeHeight });
  Object.defineProperty(el, "clientHeight", { get: () => 300 });
  el.scrollTop = 10;

  await act(async () => {
    latestScroll.triggerLoadOlder();
    fakeHeight = 1000;
    await Promise.resolve();
  });
  expect(latestData.detail?.messages.map((m) => m.id)).toEqual([
    "m1",
    "m2",
    "m3",
    "m4",
  ]);
  expect(latestData.hasMoreOlder).toBe(false);
  // 锚点保持在 10 + (1000 - 600) = 410，而非跳回底部 1000
  expect(el.scrollTop).toBe(410);

  // 增量刷新返回含新消息 m5 的最新页，旧页 m1/m2 不得被冲掉
  api.getConversationDetail.mockResolvedValueOnce(
    makeChatDetail(
      [
        makeChatBubble("m3", 300),
        makeChatBubble("m4", 400),
        makeChatBubble("m5", 500),
      ],
      { hasMoreOlder: true, nextBeforeCursor: "cur-2", totalMessageCount: 5 },
    ),
  );
  await act(async () => latestData.reloadAllChat());
  expect(latestData.detail?.messages.map((m) => m.id)).toEqual([
    "m1",
    "m2",
    "m3",
    "m4",
    "m5",
  ]);
});
