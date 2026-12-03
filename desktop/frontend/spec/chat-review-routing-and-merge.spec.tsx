import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { INITIAL_MAILS } from "../src/data/mails";
import { mergeIncrementalChatDetail } from "../src/state/chatDetailMerge";
import { openOriginalMailFromChat } from "../src/state/openOriginalMailFromChat";
import {
  MAX_CHAT_HTML_CACHE,
  setBoundedRecord,
} from "../src/state/useChatBubbleHtmlCache";
import type { useMailStore } from "../src/state/useMailStore";
import { useNotificationNavigation } from "../src/state/useNotificationNavigation";
import { makeChatBubble, makeChatDetail } from "./chatPerfFixtures";

const api = vi.hoisted(() => ({
  getThreadDetail: vi.fn(),
  switchProfile: vi.fn(async () => undefined),
}));

vi.mock("../src/services/backendClient", () => ({
  mailApi: { getThreadDetail: api.getThreadDetail },
  profileApi: { switchProfile: api.switchProfile },
  parseBackendError: (err: unknown) => ({ message: String(err), code: "" }),
}));
vi.mock("../src/state/storageHelpers", () => ({ isWailsDesktop: () => true }));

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

it("有界缓存上限 150 条且增量合并按 allMessageIds 剔除已删历史并遵循后端排序", () => {
  let cache: Record<string, string> = {};
  for (let i = 0; i < MAX_CHAT_HTML_CACHE + 5; i++) {
    cache = setBoundedRecord(cache, `mail-${i}`, `html-${i}`);
  }
  expect(Object.keys(cache)).toHaveLength(MAX_CHAT_HTML_CACHE);
  expect(cache["mail-0"]).toBeUndefined();
  expect(cache[`mail-${MAX_CHAT_HTML_CACHE + 4}`]).toBeDefined();

  const prev = makeChatDetail(
    [
      makeChatBubble("m1", 100),
      makeChatBubble("m2-deleted", 200),
      makeChatBubble("m3", 300),
    ],
    { hasMoreOlder: true, nextBeforeCursor: "cur-1" },
  );
  const fresh = makeChatDetail(
    [makeChatBubble("m3", 300), makeChatBubble("m4", 400)],
    {
      allMessageIds: ["m1", "m4", "m3"],
      totalMessageCount: 3,
    },
  );
  const merged = mergeIncrementalChatDetail(prev, fresh, true);
  expect(merged?.messages.map((m) => m.id)).toEqual(["m1", "m4", "m3"]);
  expect(merged?.hasMoreOlder).toBe(false);
});

it("通知跳转与气泡查看原邮件均能切回 list 并精准锚定跨目录邮件", async () => {
  const sentMail = {
    ...INITIAL_MAILS[0],
    id: "m-sent-1",
    folder: "sent" as const,
    unread: true,
  };
  api.getThreadDetail.mockResolvedValue(sentMail);

  const show = vi.fn();
  const markRead = vi.fn();
  const setViewMode = vi.fn();
  const setScreen = vi.fn();
  const setCompactView = vi.fn();
  await openOriginalMailFromChat({
    target: { id: "m-sent-1", folder: "sent", accountId: sentMail.accountId },
    mailStore: {
      mails: [],
      openMail: vi.fn(),
      markRead,
      notificationActions: { show },
    } as unknown as ReturnType<typeof useMailStore>,
    setViewMode,
    setScreen,
    setCompactView,
  });
  expect(show).toHaveBeenCalledWith(sentMail);
  expect(markRead).toHaveBeenCalledWith(["m-sent-1"], false);
  expect(setViewMode).toHaveBeenCalledWith("list");

  const setMailViewMode = vi.fn();
  let nav!: ReturnType<typeof useNotificationNavigation>;
  function NavProbe() {
    nav = useNotificationNavigation(
      {
        activeProfileId: "p1",
        activeProfile: { locked: false },
        profiles: [{ id: "p1", locked: false }],
        overlay: { type: "none" },
        setOverlay: vi.fn(),
        setScreen: vi.fn(),
        setMailViewMode,
        setCompactView: vi.fn(),
      },
      vi.fn(),
      vi.fn(async () => undefined),
    );
    return null;
  }
  await act(async () => root.render(<NavProbe />));
  await act(async () => {
    nav.setReady(true);
    nav.open({
      profileId: "p1",
      accountId: sentMail.accountId,
      mailId: "m-sent-1",
    });
  });
  expect(setMailViewMode).toHaveBeenCalledWith("list");
});
