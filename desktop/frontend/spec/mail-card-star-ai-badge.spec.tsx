import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { MailCard } from "../src/components/mail/MailCard";
import { INITIAL_SETTINGS } from "../src/data/settingsDefaults";
import { setCurrentLanguage } from "../src/i18n";
import type { MailItem } from "../src/types/mail";

vi.mock("../src/services/otpApi", () => ({ otpApi: { copy: vi.fn() } }));
vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({
    workspace: {
      activeProfileId: "personal",
      settings: INITIAL_SETTINGS,
    },
  }),
}));

let root: Root;

function createFixtureMail(overrides: Partial<MailItem> = {}): MailItem {
  return {
    id: "m-openpencil",
    accountId: "acc-qq",
    provider: "qq",
    accountTag: "QQ 邮箱",
    folder: "inbox",
    senderName: "Arlo",
    senderEmail: "mimanchi@muse.ai",
    avatarTone: "blue",
    avatarText: "A",
    recipients: "1915992742@qq.com",
    subject: "OpenPencil 有新版本: v0.18.0（正式版）",
    snippet: "宝宝，OpenPencil 发布了 v0.18.0 正式版（稳定版）",
    timeText: "10:59",
    fullTimeText: "12月7日 10:59",
    unread: false,
    starred: true,
    labels: [],
    attachments: [],
    messages: [],
    ...overrides,
  };
}

beforeEach(() => {
  setCurrentLanguage("zh-CN");
  document.body.innerHTML = "<div id='mount'></div>";
  root = createRoot(document.getElementById("mount")!);
});

afterEach(async () => {
  setCurrentLanguage("zh-CN");
  await act(async () => root.unmount());
});

it("将 AI 已摘要左置与来源标签归组，不再遮蔽右下角星标或附件胶囊，且点星标不误触打开邮件", async () => {
  const onSelect = vi.fn();
  const onToggleStar = vi.fn();
  const onContextMenu = vi.fn();
  const mail = createFixtureMail({
    starred: true,
    attachments: [
      {
        id: "att-1",
        name: "release-notes.pdf",
        ext: "PDF",
        sizeText: "1.2 MB",
        sizeBytes: 1_258_291,
        kind: "pdf",
        status: "ready",
      },
      {
        id: "att-2",
        name: "changelog.zip",
        ext: "ZIP",
        sizeText: "4.0 MB",
        sizeBytes: 4_194_304,
        kind: "zip",
        status: "ready",
      },
    ],
  });

  await act(async () =>
    root.render(
      <MailCard
        mail={mail}
        summarized
        compact={false}
        selected={false}
        checked={false}
        selectionMode={false}
        onSelect={onSelect}
        onToggleCheck={vi.fn()}
        onToggleStar={onToggleStar}
        onContextMenu={onContextMenu}
      />,
    ),
  );

  // 1. 左侧标签区同时包含邮箱来源与 AI 已摘要微胶囊
  const leftTags = document.querySelector<HTMLElement>(".mail-card-tags")!;
  expect(leftTags).not.toBeNull();
  expect(leftTags.querySelector(".source-tag")?.textContent).toBe("QQ 邮箱");
  expect(leftTags.querySelector(".mail-summary-badge")?.textContent).toContain(
    "AI 摘要",
  );

  // 2. 右侧元信息区同时展示附件数量胶囊与独立点亮态星标按钮，零互斥遮蔽
  const rightMeta = document.querySelector<HTMLElement>(
    ".mail-card-meta-right",
  )!;
  expect(rightMeta.querySelector(".mail-summary-badge")).toBeNull();
  expect(rightMeta.querySelector(".mail-meta-pill")?.textContent).toContain(
    "2 个附件",
  );
  const starBtn = rightMeta.querySelector<HTMLButtonElement>(
    ".mail-card-star-btn",
  )!;
  expect(starBtn).not.toBeNull();
  expect(starBtn.classList.contains("is-starred")).toBe(true);
  expect(starBtn.getAttribute("aria-pressed")).toBe("true");
  expect(starBtn.getAttribute("aria-label")).toBe("取消星标");

  // 3. 点击卡片右下角星标仅切换星标，不冒泡触发卡片打开
  await act(async () => starBtn.click());
  expect(onToggleStar).toHaveBeenCalledOnce();
  expect(onSelect).not.toHaveBeenCalled();

  const more = document.querySelector<HTMLButtonElement>(".mail-card-more")!;
  await act(async () => more.click());
  expect(onContextMenu).toHaveBeenCalledOnce();
  expect(onSelect).not.toHaveBeenCalled();
});

it("在英文紧凑模式与未传入星标回调的只读场景下保持左右分区清晰与星标可见", async () => {
  setCurrentLanguage("en-US");
  const mail = createFixtureMail({
    starred: true,
    attachments: [
      {
        id: "att-1",
        name: "deck.pdf",
        ext: "PDF",
        sizeText: "800 KB",
        sizeBytes: 819_200,
        kind: "pdf",
        status: "ready",
      },
    ],
  });

  await act(async () =>
    root.render(
      <MailCard
        mail={mail}
        summarized
        compact
        selected
        checked={false}
        selectionMode={false}
        onSelect={vi.fn()}
        onToggleCheck={vi.fn()}
        onContextMenu={vi.fn()}
      />,
    ),
  );

  expect(
    document.querySelector(".mail-card-tags .mail-summary-badge")?.textContent,
  ).toContain("AI Summary");
  expect(
    document.querySelector(".mail-card-meta-right .mail-meta-pill")
      ?.textContent,
  ).toContain("PDF");
  expect(
    document.querySelector(".mail-card-meta-right .mail-card-star-indicator"),
  ).not.toBeNull();
});
