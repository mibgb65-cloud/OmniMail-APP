import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { resetDemoPeerCategoryOverrides } from "../../../data/chatDemoHelpers";
import { setCurrentLanguage } from "../../../i18n";
import { ChatViewProvider } from "../../../state/ChatViewContext";
import { ChatWorkspaceView } from "./ChatWorkspaceView";
import {
  buildRealWorldMockMails,
  REALWORLD_WORKSPACE,
} from "./chatRealWorldTestFixture";

const updateMail = vi.hoisted(() => vi.fn());
const markRead = vi.hoisted(() => vi.fn().mockResolvedValue(undefined));

const MOCK_APP = {
  viewport: "wide" as const,
  triggerSyncAll: vi.fn(),
  requestAiAction: vi.fn(),
  sendMailWithUndo: vi.fn(),
  toastStore: { pushToast: vi.fn() },
  composeStore: { openNewCompose: vi.fn(), updateDraft: vi.fn() },
  mailStore: {
    searchQuery: "",
    activeAccountId: null,
    activeFolder: "inbox" as const,
    activeLabelId: null,
    markRead,
    openMail: vi.fn(),
    permanentDelete: vi.fn(),
    updateMail,
    mails: buildRealWorldMockMails(),
  },
  workspace: {
    ...REALWORLD_WORKSPACE,
    setOverlay: vi.fn(),
    setContacts: vi.fn(),
  },
};

vi.mock("../../../state/AppContext", () => ({
  useApp: () => MOCK_APP,
}));

let root: Root;

beforeEach(() => {
  resetDemoPeerCategoryOverrides();
  updateMail.mockReset();
  MOCK_APP.mailStore.mails = buildRealWorldMockMails();
  globalThis.ResizeObserver ??= class {
    observe() {}
    unobserve() {}
    disconnect() {}
  } as unknown as typeof ResizeObserver;
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  setCurrentLanguage("zh-CN");
  window.localStorage.setItem(
    "omnimail.chat.prefs.v1",
    JSON.stringify({
      defaultViewMode: "chat",
      stripQuotesEnabled: true,
      vipPinBoost: true,
      profileSidebarOpen: true,
    }),
  );
  document.body.innerHTML = "<div id='mount'></div>";
  root = createRoot(document.getElementById("mount")!);
});

afterEach(async () => {
  await act(async () => root.unmount());
});

it("默认混排全部会话并区分静音未读角标，默认纯文本气泡并支持筛选菜单、按需图文展开与手动分类", async () => {
  await act(async () => {
    root.render(
      <ChatViewProvider>
        <ChatWorkspaceView />
      </ChatViewProvider>,
    );
  });
  await act(async () => {
    await new Promise((r) => setTimeout(r, 20));
  });

  // 1. 默认大一统混排同时呈现真人 Liam Chen 与通知订阅 NYT，且通知使用静音未读胶囊
  expect(document.body.textContent).toContain("Liam Chen");
  expect(document.body.textContent).toContain("The New York Times");
  expect(document.body.textContent).not.toContain("<!doctype");
  expect(
    document.querySelector(".chat-conv-unread-pill.is-muted"),
  ).not.toBeNull();
  expect(document.querySelector(".chat-ai-pending-card")).toBeNull();
  const plainLink =
    document.querySelector<HTMLAnchorElement>(".chat-plain-link");
  expect(plainLink?.href).toContain("https://ci.company.io/job?id=42");

  // 2. 通过右上角轻量筛选菜单切换至「仅通知与订阅」，验证 NYT 默认纯文本且隐藏外链图横幅
  const filterBtn = document.querySelector<HTMLButtonElement>(
    'button[aria-label="筛选对话列表"]',
  );
  await act(async () => {
    filterBtn!.click();
  });
  const autoItem = Array.from(
    document.querySelectorAll<HTMLButtonElement>(".chat-filter-menu-item"),
  ).find((b) => b.textContent?.includes("仅显示通知与订阅"));
  await act(async () => {
    autoItem!.click();
    await new Promise((r) => setTimeout(r, 20));
  });
  expect(
    document.querySelector(".chat-bubble-html-frame.is-primary"),
  ).toBeNull();
  expect(document.querySelector(".chat-remote-img-banner")).toBeNull();
  expect(document.querySelector(".chat-automated-footer-bar")).not.toBeNull();
  expect(document.querySelector(".chat-composer-textarea")).toBeNull();

  // 3. 右侧 8 个关联邮件话题默认仅展示 6 个，点击「展开全部 (8)」展开全部
  expect(document.querySelectorAll(".chat-ctx-topic-row").length).toBe(6);
  const moreTopicsBtn = document.querySelector<HTMLButtonElement>(
    ".chat-ctx-topics-more-btn",
  );
  expect(moreTopicsBtn?.textContent).toContain("展开全部（8）");
  await act(async () => {
    moreTopicsBtn!.click();
  });
  expect(document.querySelectorAll(".chat-ctx-topic-row").length).toBe(8);

  // 4. 点击悬浮条「图文」按需展开 HTML，再点击「显示图片」解锁外链图片
  const richBtn = document.querySelector<HTMLButtonElement>(
    'button[aria-label="富文本"]',
  );
  await act(async () => {
    richBtn!.click();
    await new Promise((r) => setTimeout(r, 15));
  });
  expect(
    document.querySelector(".chat-bubble-html-frame.is-primary"),
  ).not.toBeNull();
  const loadImgBtn = document.querySelector<HTMLButtonElement>(
    ".chat-remote-img-btn",
  );
  await act(async () => {
    loadImgBtn!.click();
    await new Promise((r) => setTimeout(r, 15));
  });
  const shadowHost = document.querySelector(
    ".chat-bubble-html-frame.is-primary > div",
  );
  const heroImg = shadowHost?.shadowRoot?.querySelector("img");
  expect(heroImg?.getAttribute("src")).toBe(
    "https://static01.nyt.com/hero.jpg",
  );

  // 5. 点击「撰写回复」按需展开底部输入框；点击「移至个人对话」自动回到全量列表
  const expandComposerBtn = Array.from(
    document.querySelectorAll<HTMLButtonElement>(".chat-auto-bar-btn"),
  ).find((b) => b.textContent?.includes("撰写回复"));
  await act(async () => {
    expandComposerBtn!.click();
  });
  expect(document.querySelector(".chat-composer-textarea")).not.toBeNull();

  const moveDirectBtn = Array.from(
    document.querySelectorAll<HTMLButtonElement>(".chat-header-btn"),
  ).find((b) => b.textContent?.includes("移至个人对话"));
  await act(async () => {
    moveDirectBtn!.click();
    await new Promise((r) => setTimeout(r, 20));
  });
  expect(document.body.textContent).toContain("The New York Times");
  expect(document.body.textContent).toContain("Liam Chen");
});
