import { act } from "react";
import { createRoot } from "react-dom/client";
import { expect, it, vi } from "vitest";
import { ReaderCalendarCard } from "../src/components/mail/reader/ReaderCalendarCard";
import { MailInvitationBadges } from "../src/components/mail/MailInvitationBadges";
import {
  eventKey,
  pendingInvites,
  type CalendarEvent,
} from "../src/components/calendar/calendarEvents";
import { setCurrentLanguage } from "../src/i18n";
import type { MeetingInvite, MailItem } from "../src/types/mail";

const actions = vi.hoisted(() => ({
  respond: vi.fn(),
  update: vi.fn(),
  toast: vi.fn(),
}));
vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({
    mailStore: { updateMail: actions.update },
    toastStore: { pushToast: actions.toast },
    workspace: {},
  }),
}));
vi.mock("../src/state/storageHelpers", () => ({ isWailsDesktop: () => true }));
vi.mock("../src/services/backendClient", () => ({
  mailApi: { respondMeetingInvite: actions.respond },
  parseBackendError: (e: Error) => e,
}));
vi.mock("../src/components/calendar/AiScheduleSuggestionCard", () => ({
  AiScheduleSuggestionCard: () => null,
}));
const invite: MeetingInvite = {
  method: "REQUEST",
  title: "测试会议",
  locationText: "会议室",
  monthLabel: "12月",
  dayNumber: "18",
  dateTimeText: "2026-12-18 全天",
  startAtMs: Date.UTC(2026, 11, 18),
  endAtMs: Date.UTC(2026, 11, 19),
  isAllDay: true,
  schedule: {
    frequency: "DAILY",
    interval: 1,
    until: "2026-12-19",
    reminderMinutes: 1080,
  },
  attendees: Array.from({ length: 178 }, (_, i) => ({
    name: "参与人" + i,
    status: "pending",
    role: "参会人",
  })),
  meetingLink: "",
  rsvp: "pending",
  conflictStatus: "free",
  icsFileName: "invite.ics",
};

it("阅读器展示全天重复邀请，长名单按需展开，答复后可改选，取消后收起操作", async () => {
  setCurrentLanguage("zh-CN");
  Object.assign(globalThis, {
    IS_REACT_ACT_ENVIRONMENT: true,
    ResizeObserver: class {
      observe() {}
      disconnect() {}
      unobserve() {}
    },
  });
  const host = document.createElement("div");
  document.body.append(host);
  const root = createRoot(host);
  const render = async (item: MeetingInvite) =>
    act(async () =>
      root.render(
        <>
          <MailInvitationBadges invite={item} />
          <ReaderCalendarCard
            mail={{ id: "message", meetingInvite: item } as MailItem}
          />
        </>,
      ),
    );
  try {
    await render(invite);
    const card = host.querySelector(".ics-card")!;
    expect(host.firstElementChild?.textContent).toContain(invite.dateTimeText);
    for (const value of [
      "2026-12-18 周五 全天",
      "每天重复，至 12 月 19 日",
      "提前 18 小时提醒",
      "会议室",
      "178 人",
      "回复所有场次",
    ])
      expect(card.textContent).toContain(value);
    expect(card.textContent).not.toContain("参与人177");
    const details = card.querySelector("details")!;
    await act(async () => {
      details.open = true;
      details.dispatchEvent(new Event("toggle"));
    });
    expect(card.textContent).toContain("参与人177");
    const replies = () =>
      Array.from(
        card.querySelectorAll<HTMLButtonElement>("button[aria-pressed]"),
      );
    expect(replies().map((button) => button.textContent)).toEqual([
      "接受",
      "暂定",
      "拒绝",
    ]);
    expect(actions.respond).not.toHaveBeenCalled();
    for (const [index, status] of [
      "accepted",
      "tentative",
      "declined",
    ].entries()) {
      actions.respond.mockResolvedValueOnce({ ...invite, rsvp: status });
      await act(async () => replies()[index].click());
      expect(actions.respond).toHaveBeenLastCalledWith("message", status);
      expect(replies()[index].getAttribute("aria-pressed")).toBe("true");
      expect(replies()[index].disabled).toBe(true);
    }
    await render({ ...invite, method: "CANCEL", rsvp: "declined" });
    expect(replies()).toHaveLength(0);
    expect(card.textContent).toContain("已取消");
    expect(card.textContent).not.toContain("提前");
    await render({
      ...invite,
      schedule: { frequency: "WEEKLY", until: "2027-01-08" },
    });
    expect(card.textContent).toContain("每周重复，至 2027 年 1 月 8 日");
    await render({
      ...invite,
      schedule: { frequency: "WEEKLY", interval: 2, count: 3 },
    });
    expect(card.textContent).toContain("每 2 周重复一次，共 3 次");
    await render(invite);
    await act(async () => setCurrentLanguage("en-US"));
    expect(card.textContent).toContain("Daily through Dec 19");
  } finally {
    await act(async () => root.unmount());
    host.remove();
    setCurrentLanguage("zh-CN");
  }
});

it("重复邀请按日期定位，按邮箱和系列待确认一次", () => {
  const first = {
    uid: "day",
    accountId: "a",
    messageId: "mail",
    ...invite,
  } as unknown as CalendarEvent;
  const second = { ...first, startAtMs: first.startAtMs + 86400000 };
  const other = { ...first, accountId: "b" };
  expect(eventKey(first)).not.toEqual(eventKey(second));
  expect(pendingInvites([first, second, other])).toEqual([first, other]);
});
