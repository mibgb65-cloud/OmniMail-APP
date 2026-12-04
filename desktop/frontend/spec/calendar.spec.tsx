import { act } from "react";
import { createRoot } from "react-dom/client";
import { expect, it } from "vitest";
import { CalendarEventFields } from "../src/components/calendar/CalendarEventFields";
import { CalendarTimeline } from "../src/components/calendar/CalendarTimeline";
import {
  dayKey,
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

it("全天事件按民用日期展示，不把不含边界的结束日期算入", () => {
  const allDay = switchAllDay(newInvite(day), true);
  expect(dayKey(new Date(allDay.startAtMs), true)).toBe("2026-12-04");
  expect(allDay.endAtMs - allDay.startAtMs).toBe(86400000);
  const event = { ...minimal, ...allDay };
  expect(eventsOnDay([event], day)).toHaveLength(1);
  expect(eventsOnDay([event], shiftDay(day, 1))).toHaveLength(0);
});

it("周视图为重叠会议分列，随后恢复整列", () => {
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
});

it("写信日程支持日期输入，议程中取消状态能直接显示", async () => {
  const host = document.createElement("div");
  document.body.append(host);
  const root = createRoot(host);
  try {
    const event = switchAllDay(newInvite(day), true);
    await act(async () =>
      root.render(
        <CalendarEventFields event={event} onChange={() => undefined} />,
      ),
    );
    const dates = [
      ...host.querySelectorAll<HTMLInputElement>('input[type="date"]'),
    ].map((input) => input.value);
    expect(dates).toEqual(["2026-12-04", "2026-12-05"]);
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
