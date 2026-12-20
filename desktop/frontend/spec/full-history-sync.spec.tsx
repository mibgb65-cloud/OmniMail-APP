import { act } from "react";
import { createRoot } from "react-dom/client";
import { expect, it, vi } from "vitest";
import { ChatHistoryCompletenessBar } from "../src/components/mail/chat/ChatHistoryCompletenessBar";
import { FullHistorySyncCard } from "../src/components/settings/FullHistorySyncCard";
import { FullSyncPopoverSection } from "../src/components/shell/FullSyncPopoverSection";
import { INITIAL_ACCOUNTS } from "../src/data/accounts";
import { setCurrentLanguage } from "../src/i18n";
import type { EmailAccount } from "../src/types/account";
import type { ChatConversationDetail } from "../src/types/chat";
import type { FullSyncState } from "../src/types/fullSync";

let accounts: EmailAccount[] = [];
let byAccount = new Map<string, FullSyncState>();
const startFullSync = vi.fn().mockResolvedValue([]);
const pauseFullSync = vi.fn().mockResolvedValue([]);
const cancelFullSync = vi.fn().mockResolvedValue([]);
const setOverlay = vi.fn();
const pushToast = vi.fn();
const reloadMessages = vi.fn().mockResolvedValue(undefined);
const reloadAllChat = vi.fn().mockResolvedValue(undefined);
const backfillContactHistory = vi
  .fn()
  .mockResolvedValue({ peerKey: "alice@example.com", fetchedCount: 3 });

vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({
    workspace: { accounts, setOverlay },
    fullSyncStore: {
      byAccount,
      startFullSync,
      pauseFullSync,
      cancelFullSync,
    },
    toastStore: { pushToast },
    mailStore: { activeAccountId: "", reloadMessages },
  }),
}));

vi.mock("../src/state/ChatViewContext", () => ({
  useChatView: () => ({ reloadAllChat }),
}));

vi.mock("../src/services/backendClient", () => ({
  chatApi: {
    backfillContactHistory: (...args: unknown[]) =>
      backfillContactHistory(...args),
  },
  parseBackendError: (err: unknown) => ({
    message: err instanceof Error ? err.message : String(err),
  }),
}));

function makeDetail(incomplete: boolean): ChatConversationDetail {
  return {
    conversation: {
      peerKey: "alice@example.com",
      kind: "direct",
      displayName: "Alice",
      primaryEmail: "alice@example.com",
      alternateEmails: [],
      avatarText: "A",
      avatarTone: "blue",
      participantCount: 2,
      accountIds: ["acc-qq"],
      accountTags: ["QQ"],
      latestMailId: "m-1",
      latestDirection: "in",
      latestSubject: "Hello",
      snippet: "Hi",
      timeText: "10:00",
      lastMsgAtUnixMs: 1_700_000_000_000,
      unreadCount: 0,
      totalCount: 1,
    },
    groups: [],
    participants: [],
    topics: [],
    messages: [],
    sharedAttachments: [],
    defaultAccountId: "acc-qq",
    defaultReplyMailId: "m-1",
    historyIncomplete: incomplete,
    remoteRemaining: incomplete ? 280 : 0,
    historyAccountIds: incomplete ? ["acc-qq"] : [],
  };
}

it("FullHistorySyncCard 与浮层面板支持启动、勾选垃圾箱、暂停与服务商提示", () => {
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  setCurrentLanguage("zh-CN");
  startFullSync.mockClear();
  pauseFullSync.mockClear();
  accounts = [
    { ...INITIAL_ACCOUNTS[0], id: "acc-qq", provider: "qq", name: "QQ 邮箱" },
  ];
  byAccount = new Map([
    [
      "acc-qq",
      {
        accountId: "acc-qq",
        state: "paused",
        includeJunk: false,
        currentFolder: "inbox",
        fetchedCount: 50,
        localSynced: 120,
        remoteTotal: 400,
        remainingMailboxes: 2,
      },
    ],
  ]);

  document.body.innerHTML = "<div id='mount'></div>";
  const root = createRoot(document.getElementById("mount")!);
  act(() =>
    root.render(
      <>
        <FullHistorySyncCard />
        <FullSyncPopoverSection />
      </>,
    ),
  );
  try {
    expect(document.body.textContent).toContain(
      "部分邮箱会限制 IMAP 的收信时间范围",
    );
    const junkBox = document.querySelector<HTMLElement>(
      ".full-sync-junk-toggle [role='checkbox']",
    );
    expect(junkBox).not.toBeNull();
    act(() => junkBox!.click());

    const resumeAllBtn = Array.from(document.querySelectorAll("button")).find(
      (btn) => btn.textContent?.includes("全部继续"),
    );
    expect(resumeAllBtn).toBeDefined();
    act(() => resumeAllBtn!.click());
    expect(startFullSync).toHaveBeenCalledWith("", true);

    const popoverAction = document.querySelector<HTMLButtonElement>(
      ".ssp-full-sync-action",
    );
    expect(popoverAction?.textContent).toBe("继续");
    act(() => popoverAction!.click());
    expect(startFullSync).toHaveBeenCalledWith("acc-qq", false);
  } finally {
    act(() => root.unmount());
  }
});

it("ChatHistoryCompletenessBar 在历史未完整时可定向补齐往来并在无新增后自动收起", async () => {
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  setCurrentLanguage("zh-CN");
  byAccount = new Map();
  reloadMessages.mockClear();
  reloadAllChat.mockClear();
  backfillContactHistory.mockResolvedValueOnce({
    peerKey: "alice@example.com",
    fetchedCount: 4,
  });

  document.body.innerHTML = "<div id='mount'></div>";
  const root = createRoot(document.getElementById("mount")!);
  act(() =>
    root.render(<ChatHistoryCompletenessBar detail={makeDetail(true)} />),
  );
  try {
    const backfillBtn = document.querySelector<HTMLButtonElement>(
      ".chat-history-backfill-btn",
    );
    expect(backfillBtn?.textContent).toBe("同步更早的往来邮件");
    await act(async () => {
      backfillBtn!.click();
    });
    expect(backfillContactHistory).toHaveBeenCalledWith("alice@example.com", [
      "acc-qq",
    ]);
    expect(reloadMessages).toHaveBeenCalledTimes(1);
    expect(reloadAllChat).toHaveBeenCalledTimes(1);

    backfillContactHistory.mockResolvedValueOnce({
      peerKey: "alice@example.com",
      fetchedCount: 0,
    });
    await act(async () => {
      backfillBtn!.click();
    });
    expect(document.querySelector(".chat-history-completeness-bar")).toBeNull();
  } finally {
    act(() => root.unmount());
  }
});
