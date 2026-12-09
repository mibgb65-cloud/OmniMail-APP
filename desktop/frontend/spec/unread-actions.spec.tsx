import { act, type ReactNode } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { mailApi } from "../src/services/mailApi";
import { UnreadActionsHarness, useMockApp } from "./UnreadActionsHarness";

vi.mock("../src/state/AppContext", () => ({ useApp: () => useMockApp() }));
vi.mock("../src/state/storageHelpers", async (importOriginal) => ({
  ...(await importOriginal<typeof import("../src/state/storageHelpers")>()),
  isWailsDesktop: () => true,
}));
vi.mock("../src/services/mailApi", () => ({
  mailApi: { countUnreadInScope: vi.fn() },
}));
vi.mock("../src/components/mail/MailListBody", () => ({
  MailListBody: () => null,
}));
vi.mock("../src/components/common/scroll-fade/FadeScroll", () => ({
  FadeScroll: ({ children }: { children: ReactNode }) => children,
}));

const result = { updatedCount: 2, mailIds: ["first", "second"] };
const markAll = vi.fn(async () => result);
const markRead = vi.fn(async () => true);
let root: Root;

beforeEach(() => {
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  vi.clearAllMocks();
  document.body.innerHTML = "<main></main>";
  root = createRoot(document.querySelector("main")!);
});
afterEach(async () => act(async () => root.unmount()));

async function render(n: number) {
  vi.mocked(mailApi.countUnreadInScope).mockResolvedValue(n);
  await act(async () =>
    root.render(
      <UnreadActionsHarness n={n} markAll={markAll} markRead={markRead} />,
    ),
  );
}
const button = (sel: string) => document.querySelector<HTMLButtonElement>(sel)!;
const click = (el: HTMLElement) => act(async () => el.click());

it("零未读禁用；50 封顶栏与快捷键直达，6 秒撤销只恢复实际变更 ID", async () => {
  await render(0);
  expect(button(".list-mark-all-btn").disabled).toBe(true);
  await render(50);
  await click(button(".list-mark-all-btn"));
  const expected = { folder: "inbox", smallOnly: true, profileId: "test" };
  expect(markAll).toHaveBeenCalledWith(expected);
  expect(
    document.querySelector(".toast-progress-bar")?.getAttribute("style"),
  ).toContain("6000ms");
  await click(button(".toast-item button"));
  expect(markRead).toHaveBeenCalledWith(result.mailIds, true);
  markAll.mockClear();
  await act(async () => {
    window.dispatchEvent(
      new KeyboardEvent("keydown", {
        key: "A",
        ctrlKey: true,
        shiftKey: true,
        bubbles: true,
      }),
    );
  });
  expect(markAll).toHaveBeenCalledWith(expected);
});

it.each(["toolbar", "folder", "account"])(
  "51 封：%s 入口传递准确范围，确认前不写库",
  async (entry) => {
    await render(51);
    if (entry === "toolbar") await click(button(".list-mark-all-btn"));
    else {
      const sel =
        entry === "folder"
          ? "#folder"
          : "[data-account-id],.sidebar-account-row,.account-row";
      await act(async () => {
        document
          .querySelector<HTMLElement>(sel)!
          .dispatchEvent(
            new MouseEvent("contextmenu", { bubbles: true, cancelable: true }),
          );
      });
      const item = button('button[role="menuitem"]');
      expect(item.textContent).toContain("51");
      await click(item);
    }
    expect(markAll).not.toHaveBeenCalled();
    const confirm = button(".modal-card .btn-primary");
    expect(confirm.textContent).toContain("全部标为已读");
    await click(confirm);
    expect(markAll).toHaveBeenCalledWith({
      ...(entry === "account" ? { accountId: "account" } : {}),
      folder: entry === "folder" ? "archive" : "inbox",
      smallOnly: false,
      profileId: "test",
    });
    expect(document.querySelector(".toast-item")?.textContent).toContain(
      "撤销",
    );
  },
);
