import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { ComposeEditor } from "../src/components/compose/ComposeEditor";
import { ScheduleSendModal } from "../src/components/compose/ScheduleSendModal";
import { INITIAL_SETTINGS } from "../src/data/settingsDefaults";
import { setCurrentLanguage } from "../src/i18n";

const draft = {
  id: "draft-a",
  accountId: "a",
  mode: "new",
  savedAt: "09:00",
  subject: "测试",
  body: "正文",
  attachments: [],
  to: [],
  cc: [],
  bcc: [],
};
const app = {
  viewport: "wide",
  workspace: {
    settings: INITIAL_SETTINGS,
    accounts: [],
    contacts: [],
    setOverlay: vi.fn(),
  },
  composeStore: {
    draft: { ...draft, scheduledAt: "", scheduledAtUnixMs: 0 },
    updateDraft: vi.fn(),
  },
  toastStore: {
    toasts: [{ id: "selected", scheduleDraftId: draft.id }],
    dismissToast: vi.fn(),
    pushToast: vi.fn(),
  },
  sendMailWithUndo: vi.fn(),
};
vi.mock("../src/state/AppContext", () => ({ useApp: () => app }));
vi.mock("../src/components/compose/LazyComposeEditor", () => ({
  LazyComposeEditor: () => null,
}));

let root: Root;
beforeEach(() => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  vi.stubGlobal(
    "ResizeObserver",
    class {
      observe() {}
      unobserve() {}
      disconnect() {}
    },
  );
  setCurrentLanguage("zh-CN");
  root = createRoot(document.body.appendChild(document.createElement("div")));
  app.composeStore.draft = { ...draft, scheduledAt: "", scheduledAtUnixMs: 0 };
});
afterEach(() => {
  act(() => root.unmount());
  document.body.replaceChildren();
  vi.unstubAllGlobals();
  vi.clearAllMocks();
});

it.each([false, true])(
  "写信弹窗模式 %s 下可修改和取消定时，取消只清空两个时间字段",
  async (popup) => {
    const { composeStore, workspace, toastStore } = app;
    await act(async () =>
      root.render(<ScheduleSendModal draftId={draft.id} />),
    );
    const afternoon =
      document.querySelectorAll<HTMLButtonElement>(".schedule-preset")[1];
    expect(afternoon.textContent?.match(/14:00/g)).toHaveLength(1);
    act(() => afternoon.click());
    const schedule = composeStore.updateDraft.mock.calls[0][0];
    expect(schedule.scheduledAt).toMatch(/ 14:00$/);
    expect(schedule.scheduledAtUnixMs).toBe(
      new Date(schedule.scheduledAt.replace(" ", "T")).getTime(),
    );
    composeStore.draft = { ...composeStore.draft, ...schedule };
    toastStore.dismissToast.mockClear();
    await act(async () => root.render(<ComposeEditor popup={popup} />));
    const footerButton = (label: string) => {
      const buttons = document.querySelectorAll<HTMLButtonElement>(
        ".compose-footer-fixed button",
      );
      return [...buttons].find(
        (button) => button.textContent?.trim() === label,
      )!;
    };
    act(() => footerButton("修改定时").click());
    expect(workspace.setOverlay).toHaveBeenLastCalledWith({
      type: "schedule-send",
      draftId: draft.id,
    });
    await act(async () =>
      root.render(<ScheduleSendModal draftId={draft.id} />),
    );
    expect(document.querySelector(".dt-picker-trigger")?.textContent).toContain(
      schedule.scheduledAt,
    );
    const morning =
      document.querySelector<HTMLButtonElement>(".schedule-preset")!;
    act(() => morning.click());
    const changed = composeStore.updateDraft.mock.calls.at(-1)![0];
    expect(changed.scheduledAt).toMatch(/ 09:00$/);
    expect(changed.scheduledAtUnixMs).toBeLessThan(schedule.scheduledAtUnixMs);
    composeStore.draft = { ...composeStore.draft, ...changed };
    await act(async () => root.render(<ComposeEditor popup={popup} />));
    toastStore.dismissToast.mockClear();
    act(() => footerButton("取消定时").click());
    const patch = composeStore.updateDraft.mock.calls.at(-1)![0];
    expect(patch).toStrictEqual({
      scheduledAt: undefined,
      scheduledAtUnixMs: undefined,
    });
    expect(app.sendMailWithUndo).not.toHaveBeenCalled();
    expect(toastStore.dismissToast).toHaveBeenCalledWith("selected");
    composeStore.draft = { ...composeStore.draft, ...patch };
    await act(async () => root.render(<ComposeEditor popup={popup} />));
    expect(document.querySelector(".compose-send")?.textContent).toBe("发送");
    expect(
      document.querySelector(".compose-footer-fixed")?.textContent,
    ).toContain("定时发送");
  },
);
