import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { ReaderThread } from "../src/components/mail/reader/ReaderThread";
import { INITIAL_MAILS } from "../src/data/mails";
import { buildBrowserReplyDraft } from "../src/state/composeDraftHelpers";

const settings = { theme: "light", threadOrder: "desc" };
const toggleStar = vi.fn();
vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({
    workspace: { settings },
    mailStore: { toggleStar },
    composeStore: {},
  }),
}));
vi.mock("../src/components/mail/translation/TranslationContext", () => ({
  useTranslation: () => ({ mode: "original" }),
}));

const mail = {
  ...INITIAL_MAILS[0],
  id: "middle",
  messages: ["oldest", "middle", "newest"].map((id) => ({
    id,
    senderName: id,
    senderEmail: "sender@example.test",
    recipients: "reader@example.test",
    timeText: "10:00",
    bodyParagraphs: ["Body " + id],
    // 旧版详情仅把末条标为展开，仍应遵循用户选中的邮件。
    collapsed: id !== "newest",
  })),
};
let root: Root;
beforeEach(() => {
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  root = createRoot(document.body.appendChild(document.createElement("div")));
  vi.stubGlobal(
    "ResizeObserver",
    class {
      observe() {}
      unobserve() {}
      disconnect() {}
    },
  );
  toggleStar.mockClear();
});
afterEach(() => {
  act(() => root.unmount());
  document.body.replaceChildren();
  vi.unstubAllGlobals();
});

it.each(["asc", "desc"])(
  "会话按 %s 排列时仅展开所选正文，详情与星标指向同一封",
  (order) => {
    settings.threadOrder = order;
    const select = (id: string) =>
      act(() =>
        root.render(
          <ReaderThread
            key={id}
            selectedMail={{ ...mail, id }}
            htmlThemeMode="adaptive"
          />,
        ),
      );
    select("middle");
    const cards = document.querySelectorAll<HTMLElement>(".thread-card");
    expect(cards[0].querySelector("strong")?.textContent).toBe(
      order === "asc" ? "oldest" : "newest",
    );
    expect(document.querySelectorAll(".thread-body")).toHaveLength(1);
    expect(cards[1].querySelector(".thread-body")?.textContent).toBe(
      "Body middle",
    );
    act(() =>
      cards[1].querySelector<HTMLButtonElement>(".thread-star-btn")!.click(),
    );
    expect(toggleStar).toHaveBeenCalledWith(["middle"]);
    act(() =>
      cards[1]
        .querySelector<HTMLButtonElement>(".reader-recipient-toggle")!
        .click(),
    );
    expect(
      cards[1].querySelector(".thread-detail-headers")?.textContent,
    ).toContain("middle");
    act(() => cards[0].click());
    expect(document.querySelectorAll(".thread-body")).toHaveLength(2);
    select("oldest");
    expect(document.querySelectorAll(".thread-body")).toHaveLength(1);
    expect(document.querySelector(".thread-body")?.textContent).toBe(
      "Body oldest",
    );
  },
);

it("历史邮件的卡片头可反复展开和收起正文", () => {
  act(() =>
    root.render(<ReaderThread selectedMail={mail} htmlThemeMode="adaptive" />),
  );
  const card = document.querySelector<HTMLElement>(
    ".thread-card:not([aria-current])",
  )!;
  const head = card.querySelector<HTMLElement>(".thread-card-head")!;
  expect(card.querySelector(".thread-body")).toBeNull();
  act(() => head.click());
  const body = card.querySelector<HTMLElement>(".thread-body p")!;
  act(() => body.click());
  expect(card.contains(body)).toBe(true);
  act(() => head.click());
  expect(card.querySelector(".thread-body")).toBeNull();
  const toggle = card.querySelector<HTMLButtonElement>(".thread-toggle-btn")!;
  expect(toggle.getAttribute("aria-expanded")).toBe("false");
  act(() => toggle.click());
  expect(toggle.getAttribute("aria-expanded")).toBe("true");
  expect(card.querySelector(".thread-body")).toBeTruthy();
  expect(document.querySelectorAll(".thread-body")).toHaveLength(2);
});

it("选中的邮件也可以收起，仍保留选中标记", () => {
  act(() =>
    root.render(<ReaderThread selectedMail={mail} htmlThemeMode="adaptive" />),
  );
  const card = document.querySelector<HTMLElement>(
    '.thread-card[aria-current="true"]',
  )!;
  act(() => card.querySelector<HTMLElement>(".thread-card-head")!.click());
  expect(card.querySelector(".thread-body")).toBeNull();
  expect(card.getAttribute("aria-current")).toBe("true");
  act(() => card.querySelector<HTMLButtonElement>(".thread-star-btn")!.click());
  expect(toggleStar).toHaveBeenCalledWith(["middle"]);
  expect(card.querySelector(".thread-body")).toBeNull();
  act(() =>
    card.querySelector<HTMLButtonElement>(".thread-toggle-btn")!.click(),
  );
  expect(card.querySelector(".thread-body")?.textContent).toBe("Body middle");
});

it("单封邮件一直显示正文，标题栏不提供折叠操作", () => {
  const single = { ...mail, messages: [mail.messages[1]] };
  act(() =>
    root.render(
      <ReaderThread selectedMail={single} htmlThemeMode="adaptive" />,
    ),
  );
  expect(document.querySelector(".thread-toggle-btn")).toBeNull();
  act(() => document.querySelector<HTMLElement>(".thread-card-head")!.click());
  expect(document.querySelector(".thread-body")?.textContent).toBe(
    "Body middle",
  );
});

it("转发引用与选中邮件一致，兼容旧演示数据的独立正文 ID", () => {
  const forward = buildBrowserReplyDraft(mail, "forward", false);
  expect(forward.body).toContain("Body middle");
  expect(forward.body).not.toContain("Body newest");
  const legacy = buildBrowserReplyDraft(
    { ...mail, id: "demo" },
    "forward",
    false,
  );
  expect(legacy.body).toContain("Body newest");
});

it("回复所有使用有效 Reply-To，跨收件人与抄送去重并排除本人和密送", () => {
  const source = {
    ...mail,
    replyTo: '"Doe, John" <john@example.org>',
    recipients: "Me <me@example.org>，team@example.org；bad",
    cc: "JOHN@example.org, Alias <team@example.org>, cc@example.org",
    bcc: "hidden@example.org",
  };
  const draft = buildBrowserReplyDraft(
    source,
    "reply-all",
    true,
    undefined,
    "ME@example.org",
  );
  expect(draft.to).toEqual([
    '"Doe, John" <john@example.org>',
    "team@example.org",
  ]);
  expect(draft.cc).toEqual(["cc@example.org"]);
  expect(draft.bcc).toEqual([]);
  expect(draft.showCcBcc).toBe(true);
});
