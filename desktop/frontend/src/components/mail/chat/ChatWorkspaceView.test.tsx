import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { INITIAL_SETTINGS } from "../../../data/settingsDefaults";
import { setCurrentLanguage } from "../../../i18n";
import { ChatViewProvider } from "../../../state/ChatViewContext";
import { ChatWorkspaceView } from "./ChatWorkspaceView";

const sendMailWithUndo = vi.hoisted(() => vi.fn());
const markRead = vi.hoisted(() => vi.fn().mockResolvedValue(undefined));

const MOCK_APP = {
  viewport: "wide" as const,
  triggerSyncAll: vi.fn(),
  requestAiAction: vi.fn(),
  sendMailWithUndo,
  toastStore: { pushToast: vi.fn() },
  composeStore: { openNewCompose: vi.fn(), updateDraft: vi.fn() },
  mailStore: {
    searchQuery: "",
    activeAccountId: null,
    activeFolder: "inbox" as const,
    activeLabelId: null,
    markRead,
    openMail: vi.fn(),
    mails: [
      {
        id: "mail-chat-1",
        threadId: "thr-chat-1",
        accountId: "acc-1",
        accountTag: "工作",
        provider: "gmail" as const,
        folder: "inbox" as const,
        senderName: "Zhe Alias",
        senderEmail: "zhe.lin@gmail.com",
        avatarText: "林",
        avatarTone: "blue" as const,
        recipients: "我 <me@gmail.com>",
        subject: "Re: 架构升级方案",
        snippet: "请确认灰度节奏",
        timeText: "10:42",
        fullTimeText: "2026-12-01 10:42",
        receivedAtUnixMs: 1700000000000,
        unread: true,
        starred: false,
        labels: [],
        attachments: [
          {
            id: "att-1",
            name: "架构升级方案.pdf",
            sizeText: "2.4 MB",
            ext: "pdf",
            kind: "pdf" as const,
          },
        ],
        messages: [
          {
            id: "mail-chat-1",
            senderName: "Zhe Alias",
            senderEmail: "zhe.lin@gmail.com",
            recipients: "我 <me@gmail.com>",
            timeText: "10:42",
            bodyParagraphs: [
              "周五前确认：",
              "1. 是否在本周开启 20% 灰度放量？",
              "> 旧引用内容",
            ],
            bodyHtml: "<p>Rich HTML Content</p>",
          },
        ],
      },
    ],
  },
  workspace: {
    screen: "mail" as const,
    syncLabel: "",
    settings: { ...INITIAL_SETTINGS, defaultSendAccountId: "acc-1" },
    accounts: [
      {
        id: "acc-1",
        name: "Work",
        shortTag: "工作",
        email: "me@gmail.com",
        provider: "gmail" as const,
        providerLabel: "Gmail",
        status: "connected" as const,
      },
    ],
    contacts: [
      {
        id: "ct-lin",
        name: "林哲",
        email: "linzhe@outlook.com",
        alternateEmails: ["zhe.lin@gmail.com"],
        avatarText: "林",
        avatarTone: "blue" as const,
        company: "Acme Cloud",
        title: "架构师",
        sourceAccountId: "acc-1",
        sourceTag: "工作",
        groups: ["核心组"],
        vip: true,
        blocked: false,
        mailCount: 8,
        lastContactText: "10:42",
      },
    ],
    setContacts: vi.fn(),
  },
};

vi.mock("../../../state/AppContext", () => ({
  useApp: () => MOCK_APP,
}));

let root: Root;

beforeEach(() => {
  sendMailWithUndo.mockReset();
  globalThis.ResizeObserver ??= class {
    observe() {}
    unobserve() {}
    disconnect() {}
  } as unknown as typeof ResizeObserver;
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  setCurrentLanguage("zh-CN");
  window.localStorage.setItem(
    "omnimail.chat.prefs.v1",
    JSON.stringify({ defaultViewMode: "chat" }),
  );
  document.body.innerHTML = "<div id='mount'></div>";
  root = createRoot(document.getElementById("mount")!);
});

afterEach(async () => {
  await act(async () => root.unmount());
});

it("渲染极简文字流对话视图、下挂小附件卡、AI 一键填入草稿并携带 In-Reply-To 发送", async () => {
  await act(async () => {
    root.render(
      <ChatViewProvider>
        <ChatWorkspaceView />
      </ChatViewProvider>,
    );
  });
  await act(async () => {
    await new Promise((r) => setTimeout(r, 15));
  });

  expect(document.body.textContent).toContain("林哲");
  expect(document.body.textContent).toContain("已聚合 2 个邮箱身份");
  expect(document.querySelector(".chat-filter-tabs")).toBeNull();
  expect(document.querySelector(".chat-digest-bar")).toBeNull();
  expect(document.querySelector(".chat-context-sidebar")).toBeNull();
  expect(document.body.textContent).not.toContain("> 旧引用内容");
  expect(document.querySelector(".mail-view-mode-switch")).toBeNull();
  expect(document.querySelector('img[alt="gmail"]')).not.toBeNull();
  // 附件卡片位于纯文本气泡外下方，而非包裹在 .chat-bubble-card 内部
  expect(document.querySelector(".chat-bubble-card .chat-att-card")).toBeNull();
  expect(
    document.querySelector(
      ".chat-bubble-attachments.is-detached .chat-att-card",
    ),
  ).not.toBeNull();

  // 点击顶栏「档案」按需展开右侧往来档案栏
  const profileBtn = document.querySelector<HTMLButtonElement>(
    'button[aria-label="展开/收起往来档案"]',
  );
  await act(async () => {
    profileBtn!.click();
  });
  expect(document.body.textContent).toContain("往来档案与共享库");
  expect(document.querySelector('img[alt="outlook"]')).not.toBeNull();

  const fillBtn =
    document.querySelector<HTMLButtonElement>(".chat-ai-fill-btn");
  expect(fillBtn).not.toBeNull();
  await act(async () => {
    fillBtn!.click();
  });

  const textarea = document.querySelector<HTMLTextAreaElement>(
    ".chat-composer-textarea",
  );
  expect(textarea?.value).toContain("是否在本周开启 20% 灰度放量？");

  const sendBtn = document.querySelector<HTMLButtonElement>(".chat-send-btn");
  expect(sendBtn?.disabled).toBe(false);
  await act(async () => {
    sendBtn!.click();
  });

  expect(sendMailWithUndo).toHaveBeenCalledTimes(1);
  expect(sendMailWithUndo.mock.calls[0][0]).toMatchObject({
    accountId: "acc-1",
    replyToMailId: "mail-chat-1",
  });
});
