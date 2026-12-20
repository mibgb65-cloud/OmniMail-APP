import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { INITIAL_MAILS } from "../src/data/mails";
import { setCurrentLanguage } from "../src/i18n";
import { SidebarLabelSection } from "../src/components/shell/SidebarLabelSection";
import type { MailItem, MailLabel } from "../src/types/mail";

const state = vi.hoisted(() => ({
  mails: [] as MailItem[],
  labels: [] as MailLabel[],
  labelCounts: undefined as Record<string, number> | undefined,
  setScreen: vi.fn(),
  selectLabel: vi.fn(),
}));

vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({
    workspace: {
      screen: "mail",
      setScreen: state.setScreen,
    },
    mailStore: {
      mails: state.mails,
      labels: state.labels,
      labelCounts: state.labelCounts,
      activeLabelId: null,
      selectLabel: state.selectLabel,
    },
  }),
}));

const mailPage1: MailItem = {
  ...INITIAL_MAILS[0],
  id: "m-page-1",
  labels: ["lbl-1"],
};

const mailPage2: MailItem = {
  ...INITIAL_MAILS[0],
  id: "m-page-2",
  labels: ["lbl-1"],
};

let root: Root;

beforeEach(() => {
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  setCurrentLanguage("zh-CN");
  vi.clearAllMocks();
  state.labels = [{ id: "lbl-1", name: "项目", color: "#2563eb" }];
  state.mails = [mailPage1];
  state.labelCounts = { "lbl-1": 2 };
  root = createRoot(document.body.appendChild(document.createElement("div")));
});

afterEach(() => {
  act(() => {
    root.unmount();
    document.body.replaceChildren();
  });
});

it("侧栏标签计数使用完整作用域计数，加载第二页后保持恒定不跳变", () => {
  act(() => root.render(<SidebarLabelSection />));
  const countNode = () => document.querySelector(".sidebar-label-count");
  expect(countNode()?.textContent).toBe("2");

  // 模拟 loadMore 加载第二页后 mails 增长为 2 封，标签数字应始终保持 2 不跳变
  state.mails = [mailPage1, mailPage2];
  act(() => root.render(<SidebarLabelSection />));
  expect(countNode()?.textContent).toBe("2");
});

it("旧测试 Fixture 未提供 labelCounts 时仍平滑回退到已加载邮件计数", () => {
  state.labelCounts = undefined;
  state.mails = [mailPage1];
  act(() => root.render(<SidebarLabelSection />));
  expect(document.querySelector(".sidebar-label-count")?.textContent).toBe("1");
});

it("深色写信按钮绑定专用品牌蓝令牌且焦点环不被裁切", () => {
  const stylesDir = resolve(process.cwd(), "src/styles");
  const tokensCss = readFileSync(resolve(stylesDir, "tokens.css"), "utf8");
  const sidebarCss = readFileSync(resolve(stylesDir, "sidebar.css"), "utf8");
  const drawersCss = readFileSync(resolve(stylesDir, "drawers.css"), "utf8");

  const darkIdx = tokensCss.indexOf('[data-theme="dark"]');
  expect(darkIdx).toBeGreaterThan(-1);
  const darkSection = tokensCss.slice(darkIdx);
  expect(tokensCss).toContain("--brand-primary: #2563eb;");
  expect(darkSection).not.toContain("--brand-primary:");
  expect(darkSection).toContain("--compose-cta-bg: #1d4ed8;");
  expect(darkSection).toContain("--compose-cta-hover: #2563eb;");
  expect(darkSection).toContain("--compose-cta-focus-ring:");

  expect(sidebarCss).toContain("background: var(--compose-cta-bg);");
  expect(sidebarCss).toContain(".compose-cta:focus-visible");
  const coreFixedMatch = sidebarCss.match(/\.sidebar-core-fixed\s*\{[^}]*\}/);
  expect(coreFixedMatch?.[0]).not.toContain("overflow: hidden");

  expect(drawersCss).toContain("background: var(--compose-cta-bg);");
  expect(drawersCss).toContain(".icon-rail-compose:focus-visible");
});
