import { act } from "react";
import { createRoot } from "react-dom/client";
import { expect, it, vi } from "vitest";
import type { ComposeCalendarInput } from "../bindings/omnimail/internal/mailproto/models";
import { CalendarNoteModal } from "../src/components/calendar/CalendarNoteModal";
import {
  applyEventStartChange,
  eventAnchorDate,
  newInvite,
  switchAllDay,
} from "../src/components/calendar/calendarDates";

const saveNoteMock = vi.fn().mockResolvedValue(undefined);
const listEventsMock = vi.fn().mockResolvedValue([]);
const openPrefilledMock = vi.fn().mockResolvedValue({ status: "opened" });
const pushToastMock = vi.fn();

vi.mock("../bindings/omnimail/services/mailservice", () => ({
  SaveCalendarNote: (...args: unknown[]) => saveNoteMock(...args),
  ListCalendarEvents: (...args: unknown[]) => listEventsMock(...args),
}));

vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({
    toastStore: { pushToast: pushToastMock },
    composeStore: { openPrefilledCompose: openPrefilledMock },
  }),
}));

it("修改开始时间保持原有时长顺延，全天切回定时保障最小 1 小时跨度", () => {
  const base = newInvite(new Date(2026, 11, 9));
  const twoHours = { ...base, endAtMs: base.startAtMs + 7200000 };
  const nextStart = base.startAtMs + 3 * 3600000;
  const shifted = applyEventStartChange(twoHours, nextStart);
  expect(shifted.startAtMs).toBe(nextStart);
  expect(shifted.endAtMs - shifted.startAtMs).toBe(7200000);

  const allDay = switchAllDay(base, true);
  const backTimed = switchAllDay(allDay, false);
  expect(backTimed.endAtMs).toBeGreaterThan(backTimed.startAtMs);
  expect(eventAnchorDate(allDay).getDate()).toBe(9);
});

it("新建本地日程弹窗经 Portal 挂载至 body，支持快捷时长、嵌套浮层分层 Escape 与改发邀请", async () => {
  Object.assign(globalThis, {
    IS_REACT_ACT_ENVIRONMENT: true,
    ResizeObserver: class {
      observe() {}
      unobserve() {}
      disconnect() {}
    },
  });
  vi.clearAllMocks();

  const stage = document.createElement("div");
  stage.style.transform = "translateX(0px)";
  document.body.innerHTML = "";
  document.body.append(stage);
  const root = createRoot(stage);

  let currentNote: ComposeCalendarInput | undefined = {
    ...newInvite(new Date(2026, 11, 9)),
  };
  const onClose = vi.fn(() => {
    currentNote = undefined;
  });

  const rerender = () =>
    root.render(
      <CalendarNoteModal
        note={currentNote}
        accountId="acc-1"
        onChange={(next) => {
          currentNote = next;
        }}
        onClose={onClose}
      />,
    );

  try {
    await act(async () => rerender());
    // 弹窗不应困在带 transform 的 stage 内，而应挂载到 document.body 顶层
    expect(stage.querySelector(".modal-backdrop")).toBeNull();
    const portalRoot = document.body.querySelector(
      ':scope > .overlay-motion-root[data-layer="overlay"]',
    );
    expect(portalRoot).not.toBeNull();
    expect(portalRoot?.textContent).toContain("本地新建日程");
    expect(portalRoot?.textContent).toContain("填写日程标题后即可加入本地日历");

    // 快捷时长胶囊点击更新结束时间
    const chip90 = Array.from(
      document.body.querySelectorAll<HTMLButtonElement>(".cal-duration-chip"),
    ).find((b) => b.textContent === "1.5 小时")!;
    await act(async () => chip90.click());
    expect((currentNote!.endAtMs - currentNote!.startAtMs) / 60000).toBe(90);

    // 打开内部 DateTimePicker 后，首次按 Escape 仅收起日期浮层而不关闭整个弹窗
    const startTrigger =
      document.body.querySelector<HTMLButtonElement>(".dt-picker-trigger")!;
    await act(async () => startTrigger.click());
    expect(document.body.querySelector(".dt-picker-popover")).not.toBeNull();
    await act(async () => {
      window.dispatchEvent(
        new KeyboardEvent("keydown", { key: "Escape", bubbles: true }),
      );
    });
    expect(onClose).not.toHaveBeenCalled();

    // 填写标题并重渲后，主按钮可用，支持保存或改发会议邀请
    currentNote = {
      ...currentNote!,
      title: "季度产品路线图评审",
      description: "对齐 Q1 里程碑",
    };
    await act(async () => rerender());
    const saveBtn = document.body.querySelector<HTMLButtonElement>(
      ".cal-note-modal-card .async-action-btn",
    )!;
    expect(saveBtn.disabled).toBe(false);

    await act(async () => saveBtn.click());
    expect(saveNoteMock).toHaveBeenCalledWith(
      "acc-1",
      "",
      expect.objectContaining({ title: "季度产品路线图评审" }),
    );

    // 弹窗关闭后再重新打开新时段，测试一键切换为发送邮件会议邀请
    currentNote = undefined;
    await act(async () => rerender());
    currentNote = {
      ...newInvite(new Date(2026, 11, 10)),
      title: "外部客户演示",
      description: "附上议程链接",
    };
    await act(async () => rerender());
    const switchBtn = document.body.querySelector<HTMLButtonElement>(
      ".cal-switch-invite-btn",
    )!;
    await act(async () => switchBtn.click());
    expect(openPrefilledMock).toHaveBeenCalledWith(
      expect.objectContaining({
        subject: "外部客户演示",
        body: "附上议程链接",
      }),
    );
  } finally {
    await act(async () => root.unmount());
    stage.remove();
  }
});
