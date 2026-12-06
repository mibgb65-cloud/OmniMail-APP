import { act } from "react";
import { createRoot } from "react-dom/client";
import { expect, it, vi } from "vitest";
import { CalendarEventFields } from "../src/components/calendar/CalendarEventFields";
import { CalendarMiniMonth } from "../src/components/calendar/CalendarMiniMonth";
import { CalendarTimeline } from "../src/components/calendar/CalendarTimeline";
import {
  dateLeafParts,
  dayKey,
  isoWeekNumber,
  newInvite,
  shiftDay,
  switchAllDay,
} from "../src/components/calendar/calendarDates";
import {
  calendarDays,
  eventsOnDay,
  layoutDay,
  type CalendarEvent,
} from "../src/components/calendar/calendarEvents";
import {
  buildCalendarLayers,
  partitionAccountLayers,
} from "../src/components/calendar/calendarSources";
import type { EmailAccount } from "../src/types/account";

const day = new Date(2026, 11, 4, 9);
const minimal = {
  uid: "event",
  accountId: "acc",
  title: "测试日程",
  method: "REQUEST",
  source: "ics",
  startAtMs: +day,
  endAtMs: +day + 3600000,
  rsvp: "pending",
  isAllDay: false,
} as CalendarEvent;

it("全天事件按民用日期展示，周次与撕页日期准确换算", () => {
  const allDay = switchAllDay(newInvite(day), true);
  expect(dayKey(new Date(allDay.startAtMs), true)).toBe("2026-12-04");
  expect(allDay.endAtMs - allDay.startAtMs).toBe(86400000);
  const event = { ...minimal, ...allDay };
  expect(eventsOnDay([event], day)).toHaveLength(1);
  expect(eventsOnDay([event], shiftDay(day, 1))).toHaveLength(0);
  expect(isoWeekNumber(day)).toBe(49);
  expect(dateLeafParts(+day, false, "zh-CN").day).toBe("04");
});

it("周视图为重叠会议分列，多邮箱图层优先保留活跃账户并智能折叠", () => {
  const items = [
    { ...minimal, startAtMs: 10, endAtMs: 20 },
    { ...minimal, startAtMs: 15, endAtMs: 23 },
    { ...minimal, startAtMs: 23, endAtMs: 30 },
  ];
  expect(
    layoutDay(items, (at) => at).map(({ column, columns }) => [
      column,
      columns,
    ]),
  ).toEqual([
    [0, 2],
    [1, 2],
    [0, 1],
  ]);
  expect(calendarDays(day, "week").map((it) => it.getDay())).toEqual([
    1, 2, 3, 4, 5, 6, 0,
  ]);

  const accounts = Array.from(
    { length: 15 },
    (_, idx) =>
      ({
        id: `acc-${idx + 1}`,
        name: `Account ${idx + 1}`,
        email: `user${idx + 1}@example.com`,
        provider: idx === 0 ? "gmail" : "outlook",
        status: "connected",
        unreadCount: 0,
        lastSyncedAt: "",
      }) as EmailAccount,
  );
  const { accountLayers, specialLayers } = buildCalendarLayers(
    accounts,
    [
      { ...minimal, accountId: "acc-9" },
      { ...minimal, uid: "ag-1", source: "agent" },
    ],
    "zh-CN",
    "AI 邮件提取日程",
    "本地新建日程",
  );
  const folded = partitionAccountLayers(accountLayers, [], false);
  expect(folded.visibleAccounts).toHaveLength(4);
  expect(folded.collapsedCount).toBe(11);
  expect(folded.visibleAccounts.some((it) => it.id === "acc-9")).toBe(true);
  expect(specialLayers.find((s) => s.id === "manual")?.count).toBe(1);
});

it("迷你月历、周视图时段点击快捷新建与议程流取消状态渲染正确", async () => {
  Object.assign(globalThis, {
    IS_REACT_ACT_ENVIRONMENT: true,
    ResizeObserver: class {
      observe() {}
      unobserve() {}
      disconnect() {}
    },
  });
  const host = document.createElement("div");
  document.body.append(host);
  const root = createRoot(host);
  try {
    const event = {
      ...switchAllDay(newInvite(day), true),
      meetingLink: "https://vc.feishu.cn/j/894210338",
    };
    await act(async () =>
      root.render(
        <CalendarEventFields event={event} onChange={() => undefined} />,
      ),
    );
    expect(host.querySelector('input[type="date"]')).toBeNull();
    expect(host.querySelector('input[type="datetime-local"]')).toBeNull();
    const triggers = [
      ...host.querySelectorAll<HTMLButtonElement>(".dt-picker-trigger"),
    ].map((btn) => btn.textContent?.trim());
    expect(triggers).toEqual(["2026-12-04", "2026-12-05"]);
    expect(host.querySelector(".cal-link-platform-tag")?.textContent).toBe(
      "飞书识别",
    );

    await act(async () =>
      root.render(
        <CalendarMiniMonth
          day={day}
          eventDaySet={new Set(["2026-12-04"])}
          canCreateLocal
          onPick={() => undefined}
          onNewInvite={() => undefined}
          onNewLocal={() => undefined}
        />,
      ),
    );
    expect(host.querySelector(".cal-cta-primary")).not.toBeNull();
    expect(
      host
        .querySelector('.cal-mini-grid button[aria-pressed="true"]')
        ?.textContent?.trim(),
    ).toBe("04");

    const onCreateSlot = vi.fn();
    await act(async () =>
      root.render(
        <CalendarTimeline
          mode="week"
          days={calendarDays(day, "week")}
          selectedDay={day}
          events={[minimal]}
          onPick={() => undefined}
          onCreateSlot={onCreateSlot}
        />,
      ),
    );
    const firstRail = host.querySelector<HTMLElement>(".cal-day-rail");
    firstRail?.dispatchEvent(
      new MouseEvent("click", { bubbles: true, clientY: 140 }),
    );
    expect(onCreateSlot).toHaveBeenCalledTimes(1);

    await act(async () =>
      root.render(
        <CalendarTimeline
          mode="agenda"
          days={[day]}
          selectedDay={day}
          events={[{ ...minimal, method: "CANCEL" }]}
          onPick={() => undefined}
        />,
      ),
    );
    const cancelled = host.querySelector('[data-status="cancelled"]');
    expect(cancelled?.textContent).toContain("测试日程");
    expect(cancelled?.tagName).toBe("BUTTON");
  } finally {
    await act(async () => root.unmount());
    host.remove();
  }
});
