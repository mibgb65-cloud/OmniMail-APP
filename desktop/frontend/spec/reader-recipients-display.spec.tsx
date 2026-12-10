import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { RecipientInputRow } from "../src/components/compose/RecipientInputRow";
import { ReaderThreadCard } from "../src/components/mail/reader/ReaderThreadCard";
import { INBOX_PRIMARY_MAILS } from "../src/data/mails/inboxPrimary";
import { INITIAL_SETTINGS } from "../src/data/settingsDefaults";
import { setCurrentLanguage } from "../src/i18n";
import { buildBrowserReplyDraft } from "../src/state/composeDraftHelpers";
import type { ThreadMessage } from "../src/types/mail";

vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({
    workspace: {
      activeProfileId: "personal",
      settings: INITIAL_SETTINGS,
      setOverlay: vi.fn(),
    },
    mailStore: { toggleStar: vi.fn() },
    composeStore: {
      openNewCompose: vi.fn(),
      openPrefilledCompose: vi.fn(),
      updateDraft: vi.fn(),
    },
    toastStore: { pushToast: vi.fn() },
  }),
}));

let root: Root;
const origRO = globalThis.ResizeObserver;

function makeMail(overrides: Partial<ThreadMessage> = {}) {
  const base = INBOX_PRIMARY_MAILS[0]!;
  const msg: ThreadMessage = {
    id: "msg-1",
    senderName: "林知夏",
    senderEmail: "zhixia@studio.example",
    recipients: "陆星河 <xinghe@studio.example>",
    timeText: "10:30",
    bodyParagraphs: ["正文段落"],
    ...overrides,
  };
  return {
    msg,
    mail: {
      ...base,
      recipients: msg.recipients,
      cc: msg.cc,
      bcc: msg.bcc,
      messages: [msg],
    },
  };
}

beforeEach(() => {
  setCurrentLanguage("zh-CN");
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

it("单收件人邮件默认展示简洁详情按钮，展开后完整显示收件人且无单行省略截断", async () => {
  const { mail, msg } = makeMail();
  await act(async () =>
    root.render(
      <ReaderThreadCard
        mail={mail}
        msg={msg}
        theme="light"
        htmlThemeMode="adaptive"
        isLatest
        isExpanded
        onExpand={vi.fn()}
      />,
    ),
  );
  const toggle = document.querySelector<HTMLButtonElement>(
    ".reader-recipient-toggle",
  )!;
  expect(toggle.classList.contains("has-count")).toBe(false);
  expect(toggle.textContent).toBe("详情");

  await act(async () => toggle.click());
  expect(toggle.getAttribute("aria-expanded")).toBe("true");
  expect(toggle.textContent).toContain("收起详情");
  const toRow = document.querySelector("[data-header-field='to']")!;
  expect(toRow.textContent).toContain("陆星河");
  expect(toRow.textContent).toContain("<xinghe@studio.example>");
  expect(toRow.querySelector(".truncate")).toBeNull();
});

it("百人级 To/Cc/Bcc 邮件支持 +N 展开与收起、限高滚动并兼容中英双语", async () => {
  const { mail, msg } = makeMail({
    recipients: Array.from({ length: 120 }, (_, i) =>
      i === 1
        ? `"Doe, John" <member2@corp.example>`
        : `同事${i + 1} <member${i + 1}@corp.example>`,
    ).join(", "),
    cc: Array.from(
      { length: 15 },
      (_, i) => `抄送${i + 1} <cc${i + 1}@corp.example>`,
    ).join(", "),
    bcc: Array.from({ length: 4 }, (_, i) => `audit${i + 1}@corp.example`).join(
      ", ",
    ),
  });
  const renderCard = () =>
    root.render(
      <ReaderThreadCard
        mail={mail}
        msg={msg}
        theme="dark"
        htmlThemeMode="adaptive"
        isLatest={false}
        isExpanded
        onExpand={vi.fn()}
      />,
    );

  await act(async () => renderCard());
  const toggle = document.querySelector<HTMLButtonElement>(
    ".reader-recipient-toggle",
  )!;
  expect(toggle.textContent).toContain("+138 人 · 展开");

  await act(async () => toggle.click());
  expect(document.querySelector(".reader-detail-headers-scroll")).toBeTruthy();
  const toChips = document.querySelectorAll(
    "[data-header-field='to'] .reader-recipient-chip",
  );
  expect(toChips.length).toBe(120);
  expect(
    document.querySelectorAll("[data-header-field='cc'] .reader-recipient-chip")
      .length,
  ).toBe(15);
  expect(
    document.querySelectorAll(
      "[data-header-field='bcc'] .reader-recipient-chip",
    ).length,
  ).toBe(4);
  expect(toChips[1]?.textContent).toContain("Doe, John");
  expect(toChips[119]?.textContent).toContain("member120@corp.example");

  setCurrentLanguage("en-US");
  await act(async () => renderCard());
  expect(toggle.textContent).toContain("Hide details");
  await act(async () => toggle.click());
  expect(toggle.textContent).toContain("+138 more");
});

it("写信收件人栏支持多地址批量粘贴拆分，且全部回复不拆碎带逗号显示名", async () => {
  const onChange = vi.fn();
  await act(async () =>
    root.render(
      <RecipientInputRow
        label="收件人"
        values={["first@corp.example"]}
        contacts={[]}
        onChange={onChange}
      />,
    ),
  );
  const input = document.querySelector(".recipient-chips input")!;
  const pasteEvt = new Event("paste", { bubbles: true, cancelable: true });
  Object.defineProperty(pasteEvt, "clipboardData", {
    value: {
      getData: () => `"Doe, John" <john@corp.example>; s2@corp.example`,
    },
  });
  await act(async () => {
    input.dispatchEvent(pasteEvt);
  });
  expect(onChange).toHaveBeenCalledWith([
    "first@corp.example",
    `"Doe, John" <john@corp.example>`,
    "s2@corp.example",
  ]);
  const { mail } = makeMail({
    cc: `"Doe, John" <john@corp.example>, alice@corp.example`,
  });
  expect(buildBrowserReplyDraft(mail, "reply-all", true).cc).toEqual([
    `"Doe, John" <john@corp.example>`,
    "alice@corp.example",
  ]);
});
