import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { QuickReplyBox } from "../src/components/mail/reader/QuickReplyBox";
import { QuickReplyTrigger } from "../src/components/mail/reader/QuickReplyTrigger";
import { ZoomableReader } from "../src/components/mail/reader/zoom/ZoomableReader";
import { INITIAL_ACCOUNTS } from "../src/data/accounts";
import { INBOX_PRIMARY_MAILS } from "../src/data/mails/inboxPrimary";
import { INITIAL_SETTINGS } from "../src/data/settingsDefaults";
import { setCurrentLanguage } from "../src/i18n";
import type { MailItem } from "../src/types/mail";

let quickText = "";
let rerender: (() => void) | null = null;

vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({
    viewport: "wide",
    workspace: {
      activeProfileId: "p-1",
      accounts: INITIAL_ACCOUNTS,
      settings: INITIAL_SETTINGS,
    },
    composeStore: {
      get quickReplyText() {
        return quickText;
      },
      setQuickReplyText: (next: string) => {
        quickText = next;
        rerender?.();
      },
      openReplyCompose: vi.fn(),
    },
    sendMailWithUndo: vi.fn(),
  }),
}));

let root: Root;
const origRO = globalThis.ResizeObserver;

const makeMail = (id: string, senderName = "刺猬云邮"): MailItem => ({
  ...INBOX_PRIMARY_MAILS[0]!,
  id,
  accountId: INITIAL_ACCOUNTS[0]!.id,
  senderName,
  senderEmail: "noreply@yunyou.top",
});

beforeEach(() => {
  setCurrentLanguage("zh-CN");
  quickText = "";
  rerender = null;
  globalThis.ResizeObserver = class {
    observe() {}
    unobserve() {}
    disconnect() {}
  } as unknown as typeof ResizeObserver;
  document.body.innerHTML = "<div id='mount'></div>";
  root = createRoot(document.getElementById("mount")!);
});

afterEach(async () => {
  setCurrentLanguage("zh-CN");
  await act(async () => root.unmount());
  globalThis.ResizeObserver = origRO;
});

describe("快速回复默认折叠按钮与展开收起交互", () => {
  it("宽屏默认折叠为按钮，支持点击展开、点击收起、Esc 收起与切信自动复位", async () => {
    let currentMail = makeMail("m-1");
    rerender = () => root.render(<QuickReplyBox mail={currentMail} />);
    await act(async () => rerender!());

    const trigger = document.querySelector<HTMLButtonElement>(
      "[data-quick-reply-trigger]",
    );
    expect(trigger?.textContent).toContain("快速回复");
    expect(trigger?.getAttribute("aria-expanded")).toBe("false");
    expect(document.querySelector(".quick-reply-box")).toBeNull();

    await act(async () => trigger!.click());
    expect(document.querySelector(".quick-reply-box")).not.toBeNull();
    const collapseBtn = document.querySelector<HTMLButtonElement>(
      "[data-quick-reply-collapse]",
    );
    expect(collapseBtn?.textContent).toContain("收起");

    await act(async () => collapseBtn!.click());
    expect(document.querySelector(".quick-reply-box")).toBeNull();

    await act(async () =>
      document
        .querySelector<HTMLButtonElement>("[data-quick-reply-trigger]")!
        .click(),
    );
    const textarea = document.querySelector<HTMLTextAreaElement>("textarea")!;
    await act(async () => {
      textarea.dispatchEvent(
        new KeyboardEvent("keydown", { key: "Escape", bubbles: true }),
      );
    });
    expect(document.querySelector(".quick-reply-box")).toBeNull();

    await act(async () =>
      document
        .querySelector<HTMLButtonElement>("[data-quick-reply-trigger]")!
        .click(),
    );
    expect(document.querySelector(".quick-reply-box")).not.toBeNull();

    currentMail = makeMail("m-2", "张宁");
    await act(async () => rerender!());
    expect(document.querySelector(".quick-reply-box")).toBeNull();
    expect(document.querySelector("[data-quick-reply-trigger]")).not.toBeNull();
  });

  it("填入草稿时自动展开，底栏融合缩放条与双语按钮文案正常", async () => {
    const mail = makeMail("m-3");
    let open = false;
    rerender = () =>
      root.render(
        <div>
          <ZoomableReader
            className="reader-body"
            footerStart={
              !open && !quickText ? (
                <QuickReplyTrigger
                  mail={mail}
                  onExpand={() => {
                    open = true;
                    rerender?.();
                  }}
                />
              ) : undefined
            }
          >
            <div>正文</div>
          </ZoomableReader>
          <QuickReplyBox
            mail={mail}
            expanded={open}
            onExpandedChange={(next) => {
              open = next;
              rerender?.();
            }}
            hideCollapsedTrigger
          />
        </div>,
      );
    await act(async () => rerender!());

    expect(
      document.querySelector(".reader-zoom.has-footer-start"),
    ).not.toBeNull();
    expect(document.querySelector(".quick-reply-wrap")).toBeNull();
    expect(
      document.querySelector("[data-quick-reply-trigger]")?.textContent,
    ).toContain("快速回复");

    setCurrentLanguage("en-US");
    await act(async () => rerender!());
    expect(
      document.querySelector("[data-quick-reply-trigger]")?.textContent,
    ).toContain("Quick reply");

    quickText = "AI draft reply";
    await act(async () => rerender!());
    expect(document.querySelector(".reader-zoom.has-footer-start")).toBeNull();
    expect(document.querySelector(".quick-reply-box")).not.toBeNull();
    expect(document.querySelector<HTMLTextAreaElement>("textarea")?.value).toBe(
      "AI draft reply",
    );
  });
});
