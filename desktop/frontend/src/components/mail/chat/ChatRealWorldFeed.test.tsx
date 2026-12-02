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

it("隔离电子报至通知订阅、拦截URL误判、默认富媒体渲染并支持一键显示外链图片、紧凑底栏与话题折叠", async () => {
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

  // 1. 真人对话仅保留 Liam Chen，URL 问号与 Need help? 不误触发 AI 待拍板卡片，链接可点击
  expect(document.body.textContent).toContain("Liam Chen");
  expect(document.querySelector(".chat-ai-pending-card")).toBeNull();
  const plainLink =
    document.querySelector<HTMLAnchorElement>(".chat-plain-link");
  expect(plainLink?.href).toContain("https://ci.company.io/job?id=42");

  // 2. 切换到「通知订阅」，验证 <!doctype html> 已净化，且 NYT 默认开启图文富媒体、紧凑底栏与话题折叠
  const autoTab = Array.from(document.querySelectorAll("button")).find((b) =>
    b.textContent?.includes("通知订阅"),
  );
  await act(async () => {
    autoTab!.click();
    await new Promise((r) => setTimeout(r, 20));
  });
  expect(document.body.textContent).not.toContain("<!doctype");
  expect(
    document.querySelector(".chat-bubble-html-frame.is-primary"),
  ).not.toBeNull();
  expect(document.querySelector(".chat-automated-footer-bar")).not.toBeNull();
  expect(document.querySelector(".chat-composer-textarea")).toBeNull();

  // 3. 右侧 8 个关联邮件话题默认仅展示 6 个，点击「展开全部 (8)」展开全部
  expect(document.querySelectorAll(".chat-ctx-topic-row").length).toBe(6);
  const moreTopicsBtn = document.querySelector<HTMLButtonElement>(
    ".chat-ctx-topics-more-btn",
  );
  expect(moreTopicsBtn?.textContent).toContain("展开全部 (8)");
  await act(async () => {
    moreTopicsBtn!.click();
  });
  expect(document.querySelectorAll(".chat-ctx-topic-row").length).toBe(8);

  // 4. 点击「显示图片」原地解锁 Shadow DOM 外链图片并隐藏拦截横幅
  const loadImgBtn = document.querySelector<HTMLButtonElement>(
    ".chat-remote-img-btn",
  );
  expect(loadImgBtn).not.toBeNull();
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

  // 5. 点击「撰写回复」按需展开底部输入框；点击「移入真人」手动调整会话分类
  const expandComposerBtn = Array.from(
    document.querySelectorAll<HTMLButtonElement>(".chat-auto-bar-btn"),
  ).find((b) => b.textContent?.includes("撰写回复"));
  await act(async () => {
    expandComposerBtn!.click();
  });
  expect(document.querySelector(".chat-composer-textarea")).not.toBeNull();

  const moveDirectBtn = Array.from(
    document.querySelectorAll<HTMLButtonElement>(".chat-header-btn"),
  ).find((b) => b.textContent?.includes("移入真人"));
  await act(async () => {
    moveDirectBtn!.click();
    await new Promise((r) => setTimeout(r, 20));
  });
  expect(document.body.textContent).toContain("The New York Times");
});
