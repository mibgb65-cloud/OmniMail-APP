import { act, useMemo } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { ChatBubbleCard } from "../src/components/mail/chat/ChatBubbleCard";
import { INITIAL_ACCOUNTS } from "../src/data/accounts";
import { setCurrentLanguage } from "../src/i18n";
import { useChatRichControls } from "../src/state/useChatRichControls";
import type { useMailStore } from "../src/state/useMailStore";
import type { ChatBubble } from "../src/types/chat";
import { makeChatBubble } from "./chatPerfFixtures";

const api = vi.hoisted(() => ({
  getBubbleHtml: vi.fn(),
}));

let chatMock: Record<string, unknown> = {};

vi.mock("../src/services/backendClient", () => ({
  chatApi: { getBubbleHtml: api.getBubbleHtml, setPeerCategory: vi.fn() },
  mailApi: { allowRemoteImages: vi.fn(async () => "") },
  parseBackendError: (err: unknown) => ({ message: String(err), code: "" }),
}));
vi.mock("../src/state/storageHelpers", () => ({ isWailsDesktop: () => true }));
vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({
    workspace: {
      accounts: [INITIAL_ACCOUNTS[0]],
      settings: { theme: "light", darkHtmlMode: "adaptive" },
      setScreen: vi.fn(),
      setCompactView: vi.fn(),
    },
    mailStore: { openMail: vi.fn(), mails: [] },
    composeStore: { openNewCompose: vi.fn(), updateDraft: vi.fn() },
  }),
}));
vi.mock("../src/state/ChatViewContext", () => ({
  useChatView: () => chatMock,
}));
vi.mock("../src/components/mail/reader/SafeMailHtmlView", () => ({
  SafeMailHtmlView: ({ html }: { html: string }) => (
    <div data-testid="safe-html">{html}</div>
  ),
}));

const lazyBubble = makeChatBubble("m-img", 500, {
  hasBodyHtml: true,
  bodyHtml: "",
  preferRichHtml: false,
});

function RemotePolicyHarness({
  blockRemote,
  bubbles = [lazyBubble],
}: {
  blockRemote: boolean;
  bubbles?: ChatBubble[];
}) {
  const activeMailIds = useMemo(
    () => new Set(bubbles.map((b) => b.id)),
    [bubbles],
  );
  const rich = useChatRichControls({
    profileId: "prof-1",
    blockRemoteImages: blockRemote,
    activeMailIds,
    activeTab: "direct",
    setActiveTab: vi.fn(),
    setSelectedPeerKey: vi.fn(),
    mailStore: { mails: [] } as unknown as ReturnType<typeof useMailStore>,
    toastStore: { pushToast: vi.fn() } as never,
    reloadAllChat: vi.fn(async () => undefined),
  });
  chatMock = {
    ...rich,
    expandedQuoteIds: {},
    replyAnchorMailId: "",
    newTopicMode: false,
    stripQuotesEnabled: true,
    bubbleTranslations: {},
    setViewMode: vi.fn(),
    quoteReplyBubble: vi.fn(),
    toggleBubbleTranslation: vi.fn(),
    toggleExpandedQuote: vi.fn(),
  };
  return (
    <>
      {bubbles.map((b) => (
        <ChatBubbleCard key={b.id} bubble={b} isGroup={false} />
      ))}
    </>
  );
}

let root: Root;

beforeEach(() => {
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  setCurrentLanguage("zh-CN");
  vi.clearAllMocks();
  root = createRoot(document.body.appendChild(document.createElement("div")));
});

afterEach(() => {
  act(() => {
    root.unmount();
    document.body.replaceChildren();
  });
});

it("切换 blockRemoteImages 立即失效旧 lazyHtml 缓存并按新隐私策略重新拉取", async () => {
  api.getBubbleHtml
    .mockResolvedValueOnce({
      mailId: "m-img",
      bodyHtml: '<img src="https://cdn.test/a.png">',
      hasRemoteImages: true,
      remoteImagesAllowed: false,
    })
    .mockResolvedValueOnce({
      mailId: "m-img",
      bodyHtml: '<img data-omnimail-blocked-src="https://cdn.test/a.png">',
      hasRemoteImages: true,
      remoteImagesAllowed: false,
    });

  await act(async () =>
    root.render(<RemotePolicyHarness blockRemote={false} />),
  );
  const richBtn = [...document.querySelectorAll("button")].find(
    (b) =>
      b.getAttribute("aria-label") === "富文本" || b.textContent === "富文本",
  );
  await act(async () => richBtn?.click());
  expect(api.getBubbleHtml).toHaveBeenCalledTimes(1);
  expect(document.querySelector('[data-testid="safe-html"]')?.textContent).toBe(
    '<img src="https://cdn.test/a.png">',
  );

  // 开启阻止远程图片：旧缓存立即清空，气泡按新策略自动重拉
  await act(async () =>
    root.render(<RemotePolicyHarness blockRemote={true} />),
  );
  expect(api.getBubbleHtml).toHaveBeenCalledTimes(2);
  expect(document.querySelector('[data-testid="safe-html"]')?.textContent).toBe(
    '<img data-omnimail-blocked-src="https://cdn.test/a.png">',
  );
});

it("同时挂载 155 个默认富排版气泡时精确拉取 155 次且绝无缓存淘汰重拉死循环", async () => {
  api.getBubbleHtml.mockImplementation(async (mailId: string) => ({
    mailId,
    bodyHtml: `<p>html-${mailId}</p>`,
    hasRemoteImages: false,
    remoteImagesAllowed: false,
  }));
  const bubbles = Array.from({ length: 155 }, (_, i) =>
    makeChatBubble(`rich-${i + 1}`, 1000 + i, {
      hasBodyHtml: true,
      bodyHtml: "",
      preferRichHtml: true,
    }),
  );

  await act(async () =>
    root.render(<RemotePolicyHarness blockRemote={true} bubbles={bubbles} />),
  );
  await act(async () => {
    await Promise.resolve();
    await Promise.resolve();
  });

  expect(api.getBubbleHtml).toHaveBeenCalledTimes(155);
  expect(document.querySelectorAll('[data-testid="safe-html"]')).toHaveLength(
    155,
  );
});
