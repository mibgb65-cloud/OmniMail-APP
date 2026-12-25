import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { ChatBubbleCard } from "../src/components/mail/chat/ChatBubbleCard";
import { INITIAL_ACCOUNTS } from "../src/data/accounts";
import { setCurrentLanguage } from "../src/i18n";
import { useChatRichControls } from "../src/state/useChatRichControls";
import { useMailStore } from "../src/state/useMailStore";
import { makeChatBubble } from "./chatPerfFixtures";

const api = vi.hoisted(() => ({
  getBubbleHtml: vi.fn(),
  getScopedCounts: vi.fn(async () => ({ folders: { inbox: 2 }, labels: {} })),
  listLabels: vi.fn(async () => []),
  listMessages: vi.fn(async () => ({
    items: [],
    totalCount: 0,
    nextCursor: "",
    hasRemoteMore: false,
    remoteTotalCount: 0,
  })),
}));

const appMock = vi.hoisted(() => ({
  openMail: vi.fn(),
  setViewMode: vi.fn(),
  pushToast: vi.fn(),
}));

let activeChatMock: Record<string, unknown> = {};

vi.mock("../src/services/backendClient", () => ({
  chatApi: { getBubbleHtml: api.getBubbleHtml, setPeerCategory: vi.fn() },
  mailApi: {
    getScopedCounts: api.getScopedCounts,
    listLabels: api.listLabels,
    listMessages: api.listMessages,
    allowRemoteImages: vi.fn(async () => ""),
  },
  parseBackendError: (err: unknown) => ({ message: String(err) }),
}));
vi.mock("../src/state/storageHelpers", () => ({ isWailsDesktop: () => true }));
vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({
    workspace: {
      accounts: [INITIAL_ACCOUNTS[0]],
      settings: { theme: "light", darkHtmlMode: "adaptive" },
      setOverlay: vi.fn(),
    },
    mailStore: { openMail: appMock.openMail },
    composeStore: { openNewCompose: vi.fn() },
  }),
}));
vi.mock("../src/state/ChatViewContext", () => ({
  useChatView: () => activeChatMock,
}));
vi.mock("../src/components/mail/reader/SafeMailHtmlView", () => ({
  SafeMailHtmlView: ({ html }: { html: string }) => (
    <div data-testid="safe-html">{html}</div>
  ),
}));

const lazyBubble = makeChatBubble("mail-lazy-1", 500, {
  hasBodyHtml: true,
  bodyHtml: "",
  preferRichHtml: false,
});

function LazyBubbleHarness() {
  const rich = useChatRichControls({
    profileId: "prof-1",
    activeTab: "all",
    setActiveTab: vi.fn(),
    setSelectedPeerKey: vi.fn(),
    mailStore: {} as ReturnType<typeof useMailStore>,
    toastStore: { pushToast: appMock.pushToast } as never,
    reloadAllChat: vi.fn(async () => undefined),
  });
  activeChatMock = {
    ...rich,
    expandedQuoteIds: {},
    replyAnchorMailId: "",
    newTopicMode: false,
    stripQuotesEnabled: true,
    bubbleTranslations: {},
    setViewMode: appMock.setViewMode,
    quoteReplyBubble: vi.fn(),
    toggleBubbleTranslation: vi.fn(),
    toggleExpandedQuote: vi.fn(),
  };
  return <ChatBubbleCard bubble={lazyBubble} isGroup={false} />;
}

let latestMailStore: ReturnType<typeof useMailStore>;
function MailStoreHarness({ listActive }: { listActive: boolean }) {
  latestMailStore = useMailStore(true, listActive);
  return <output>{String(listActive)}</output>;
}

let root: Root;

beforeEach(() => {
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  setCurrentLanguage("zh-CN");
  vi.clearAllMocks();
  api.getBubbleHtml.mockResolvedValue({
    mailId: "mail-lazy-1",
    bodyHtml: "<p>Lazy Rich Content</p>",
    hasRemoteImages: false,
    remoteImagesAllowed: false,
  });
  root = createRoot(document.body.appendChild(document.createElement("div")));
});

afterEach(() => {
  act(() => {
    root.unmount();
    document.body.replaceChildren();
  });
});

it("气泡 hasBodyHtml=true 且 bodyHtml 为空时保持无底栏纯文本并支持悬浮按需拉取 HTML 与命中缓存", async () => {
  await act(async () => root.render(<LazyBubbleHarness />));
  expect(document.querySelector(".chat-bubble-in-footer")).toBeNull();
  expect(document.querySelector(".chat-bubble-hover-bar")).not.toBeNull();
  expect(api.getBubbleHtml).toHaveBeenCalledTimes(0);

  const findBtn = (label: string) =>
    [...document.querySelectorAll("button")].find(
      (btn) =>
        btn.getAttribute("aria-label") === label ||
        btn.textContent?.trim() === label,
    );

  // 首次点击「富文本」触发 GetChatBubbleHTML 并渲染 SafeMailHtmlView
  await act(async () => findBtn("富文本")?.click());
  expect(api.getBubbleHtml).toHaveBeenCalledTimes(1);
  expect(api.getBubbleHtml).toHaveBeenCalledWith("mail-lazy-1", "");
  expect(document.querySelector('[data-testid="safe-html"]')?.textContent).toBe(
    "<p>Lazy Rich Content</p>",
  );

  // 切回纯文本后再次切回富文本，命中本地缓存不再重复拉取
  await act(async () => findBtn("纯文本")?.click());
  await act(async () => findBtn("富文本")?.click());
  expect(api.getBubbleHtml).toHaveBeenCalledTimes(1);
  expect(document.querySelector('[data-testid="safe-html"]')?.textContent).toBe(
    "<p>Lazy Rich Content</p>",
  );
});

it("对话模式下挂起普通列表 ListMessages（仍刷计数），切回列表时自动补刷一次", async () => {
  await act(async () => root.render(<MailStoreHarness listActive={false} />));
  expect(api.listMessages).toHaveBeenCalledTimes(0);
  const initialCountsCalls = api.getScopedCounts.mock.calls.length;
  expect(initialCountsCalls).toBeGreaterThanOrEqual(1);

  // 对话模式下收到 MailDelta：只刷侧栏计数，不触发普通列表 ListMessages
  await act(async () => latestMailStore.refreshAfterMailDelta(["new-mail-1"]));
  expect(api.listMessages).toHaveBeenCalledTimes(0);
  expect(api.getScopedCounts.mock.calls.length).toBeGreaterThan(
    initialCountsCalls,
  );

  // 切回普通收件箱视图后，自动补发一次 ListMessages
  await act(async () => root.render(<MailStoreHarness listActive={true} />));
  expect(api.listMessages).toHaveBeenCalledTimes(1);
});
