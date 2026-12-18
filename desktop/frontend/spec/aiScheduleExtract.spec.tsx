import { act } from "react";
import { createRoot } from "react-dom/client";
import { beforeEach, expect, it, vi } from "vitest";
import { ReaderCalendarCard } from "../src/components/mail/reader/ReaderCalendarCard";
import { ReaderScheduleAction } from "../src/components/ai/reader/ReaderScheduleAction";
import type { MailItem } from "../src/types/mail";

const extractMock = vi.fn();
const cachedMock = vi.fn().mockResolvedValue(null);
const saveNoteMock = vi.fn().mockResolvedValue(undefined);
const removeNoteMock = vi.fn().mockResolvedValue(undefined);
const exportNoteMock = vi.fn().mockResolvedValue("");
const listEventsMock = vi.fn().mockResolvedValue([]);
const setOverlayMock = vi.fn();
const setScreenMock = vi.fn();
const pushToastMock = vi.fn();

vi.mock("../src/state/storageHelpers", () => ({
  isWailsDesktop: () => true,
}));

vi.mock("../bindings/omnimail/services/aiservice", () => ({
  GetCachedCalendarSuggestion: (...args: unknown[]) => cachedMock(...args),
  ExtractCalendarSuggestion: (...args: unknown[]) => extractMock(...args),
}));

vi.mock("../bindings/omnimail/services/mailservice", () => ({
  SaveCalendarNote: (...args: unknown[]) => saveNoteMock(...args),
  RemoveCalendarSuggestion: (...args: unknown[]) => removeNoteMock(...args),
  ExportCalendarNote: (...args: unknown[]) => exportNoteMock(...args),
  ListCalendarEvents: (...args: unknown[]) => listEventsMock(...args),
}));

vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({
    workspace: {
      activeProfileId: "prof-1",
      setScreen: setScreenMock,
      setOverlay: setOverlayMock,
      settings: {
        aiEnabled: true,
        aiProvider: "openai",
        aiModel: "gpt-4o-mini",
        aiIncludeSenderAndAttachments: true,
      },
    },
    mailStore: { toggleMailLabel: vi.fn() },
    aiStore: { isSensitiveBlocked: () => false },
    toastStore: { pushToast: pushToastMock },
    composeStore: { openPrefilledCompose: vi.fn() },
  }),
}));

const sampleMail: MailItem = {
  id: "mail-extract-1",
  threadId: "thr-1",
  accountId: "acc-1",
  accountTag: "claoud",
  provider: "gmail",
  folder: "inbox",
  senderName: "Coursera",
  senderEmail: "coursera@m.learn.coursera.org",
  avatarText: "C",
  avatarTone: "blue",
  recipients: "claoud772@gmail.com",
  subject: "Surprise! We got you something!",
  snippet: "Product sync next Tuesday",
  timeText: "06:57",
  fullTimeText: "2026-12-07 06:57",
  receivedAtUnixMs: 1796600000000,
  unread: false,
  starred: false,
  labels: [],
  attachments: [],
  messages: [
    {
      id: "mail-extract-1",
      senderName: "Coursera",
      senderEmail: "coursera@m.learn.coursera.org",
      recipients: "claoud772@gmail.com",
      timeText: "06:57",
      bodyParagraphs: ["Let's meet on Dec 10 from 14:00 to 15:00."],
    },
  ],
};

beforeEach(() => {
  Object.assign(globalThis, {
    IS_REACT_ACT_ENVIRONMENT: true,
    ResizeObserver: class {
      observe() {}
      unobserve() {}
      disconnect() {}
    },
  });
  vi.clearAllMocks();
});

it("正文工具区提供日程提取入口，授权弹窗通过 Portal 挂载至 body 并展示隐私范围与取消按钮", async () => {
  extractMock.mockImplementation(
    (_id: string, _tz: string, consent: boolean) =>
      consent
        ? Promise.resolve({
            saved: false,
            conflict: false,
            event: {
              enabled: true,
              title: "年度架构评审",
              startAtMs: new Date(2026, 11, 10, 14, 0).getTime(),
              endAtMs: new Date(2026, 11, 10, 15, 0).getTime(),
              timezone: "Asia/Shanghai",
              location: "A 座 302",
              meetingLink: "https://meeting.tencent.com/dm/123456",
            },
          })
        : Promise.reject(new Error("ERR_AI_CONSENT_REQUIRED")),
  );

  const stage = document.createElement("div");
  stage.className = "reader-motion-stage";
  stage.style.transform = "translateY(0px)";
  document.body.innerHTML = "";
  document.body.append(stage);
  const root = createRoot(stage);

  try {
    await act(async () =>
      root.render(
        <>
          <ReaderScheduleAction mail={sampleMail} />
          <ReaderCalendarCard mail={sampleMail} />
        </>,
      ),
    );

    expect(extractMock).not.toHaveBeenCalled();
    expect(cachedMock).toHaveBeenCalledWith(sampleMail.id, expect.any(String));

    // 未提取前仅显示工具区按钮
    expect(stage.querySelector(".cal-suggestion")).toBeNull();
    expect(stage.querySelector(".btn-ai")).toBeNull();
    const chip = stage.querySelector<HTMLButtonElement>(
      ".reader-extract-schedule-chip",
    )!;
    expect(chip).not.toBeNull();

    // 点击提取后，隐私确认弹窗挂载到 document.body 顶层而非受 transform 限制的 stage
    await act(async () => chip.click());
    expect(stage.querySelector(".modal-backdrop")).toBeNull();
    const portal = document.body.querySelector(
      ':scope > .overlay-motion-root[data-layer="overlay"]',
    )!;
    expect(portal).not.toBeNull();
    expect(portal.textContent).toContain("共享内容");
    expect(portal.textContent).toContain("openai（gpt-4o-mini）");
    expect(portal.textContent).toContain("取消");
    expect(portal.textContent).toContain("同意并提取");

    const confirmBtn = Array.from(portal.querySelectorAll("button")).find((b) =>
      b.textContent?.includes("同意并提取"),
    )!;
    await act(async () => confirmBtn.click());

    // 提取完成后渲染带日历撕页与腾讯会议标签的结构化建议卡，且工具区按钮自动收起防重复
    expect(stage.querySelector(".reader-extract-schedule-chip")).toBeNull();
    const card = stage.querySelector(".cal-suggestion")!;
    expect(card.textContent).toContain("年度架构评审");
    expect(card.textContent).toContain("腾讯会议");
    expect(card.querySelector(".cal-date-leaf-day")?.textContent).toBe("10");

    // 保存后更新为「已在日历 ↗」
    const saveBtn = Array.from(card.querySelectorAll("button")).find((b) =>
      b.textContent?.includes("加入本地日历"),
    )!;
    await act(async () => saveBtn.click());
    expect(saveNoteMock).toHaveBeenCalledWith(
      "",
      "mail-extract-1",
      expect.objectContaining({ title: "年度架构评审" }),
    );
    expect(card.textContent).toContain("已在日历");
  } finally {
    await act(async () => root.unmount());
    stage.remove();
  }
});
