import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { TopBar } from "../src/components/shell/TopBar";
import {
  adaptShortcutKeys,
  detectClientPlatform,
  formatPlatformShortcut,
} from "../src/utils/platform";

const sidebar = { collapsed: false, toggleCollapsed: vi.fn() };
let currentPlatform = "windows";
let currentEngine = "codex";

vi.mock("@wailsio/runtime", () => ({
  Window: {
    IsMaximised: vi.fn(async () => false),
    Minimise: vi.fn(async () => undefined),
    ToggleMaximise: vi.fn(async () => undefined),
    Close: vi.fn(async () => undefined),
  },
}));

vi.mock("../src/components/shell/TopBarSyncChip", () => ({
  TopBarSyncChip: () => null,
}));

vi.mock("../src/components/shell/TopBarUpdateChip", () => ({
  TopBarUpdateChip: () => null,
}));

vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({
    viewport: "wide",
    agentStore: { activeEngine: currentEngine },
    workspace: {
      screen: "mail",
      settings: { language: "zh-CN", theme: "light", density: "comfortable" },
      setScreen: vi.fn(),
      setOverlay: vi.fn(),
      updateSettings: vi.fn(),
      toggleTheme: vi.fn(),
    },
    mailStore: {
      searchQuery: "",
      setSearchQuery: vi.fn(),
    },
    workBuddyStore: {
      searchQuery: "",
      setSearchQuery: vi.fn(),
    },
    updateStore: {
      chipVisible: false,
      flowState: "idle",
      buildInfo: {
        version: "v0.2.0",
        channel: "stable",
        buildTime: "2026-11-28T00:00:00Z",
        platform: currentPlatform,
        arch: "arm64",
        isAlpha: false,
        isBeta: false,
        isPrerelease: false,
      },
    },
    toastStore: {
      pushToast: vi.fn(),
    },
  }),
}));

let root: Root;

beforeEach(() => {
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  document.body.innerHTML = "<div id='mount'></div>";
  root = createRoot(document.getElementById("mount")!);
});

afterEach(async () => {
  await act(async () => root.unmount());
});

it("verifies platform detection and shortcut formatting on darwin vs windows", () => {
  expect(detectClientPlatform("darwin")).toBe("darwin");
  expect(detectClientPlatform("windows")).toBe("windows");
  expect(formatPlatformShortcut("Ctrl+K", true)).toBe("⌘K");
  expect(formatPlatformShortcut("Ctrl+Shift+T", true)).toBe("⇧⌘T");
  expect(formatPlatformShortcut("Alt+A", true)).toBe("Option+A");
  expect(adaptShortcutKeys(["Ctrl", "K"], true)).toEqual(["⌘", "K"]);
});

it("hides WindowControls and renders ⌘K on darwin while keeping WindowControls and Ctrl K on windows", async () => {
  currentPlatform = "darwin";
  await act(async () => {
    root.render(<TopBar sidebar={sidebar} />);
  });
  expect(document.querySelector(".win-controls")).toBeNull();
  expect(document.querySelector(".topbar-kbd")?.textContent?.trim()).toBe("⌘K");

  currentPlatform = "windows";
  await act(async () => {
    root.render(<TopBar sidebar={sidebar} />);
  });
  expect(document.querySelector(".win-controls")).not.toBeNull();
  expect(document.querySelector(".topbar-kbd")?.textContent?.trim()).toBe(
    "Ctrl K",
  );
  expect(document.querySelector(".topbar-mcp-live-chip")).toBeNull();
  expect(
    document.getElementById("global-agent-toggle")?.textContent?.trim(),
  ).toBe("Codex");
  expect(document.querySelector(".topbar-lang-btn")?.textContent?.trim()).toBe(
    "",
  );
  expect(document.querySelector(".theme-segmented")).not.toBeNull();
  expect(document.querySelector(".topbar-settings-btn")).not.toBeNull();
  const nav = document.querySelector<HTMLButtonElement>(
    ".topbar-left .topbar-nav-toggle",
  )!;
  expect(nav.getAttribute("aria-expanded")).toBe("true");
  await act(async () => nav.click());
  expect(sidebar.toggleCollapsed).toHaveBeenCalledOnce();
});

it("顶栏入口显示当前引擎的名称和图标", async () => {
  for (const [id, label] of [
    ["codex", "Codex"],
    ["codebuddy", "WorkBuddy"],
    ["claude", "Claude"],
    ["agy", "Antigravity"],
  ]) {
    currentEngine = id;
    await act(async () => root.render(<TopBar sidebar={sidebar} />));
    const button = document.getElementById("global-agent-toggle")!;
    expect(button.textContent).toBe(label);
    expect(
      button.querySelector(".agent-logo")?.getAttribute("data-engine"),
    ).toBe(id);
    expect(button.querySelector("img")?.getAttribute("src")).toBeTruthy();
  }
  currentEngine = "codex";
});
