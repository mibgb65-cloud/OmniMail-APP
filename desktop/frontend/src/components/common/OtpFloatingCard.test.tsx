import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { INITIAL_SETTINGS } from "../../data/settingsDefaults";
import { setCurrentLanguage } from "../../i18n";
import type { MailOtpDetected } from "../../services/otpApi";
import type { MailItem } from "../../types/mail";
import { MailCard } from "../mail/MailCard";
import { OtpFloatingCard } from "./OtpFloatingCard";

const copy = vi.hoisted(() => vi.fn());
vi.mock("../../services/otpApi", () => ({ otpApi: { copy } }));
vi.mock("../../state/AppContext", () => ({
  useApp: () => ({
    workspace: {
      activeProfileId: "personal",
      settings: { ...INITIAL_SETTINGS, otpExtractEnabled: true },
    },
  }),
}));

let root: Root;
function event(expires = 5 * 60_000): MailOtpDetected {
  return {
    profileId: "personal",
    accountId: "account",
    mailId: "mail",
    autoCopied: false,
    otp: {
      code: "482910",
      issuer: "Example",
      source: "clairic",
      confidence: 0.999,
      expiresAtUnixMs: Date.now() + expires,
      extractedAtMs: Date.now(),
    },
  };
}
function buttons() {
  return [...document.querySelectorAll("button")];
}
beforeEach(() => {
  vi.useFakeTimers();
  copy.mockReset().mockResolvedValue({ markedRead: true });
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  setCurrentLanguage("zh-CN");
  document.body.innerHTML = "<div id='mount'></div>";
  root = createRoot(document.getElementById("mount")!);
});
afterEach(async () => {
  await act(async () => root.unmount());
  vi.useRealTimers();
});

it("浮层分组显示、调用后端复制与标已读，并可用 Escape 关闭", async () => {
  const onDismiss = vi.fn();
  await act(async () =>
    root.render(
      <OtpFloatingCard
        event={event()}
        markRead
        onDismiss={onDismiss}
        onOpen={vi.fn()}
      />,
    ),
  );
  expect(document.querySelector("code")?.textContent).toBe("482 910");
  await act(async () =>
    buttons()
      .find((b) => b.textContent === "复制并标为已读")!
      .click(),
  );
  expect(copy).toHaveBeenCalledWith({
    profileId: "personal",
    accountId: "account",
    mailId: "mail",
  });
  expect(document.querySelector("[role=status]")?.textContent).toContain(
    "✓ 已复制并标为已读",
  );
  await act(async () =>
    document.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape" })),
  );
  await act(async () => vi.advanceTimersByTime(220));
  expect(onDismiss).toHaveBeenCalledOnce();
});

it("列表项独立复制不选中邮件；过期后置灰并禁用复制", async () => {
  const onSelect = vi.fn();
  const mail: MailItem = {
    id: "mail",
    accountId: "account",
    accountTag: "T",
    provider: "imap",
    folder: "inbox",
    senderName: "Example",
    senderEmail: "sender@example.test",
    avatarTone: "blue",
    avatarText: "E",
    recipients: "",
    subject: "测试",
    snippet: "",
    timeText: "10:00",
    fullTimeText: "10:00",
    unread: true,
    starred: false,
    labels: [],
    attachments: [],
    messages: [],
    otp: event(1200).otp,
  };
  await act(async () =>
    root.render(
      <MailCard
        mail={mail}
        summarized={false}
        compact={false}
        selected={false}
        checked={false}
        selectionMode={false}
        onSelect={onSelect}
        onToggleCheck={vi.fn()}
        onContextMenu={vi.fn()}
      />,
    ),
  );
  expect(document.querySelector("code")?.textContent).toBe("482910");
  await act(async () =>
    buttons()
      .find((b) => b.textContent === "复制")!
      .click(),
  );
  expect(copy).toHaveBeenCalledOnce();
  expect(onSelect).not.toHaveBeenCalled();
  await act(async () => vi.advanceTimersByTime(2000));
  expect(
    document.querySelector(".otp-list")?.getAttribute("data-expired"),
  ).toBe("true");
  expect(document.body.textContent).toContain("已过期");
  expect(buttons().some((b) => b.textContent === "复制")).toBe(false);
});
