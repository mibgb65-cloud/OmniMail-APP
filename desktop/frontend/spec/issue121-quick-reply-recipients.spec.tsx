import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { composeRecipientOrCalendarIssue } from "../src/components/compose/ComposeCalendarCard";
import { QuickReplyBox } from "../src/components/mail/reader/QuickReplyBox";
import { INITIAL_ACCOUNTS } from "../src/data/accounts";
import { INBOX_PRIMARY_MAILS } from "../src/data/mails/inboxPrimary";
import { INITIAL_SETTINGS } from "../src/data/settingsDefaults";
import { setCurrentLanguage } from "../src/i18n";
import { buildBrowserReplyDraft } from "../src/state/composeDraftHelpers";
import type { MailItem } from "../src/types/mail";
import type { ComposeDraftState } from "../src/types/settings";

const [mockSend, mockOpenReply] = [vi.fn(), vi.fn()];
let [quickText, rerender]: [string, (() => void) | null] = ["", null];
let root: Root;
const origRO = globalThis.ResizeObserver;

vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({
    viewport: "wide",
    workspace: { accounts: INITIAL_ACCOUNTS, settings: INITIAL_SETTINGS },
    composeStore: {
      get quickReplyText() {
        return quickText;
      },
      setQuickReplyText: (next: string) => {
        quickText = next;
        rerender?.();
      },
      openReplyCompose: mockOpenReply,
    },
    sendMailWithUndo: mockSend,
    requestAiAction: vi.fn(),
  }),
}));

const makeMail = (over: Partial<MailItem> = {}): MailItem => ({
  ...INBOX_PRIMARY_MAILS[0]!,
  id: "mail-121",
  accountId: INITIAL_ACCOUNTS[0]!.id,
  senderName: "系统通知",
  senderEmail: "alice@example.com",
  replyTo: undefined,
  rawHeaders: undefined,
  subject: "测试主题",
  ...over,
});

const makeDraft = (to: string[]): ComposeDraftState => ({
  id: "d-1",
  mode: "reply",
  minimized: false,
  accountId: INITIAL_ACCOUNTS[0]!.id,
  lockedAccount: true,
  to,
  cc: [],
  bcc: [],
  showCcBcc: false,
  subject: "Re: Test",
  body: "Hello",
  attachments: [],
  savedAt: "10:00",
});

function setField(el: HTMLInputElement | HTMLTextAreaElement, value: string) {
  const proto = (
    el instanceof HTMLTextAreaElement ? HTMLTextAreaElement : HTMLInputElement
  ).prototype;
  Object.getOwnPropertyDescriptor(proto, "value")?.set?.call(el, value);
  el.dispatchEvent(new Event("input", { bubbles: true }));
}

const findBtn = (label: string) =>
  Array.from(document.querySelectorAll("button")).find((b) =>
    b.textContent?.includes(label),
  )!;

const clickBtn = (label: string) => act(async () => findBtn(label).click());
const setTextarea = (value: string) =>
  act(async () => setField(document.querySelector("textarea")!, value));
const mountBox = async (mail: MailItem) => {
  rerender = () => root.render(<QuickReplyBox mail={mail} />);
  await act(async () => rerender!());
};

beforeEach(() => {
  setCurrentLanguage("zh-CN");
  quickText = "";
  rerender = null;
  mockSend.mockReset();
  mockOpenReply.mockReset();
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

describe("Issue #121 快速回复与完整回复收件人校验", () => {
  it("共享 Reply-To 解析并拦截无效收件人草稿", () => {
    const rtMail = makeMail({
      senderEmail: "noreply@corp.com",
      rawHeaders: "Reply-To: Support <support@corp.com>\r\n",
    });
    expect(buildBrowserReplyDraft(rtMail, "reply", true).to).toEqual([
      "Support <support@corp.com>",
    ]);
    const bad = makeMail({
      senderEmail: "noreply",
      rawHeaders: "Reply-To: <>",
    });
    expect(buildBrowserReplyDraft(bad, "reply", true).to).toEqual([]);
    expect(composeRecipientOrCalendarIssue(makeDraft([]))).toBe(
      "toasts.addRecipientFirst",
    );
    expect(composeRecipientOrCalendarIssue(makeDraft(["系统 <>"]))).toBe(
      "compose.invalidRecipientAddress",
    );
    expect(
      composeRecipientOrCalendarIssue(makeDraft(["alice@corp.com"])),
    ).toBeUndefined();
  });
  it("QuickReplyBox 默认折叠为按钮，展开后展示 Reply-To 并按该目标地址发送", async () => {
    await mountBox(
      makeMail({
        senderEmail: "noreply@corp.com",
        replyTo: "Support <support@corp.com>",
      }),
    );
    expect(document.querySelector("textarea")).toBeNull();
    await clickBtn("快速回复");
    const bar = document.querySelector("[data-quick-reply-target='valid']");
    expect(bar?.textContent).toContain("Support <support@corp.com>");
    expect(bar?.textContent).toContain("指定回复地址");
    await setTextarea("收到，马上处理");
    await clickBtn("发送");
    expect(mockSend).toHaveBeenCalledWith(
      expect.objectContaining({
        to: ["Support <support@corp.com>"],
        body: "收到，马上处理",
      }),
    );
    expect(document.querySelector("textarea")).toBeNull();
  });

  it("无效地址时内联告警并阻断提交，支持行内修正、完整回复保留正文与英文文案", async () => {
    const badMail = makeMail({ senderEmail: "", rawHeaders: "Reply-To: bad" });
    await mountBox(badMail);
    await clickBtn("快速回复");
    const sel = "[data-quick-reply-target='invalid']";
    expect(document.querySelector(sel)?.textContent).toContain(
      "原邮件缺少有效回复地址",
    );
    await setTextarea("已写好的回复草稿");
    expect(findBtn("发送").disabled).toBe(true);
    await clickBtn("完整回复");
    expect(mockOpenReply).toHaveBeenCalledWith(
      badMail,
      "reply",
      INITIAL_SETTINGS.lockReplyToOriginalAccount,
      { body: "已写好的回复草稿", prefillTo: undefined },
    );
    await clickBtn("快速回复");
    await setTextarea("修正地址后发送");
    await clickBtn("填写收件人");
    const input = document.querySelector<HTMLInputElement>("input")!;
    await act(async () => setField(input, "bad-email"));
    await clickBtn("确定");
    expect(
      document.querySelector(".quick-reply-target-error")?.textContent,
    ).toContain("bad-email");
    expect(mockSend).not.toHaveBeenCalled();
    await act(async () => setField(input, "fixed@corp.com"));
    await clickBtn("确定");
    expect(findBtn("发送").disabled).toBe(false);
    await clickBtn("发送");
    expect(mockSend).toHaveBeenCalledWith(
      expect.objectContaining({
        to: ["fixed@corp.com"],
        body: "修正地址后发送",
      }),
    );
    setCurrentLanguage("en-US");
    await act(async () => rerender!());
    await clickBtn("Quick reply");
    expect(document.querySelector(sel)?.textContent).toContain(
      "No valid reply address",
    );
  });
});
