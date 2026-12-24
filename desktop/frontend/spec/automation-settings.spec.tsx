import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { SettingsModal } from "../src/components/settings/SettingsModal";
import { setCurrentLanguage } from "../src/i18n";

const app = vi.hoisted(() => ({
  workspace: {
    activeProfileId: "test",
    accounts: [],
    rules: [],
    setOverlay: vi.fn(),
  },
  updateStore: { buildInfo: { channel: "stable", version: "1.0.0" } },
  mcpStore: { status: {} },
}));

vi.mock("../src/state/AppContext", () => ({ useApp: () => app }));

let root: Root;
beforeEach(() => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  vi.stubGlobal(
    "ResizeObserver",
    class {
      observe() {}
      disconnect() {}
    },
  );
  setCurrentLanguage("zh-CN");
  root = createRoot(document.body.appendChild(document.createElement("div")));
});
afterEach(async () => {
  await act(async () => root.unmount());
  document.body.replaceChildren();
  vi.unstubAllGlobals();
});

function expectPage(title: string) {
  const headings = document.querySelectorAll('[role="dialog"] h2');
  expect([...headings].map((h) => h.textContent)).toEqual([title]);
  expect(
    document.querySelectorAll('button[aria-label="关闭设置"]'),
  ).toHaveLength(1);
}

async function click(label: string) {
  const button = [...document.querySelectorAll("button")].find(
    (item) =>
      item.getAttribute("aria-label") === label ||
      item.textContent?.trim() === label,
  );
  expect(button, label).toBeDefined();
  await act(async () => button!.click());
}

it("从收件规则切换到自动化、新建和返回时始终只有一个页头及关闭入口", async () => {
  await act(async () => root.render(<SettingsModal initialTab="rules" />));
  expectPage("收件规则");
  const links = document.querySelectorAll(
    ".settings-nav .nav-item, .settings-nav-footer",
  );
  expect(links.length).toBeGreaterThan(0);
  for (const link of links) expect(link.querySelector("svg, img")).toBeTruthy();
  expect(
    document.querySelector(".settings-section-tabs :is(svg, img)"),
  ).toBeNull();
  for (const card of document.querySelectorAll(
    ".settings-tab-stage .settings-card",
  )) {
    expect(
      card.querySelector("h3.settings-section-title")?.textContent,
    ).toBeTruthy();
  }
  await click("自动化");
  expectPage("自动化");
  await click("新建任务");
  expectPage("新建任务");
  await click("返回");
  expectPage("自动化");
  await click("关闭设置");
  expect(app.workspace.setOverlay).toHaveBeenCalledWith({ type: "none" });
});

it("从通知直达运行记录可以返回任务列表并重新打开历史", async () => {
  await act(async () =>
    root.render(<SettingsModal initialTab="automation" automationHistory />),
  );
  expectPage("运行记录");
  await click("返回");
  expectPage("自动化");
  await click("运行记录");
  expectPage("运行记录");
});

it("设置打开时接管 Tab 顺序，关闭后把焦点还给打开前的搜索框", async () => {
  const search = document.body.appendChild(document.createElement("input"));
  search.focus();
  await act(async () => root.render(<SettingsModal initialTab="rules" />));
  const dialog = document.querySelector<HTMLElement>(".settings-shell")!;
  const first = dialog.querySelector("input")!;
  expect(document.activeElement).toBe(first);
  function tab(shiftKey = false) {
    const event = new KeyboardEvent("keydown", {
      key: "Tab",
      shiftKey,
      bubbles: true,
      cancelable: true,
    });
    document.activeElement!.dispatchEvent(event);
    expect(event.defaultPrevented).toBe(true);
  }
  tab(true);
  expect(dialog.contains(document.activeElement)).toBe(true);
  expect(document.activeElement).not.toBe(first);
  tab();
  expect(document.activeElement).toBe(first);
  await act(async () => root.render(null));
  expect(document.activeElement).toBe(search);
});
