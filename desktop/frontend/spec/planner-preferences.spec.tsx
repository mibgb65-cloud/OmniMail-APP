import { describe, expect, it } from "vitest";
import type { CalendarEvent } from "../src/components/calendar/calendarEvents";
import { eventKey } from "../src/components/calendar/calendarEvents";
import { groupTasks } from "../src/components/todo/todoModel";
import {
  identityText,
  identityTone,
} from "../src/components/mail/senderIdentity";
import { cachedImageSource } from "../src/components/mail/reader/attachmentPreview";
import type { AttachmentItem } from "../src/types/mail";
import {
  readBrowserAppearance,
  saveBrowserAppearance,
} from "../src/services/browserAppearance";
import { INITIAL_SETTINGS } from "../src/data/settingsDefaults";

const monday = new Date(2026, 11, 14);
const meeting = {
  uid: "room/1",
  accountId: "work",
  title: "Weekly review",
  startAtMs: new Date(2026, 11, 14, 9).getTime(),
  endAtMs: new Date(2026, 11, 14, 10).getTime(),
  rsvp: "accepted",
  method: "REQUEST",
  completedAtMs: 0,
  location: "Studio",
} as CalendarEvent;

describe("日历待办", () => {
  it("同周重复邀请只计一项，保留各场日期，区分同名邀请和不同邮箱", () => {
    const first = {
      ...meeting,
      isAllDay: true,
      schedule: { frequency: "DAILY", until: "2026-12-19" },
      startAtMs: Date.UTC(2026, 11, 18),
      endAtMs: Date.UTC(2026, 11, 19),
    };
    const second = {
      ...first,
      startAtMs: Date.UTC(2026, 11, 19),
      endAtMs: Date.UTC(2026, 11, 20),
    };
    const data = groupTasks([second, first, first], monday, "all", "", monday);
    expect(data.total).toBe(1);
    expect(data.groups).toHaveLength(1);
    expect(data.groups[0].day.getDate()).toBe(18);
    expect(data.groups[0].rows[0].weekStarts).toEqual([
      first.startAtMs,
      second.startAtMs,
    ]);
    const items = [
      first,
      second,
      { ...first, accountId: "other" },
      { ...first, uid: "other" },
    ];
    expect(groupTasks(items, monday, "open", "studio").total).toBe(3);
    const done = items.map((event) => ({ ...event, completedAtMs: 10 }));
    expect(groupTasks(done, monday, "open", "")).toMatchObject({
      done: 3,
      total: 3,
      groups: [],
    });
    const saturday = new Date(2026, 11, 19, 11);
    const current = groupTasks([first, second], monday, "open", "", saturday);
    expect(current.groups[0].day.getDate()).toBe(19);
    expect(current.groups[0].rows[0].startAtMs).toBe(second.startAtMs);
  });

  it("跨周日程只在当前周首个覆盖日期出现一次，排除未重叠日程和已取消、已拒绝的邀请", () => {
    const fromSunday = {
      ...meeting,
      startAtMs: new Date(2026, 11, 13, 14).getTime(),
      endAtMs: new Date(2026, 11, 16, 10).getTime(),
    };
    const items = [
      fromSunday,
      { ...meeting, method: "CANCEL" },
      { ...meeting, rsvp: "declined" },
      { ...fromSunday, endAtMs: monday.getTime() },
    ];
    const data = groupTasks(items, monday, "all", "");
    expect(data.total).toBe(1);
    expect(data.groups).toEqual([{ day: monday, rows: [fromSunday] }]);
  });
  it("全天事项使用日历日期，按地点搜索时保留完成统计", () => {
    const day = {
      ...meeting,
      isAllDay: true,
      startAtMs: Date.UTC(2026, 11, 16),
      endAtMs: Date.UTC(2026, 11, 17),
      completedAtMs: 10,
    };
    const result = groupTasks([meeting, day], monday, "done", "studio");
    expect(result.groups[0].day.getDate()).toBe(16);
    expect(result.groups[0].rows).toEqual([day]);
    expect([result.done, result.total]).toEqual([1, 2]);
    expect(
      groupTasks([meeting, day], monday, "open", "").groups[0].rows,
    ).toEqual([meeting]);
    expect(eventKey(meeting)).not.toBe(
      eventKey({ uid: "1", accountId: "work/room" }),
    );
  });
});

it("对话头像区分同姓和英文名字，并让同一邮箱保持稳定配色", () => {
  expect(identityText("林子初", "林")).toBe("子初");
  expect(identityText("林未央", "林")).toBe("未央");
  expect(identityText("Alex Morgan", "A")).toBe("AM");
  expect(identityText("Alex Morgan", "A", true)).toBe("A");
  expect(identityTone("Team@example.test", "blue")).toBe(
    identityTone("team@example.test", "rose"),
  );
});

it("仅本地已就绪的图片附件能悬停预览", () => {
  const image = {
    id: "one/two",
    kind: "image",
    status: "ready",
  } as AttachmentItem;
  expect(cachedImageSource(image)).toBe("/omnimail-attachment/one%2Ftwo");
  expect(
    cachedImageSource({
      ...image,
      status: "remote",
      previewUrl: "https://example.test/img",
    }),
  ).toBe("");
  expect(cachedImageSource({ ...image, kind: "pdf" })).toBe("");
  expect(
    cachedImageSource({
      ...image,
      previewUrl: "https://untrusted.example/image",
    }),
  ).toBe("/omnimail-attachment/one%2Ftwo");
});

it("外观选项按空间保存，旧配置回落到中圆角和归档下方", () => {
  localStorage.clear();
  saveBrowserAppearance("one", {
    ...INITIAL_SETTINGS,
    cornerRadius: "large",
    spamTrashPosition: "bottom",
    composeDisplayMode: "popup",
    threadOrder: "asc",
  });
  expect(readBrowserAppearance("one")).toMatchObject({
    composeDisplayMode: "popup",
    threadOrder: "asc",
    cornerRadius: "large",
    spamTrashPosition: "bottom",
  });
  expect(readBrowserAppearance("two")).toMatchObject({
    composeDisplayMode: "pane",
    threadOrder: "desc",
    cornerRadius: "medium",
    spamTrashPosition: "archive",
  });
  localStorage.clear();
});
