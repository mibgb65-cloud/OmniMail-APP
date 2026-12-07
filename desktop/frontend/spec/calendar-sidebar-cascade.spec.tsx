import { readFileSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { CalendarSidebar } from "../src/components/calendar/CalendarSidebar";
import { setCurrentLanguage } from "../src/i18n";
import type { EmailAccount } from "../src/types/account";

const mockAccounts: EmailAccount[] = Array.from({ length: 6 }, (_, idx) => ({
  id: `acc-${idx + 1}`,
  name: idx === 0 ? "QQ" : `Gmail ${idx}`,
  shortTag: idx === 0 ? "QQ" : `Gmail ${idx}`,
  email: `user${idx + 1}@example.com`,
  provider: idx === 0 ? "qq" : "gmail",
  providerLabel: idx === 0 ? "QQ" : "Gmail",
  authMode: "app-password",
  status: "connected",
  unreadCount: 0,
  lastSyncedAt: "刚刚",
  senderName: "User",
  replyTo: "",
  signature: "",
  imap: { host: "imap.example.com", port: 993, security: "SSL/TLS" },
  smtp: { host: "smtp.example.com", port: 465, security: "SSL/TLS" },
  imapIdle: true,
  offlineWindowDays: 90,
  isDefault: idx === 0,
  sendMode: "smtp",
  protocol: "imap",
  hasCredential: true,
  indexedEmails: 0,
  storageMb: 0,
  attachmentCacheMb: 0,
}));

vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({
    workspace: { accounts: mockAccounts },
    composeStore: { openNewCompose: vi.fn() },
  }),
}));

let root: Root;

beforeEach(() => {
  setCurrentLanguage("zh-CN");
  Object.assign(globalThis, {
    ResizeObserver: class {
      observe() {}
      unobserve() {}
      disconnect() {}
    },
  });
  document.body.innerHTML = "<div id='mount'></div>";
  root = createRoot(document.getElementById("mount")!);
});

afterEach(async () => {
  await act(async () => root.unmount());
});

it("全局基础样式早于 App 导入且 fade-scroll 采用零权重 :where 回退，永不吞没日历侧栏 --scroll-padding", () => {
  const rootDir = path.resolve(
    path.dirname(fileURLToPath(import.meta.url)),
    "..",
  );
  const mainTsx = readFileSync(path.join(rootDir, "src", "main.tsx"), "utf8");
  const fadeIdx = mainTsx.indexOf("./styles/fade-scroll.css");
  const btnIdx = mainTsx.indexOf("./styles/buttons.css");
  const appIdx = mainTsx.indexOf('import App from "./App"');
  expect(fadeIdx).toBeGreaterThan(0);
  expect(btnIdx).toBeGreaterThan(0);
  expect(appIdx).toBeGreaterThan(fadeIdx);
  expect(appIdx).toBeGreaterThan(btnIdx);

  const fadeCss = readFileSync(
    path.join(rootDir, "src", "styles", "fade-scroll.css"),
    "utf8",
  );
  expect(fadeCss).toMatch(/:where\(\.fade-scroll\)/);
  expect(fadeCss).not.toMatch(
    /(?:^|\n)\.fade-scroll\s*\{[^}]*--scroll-padding\s*:/,
  );
  expect(fadeCss).toMatch(/padding:\s*var\(--scroll-padding,\s*0\)/);
  expect(fadeCss).toMatch(/gap:\s*var\(--scroll-gap,\s*0\)/);
});

it("日历侧栏在全图层开启时隐藏置灰复位词，隐藏任意图层后浮现可点『全部开启』，且区分普通邮箱与固定智能图层", async () => {
  const onHidden = vi.fn();
  const day = new Date(2026, 11, 7, 10);

  await act(async () =>
    root.render(
      <CalendarSidebar
        day={day}
        onDay={vi.fn()}
        items={[]}
        visible={[]}
        hidden={[]}
        onHidden={onHidden}
        onSelect={vi.fn()}
        canCreateLocal
        onOpenLocalNote={vi.fn()}
      />,
    ),
  );

  // 1. 全部开启时，不显示无意义的禁用灰字“全部开启”
  expect(document.querySelector(".cal-link-action")).toBeNull();
  // 2. 邮箱图层与底部 AI/本地固定图层之间存在独立分隔区
  expect(
    document.querySelector(".cal-special-layer-list.has-divider"),
  ).not.toBeNull();

  // 3. 多邮箱折叠按钮支持展开/收起并旋转箭头状态
  const expandBtn = document.querySelector<HTMLButtonElement>(
    ".cal-expand-accounts-btn",
  )!;
  expect(expandBtn.getAttribute("aria-expanded")).toBe("false");
  expect(expandBtn.textContent).toContain("展开其余 2 个邮箱");
  await act(async () => expandBtn.click());
  expect(expandBtn.getAttribute("aria-expanded")).toBe("true");
  expect(
    expandBtn
      .querySelector(".cal-expand-chevron")
      ?.classList.contains("is-open"),
  ).toBe(true);

  // 4. 当存在已隐藏图层时，浮现可点击的“全部开启”并支持一键复位
  await act(async () =>
    root.render(
      <CalendarSidebar
        day={day}
        onDay={vi.fn()}
        items={[]}
        visible={[]}
        hidden={["acc-1"]}
        onHidden={onHidden}
        onSelect={vi.fn()}
        canCreateLocal
        onOpenLocalNote={vi.fn()}
      />,
    ),
  );
  const resetBtn =
    document.querySelector<HTMLButtonElement>(".cal-link-action")!;
  expect(resetBtn).not.toBeNull();
  expect(resetBtn.textContent).toBe("全部开启");
  await act(async () => resetBtn.click());
  expect(onHidden).toHaveBeenCalledWith([]);
});
