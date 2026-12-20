import { expect, it } from "vitest";
import {
  eventKey,
  resolveCalendarActive,
  type CalendarEvent,
} from "../src/components/calendar/calendarEvents";

const base = {
  uid: "shared-uid",
  title: "Meeting",
  startAtMs: 1000,
  endAtMs: 2000,
  rsvp: "accepted",
  method: "REQUEST",
  source: "ics",
  isAllDay: false,
  completedAtMs: 0,
} as CalendarEvent;

it("相同 UID 跨账户跳转只匹配目标账户的日程", () => {
  const accountA = { ...base, accountId: "acc-a" };
  const accountB = { ...base, accountId: "acc-b", title: "B 账户会议" };
  const matches = [accountA, accountB];
  expect(
    resolveCalendarActive(matches, "", {
      uid: "shared-uid",
      accountId: "acc-b",
    }),
  ).toBe(accountB);
  expect(
    resolveCalendarActive(matches, "", {
      uid: "shared-uid",
      accountId: "acc-c",
    }),
  ).toBeUndefined();
  expect(
    resolveCalendarActive(matches, eventKey(accountA), {
      uid: "shared-uid",
      accountId: "acc-b",
    }),
  ).toBe(accountA);
  expect(resolveCalendarActive(matches, "", { uid: "shared-uid" })).toBe(
    accountA,
  );
});
