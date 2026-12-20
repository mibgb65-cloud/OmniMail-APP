import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { AppearanceCard } from "../src/components/settings/AppearanceCard";
import {
  DEFAULT_SIDEBAR_WIDTH,
  ICON_RAIL_WIDTH,
  MAX_SIDEBAR_WIDTH,
  MIN_SIDEBAR_WIDTH,
  useSidebarLayout,
} from "../src/components/shell/useSidebarLayout";
import { INITIAL_SETTINGS } from "../src/data/settingsDefaults";
import { setCurrentLanguage } from "../src/i18n";
import { useApp } from "../src/state/AppContext";

vi.mock("../src/state/AppContext", () => ({
  useApp: vi.fn(),
}));

const mockedUseApp = vi.mocked(useApp);

let root: Root;

beforeEach(() => {
  window.localStorage.clear();
  setCurrentLanguage("zh-CN");
  document.body.innerHTML = "<div id='mount'></div>";
  root = createRoot(document.getElementById("mount")!);
});

afterEach(async () => {
  await act(async () => root.unmount());
  vi.clearAllMocks();
});

it("useSidebarLayout 支持手动折叠、拖拽范围钳制、双击复位与 Ctrl+B 快捷键", async () => {
  let latest: ReturnType<typeof useSidebarLayout> | null = null;
  function Harness() {
    latest = useSidebarLayout("wide", true);
    return (
      <div>
        <span data-testid="width">{latest.effectiveWidth}</span>
        <span data-testid="collapsed">{String(latest.collapsed)}</span>
        <input data-testid="field" />
      </div>
    );
  }

  await act(async () => {
    root.render(<Harness />);
  });
  expect(latest!.effectiveWidth).toBe(DEFAULT_SIDEBAR_WIDTH);
  expect(latest!.collapsed).toBe(false);

  await act(async () => {
    latest!.resize.onResize(500);
  });
  expect(latest!.effectiveWidth).toBe(MAX_SIDEBAR_WIDTH);

  await act(async () => {
    latest!.resize.onResize(100);
  });
  expect(latest!.effectiveWidth).toBe(MIN_SIDEBAR_WIDTH);
  expect(window.localStorage.getItem("omnimail.sidebar-width")).toBe(
    String(MIN_SIDEBAR_WIDTH),
  );

  await act(async () => {
    latest!.resize.onReset();
  });
  expect(latest!.effectiveWidth).toBe(DEFAULT_SIDEBAR_WIDTH);

  await act(async () => {
    window.dispatchEvent(
      new KeyboardEvent("keydown", { key: "b", ctrlKey: true, bubbles: true }),
    );
  });
  expect(latest!.collapsed).toBe(true);
  expect(latest!.effectiveWidth).toBe(ICON_RAIL_WIDTH);
  expect(window.localStorage.getItem("omnimail.sidebar-collapsed")).toBe("1");

  const input = document.querySelector<HTMLInputElement>(
    "[data-testid='field']",
  )!;
  await act(async () => {
    input.dispatchEvent(
      new KeyboardEvent("keydown", { key: "b", ctrlKey: true, bubbles: true }),
    );
  });
  expect(latest!.collapsed).toBe(true);
});

it("AppearanceCard 保留卡片默认样式并支持切换为分隔线列表", async () => {
  const updateSettings = vi.fn();
  mockedUseApp.mockReturnValue({
    workspace: {
      settings: { ...INITIAL_SETTINGS, mailListStyle: "card" },
      updateSettings,
    },
  } as unknown as ReturnType<typeof useApp>);

  await act(async () => {
    root.render(<AppearanceCard />);
  });

  const section = document.querySelector<HTMLButtonElement>(
    ".settings-group-toggle",
  )!;
  expect(section.getAttribute("aria-expanded")).toBe("false");
  await act(async () => section.click());
  const buttons = Array.from(
    document.querySelectorAll(".settings-group-body button"),
  ) as HTMLButtonElement[];
  const cardBtn = buttons.find((b) => b.textContent?.includes("卡片"));
  const dividerBtn = buttons.find((b) => b.textContent?.includes("分隔线"));
  expect(cardBtn?.getAttribute("aria-pressed")).toBe("true");
  expect(dividerBtn?.getAttribute("aria-pressed")).toBe("false");

  await act(async () => {
    dividerBtn?.click();
  });
  expect(updateSettings).toHaveBeenCalledWith({ mailListStyle: "divider" });
});
