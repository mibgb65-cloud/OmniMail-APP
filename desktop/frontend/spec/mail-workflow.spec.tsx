import { Editor } from "@tiptap/react";
import { act } from "react";
import { createRoot } from "react-dom/client";
import { expect, it, vi } from "vitest";
import { createComposeExtensions } from "../src/components/compose/editor/composeExtensions";
import {
  editableImages,
  resizeBodyImages,
} from "../src/components/compose/editor/resizeBodyImages";
import { useReplyReminders } from "../src/state/useReplyReminders";
import type { ToastNotice } from "../src/types/ui";

const mocks = vi.hoisted(() => ({
  on: vi.fn().mockReturnValue(vi.fn()),
  list: vi.fn().mockResolvedValue([]),
  claim: vi.fn().mockResolvedValue({ count: 0 }),
}));
vi.mock("@wailsio/runtime", () => ({ Events: { On: mocks.on } }));
vi.mock("../src/state/storageHelpers", () => ({ isWailsDesktop: () => true }));
vi.mock("../bindings/omnimail/services/mailservice", () => ({
  ClaimReplyReminderNotice: mocks.claim,
  ListReplyReminders: mocks.list,
  SetReplyReminder: vi.fn(),
}));

it("正文多图调整可以一次撤销，引用、签名和外链图片保留原排版", () => {
  const editor = new Editor({
    extensions: createComposeExtensions(),
    content: [
      '<p><img src="/omnimail-cid/a"><img src="/omnimail-cid/b" width="25%"></p>',
      '<blockquote><p><img src="/omnimail-cid/c" width="120px"></p></blockquote>',
      '<div data-omnimail-signature="1"><img src="/omnimail-cid/d" width="80px"></div>',
      '<p><img src="https://example.test/logo.png" width="40px"></p>',
    ].join(""),
  });
  try {
    const before = editor.getHTML();
    expect(editableImages(editor)).toHaveLength(2);
    resizeBodyImages(editor, "50%");
    expect(editor.getHTML().match(/width="50%"/g)).toHaveLength(2);
    expect(editor.getHTML()).toContain('width="120px"');
    expect(editor.getHTML()).toContain('width="40px"');
    expect(editor.commands.undo()).toBe(true);
    expect(editor.getHTML()).toBe(before);
  } finally {
    editor.destroy();
  }
});

it("单封提醒打开原信，合并提醒打开待办，切换空间后旧通知失效", async () => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  const openMail = vi.fn();
  const showTodo = vi.fn();
  const pushToast = vi
    .fn<(notice: Omit<ToastNotice, "id">) => string>()
    .mockReturnValue("toast");
  function Probe({ profile }: { profile: string }) {
    useReplyReminders(profile, 0, pushToast, openMail, showTodo);
    return null;
  }
  const root = createRoot(document.createElement("div"));
  try {
    const event = { profileId: "p1", accountId: "a", mailId: "m", count: 1 };
    mocks.list.mockResolvedValue([{ mailId: "m", dueAt: 1 }]);
    mocks.claim.mockResolvedValueOnce(event);
    await act(async () => root.render(<Probe profile="p1" />));
    expect(pushToast).toHaveBeenCalledTimes(1);
    const notify = mocks.on.mock.calls[0][1];
    await act(async () => notify({ data: event }));
    expect(pushToast).toHaveBeenCalledTimes(1);
    pushToast.mock.calls[0][0].onAction?.();
    expect(openMail).toHaveBeenCalledWith(event);
    mocks.claim.mockResolvedValueOnce({ ...event, count: 3 });
    await act(async () => notify({ data: { ...event, count: 3 } }));
    const openList = pushToast.mock.calls[1][0].onAction!;
    act(openList);
    expect(showTodo).toHaveBeenCalledTimes(1);
    expect(openMail).toHaveBeenCalledTimes(1);
    await act(async () => root.render(<Probe profile="p2" />));
    openList();
    expect(showTodo).toHaveBeenCalledTimes(1);
  } finally {
    act(() => root.unmount());
    vi.unstubAllGlobals();
  }
});
