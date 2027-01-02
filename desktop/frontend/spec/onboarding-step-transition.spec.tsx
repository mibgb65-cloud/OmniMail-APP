import { readFileSync } from "node:fs";
import path from "node:path";
import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { OnboardingScreen } from "../src/components/onboarding/OnboardingScreen";
import { DEFAULT_SETTINGS } from "../src/data/settingsDefaults";
import { setCurrentLanguage } from "../src/i18n";

const completeInitialSetupMock = vi.fn(async () => undefined);
const setScreenMock = vi.fn();

vi.mock("../src/services/backendClient", () => ({
  aiApi: {
    getApiKeyMask: vi.fn(async () => ""),
    fetchModels: vi.fn(async () => []),
    testConnection: vi.fn(async () => ({ ok: true, latencyMs: 12 })),
    saveProviderConfig: vi.fn(async () => ({})),
    clearApiKey: vi.fn(async () => ({})),
  },
  parseBackendError: (err: unknown) =>
    err instanceof Error ? err.message : String(err),
}));

vi.mock("../src/components/shell/WindowControls", () => ({
  WindowControls: () => null,
  handleDragRegionDoubleClick: vi.fn(),
}));

vi.mock("../src/components/onboarding/setup/ImportStep", () => ({
  ImportStep: (props: { onBack: () => void; onNext: () => void }) => (
    <div className="import-step-stub">
      <button onClick={props.onBack}>导入返回</button>
      <button onClick={props.onNext}>跳过导入</button>
    </div>
  ),
}));

vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({
    workspace: {
      activeProfileId: "profile-default",
      accounts: [],
      settings: { ...DEFAULT_SETTINGS },
      overlay: { type: "none" },
      setScreen: setScreenMock,
      setOverlay: vi.fn(),
      updateSettings: vi.fn(),
      applySettingsFromBackend: vi.fn(),
    },
    desktopBridge: {
      storage: { dataDir: "C:/OmniMail", initialized: false },
      completeInitialSetup: completeInitialSetupMock,
    },
    toastStore: { pushToast: vi.fn() },
    connectStore: { tasks: [], startTask: vi.fn() },
  }),
}));

let root: Root;

function clickBtn(label: string) {
  const btn = Array.from(document.querySelectorAll("button")).find((el) =>
    el.textContent?.includes(label),
  );
  if (!btn) throw new Error(`Button not found: ${label}`);
  btn.click();
}

const advance = (ms: number) =>
  act(async () => {
    vi.advanceTimersByTime(ms);
  });

beforeEach(() => {
  vi.useFakeTimers();
  Object.assign(globalThis, {
    IS_REACT_ACT_ENVIRONMENT: true,
    ResizeObserver: class {
      observe() {}
      unobserve() {}
      disconnect() {}
    },
  });
  completeInitialSetupMock.mockClear();
  setScreenMock.mockClear();
  setCurrentLanguage("zh-CN");
  document.body.innerHTML = "<div id='mount'></div>";
  root = createRoot(document.getElementById("mount")!);
});

afterEach(async () => {
  await act(async () => root.unmount());
  vi.useRealTimers();
});

it("keeps anchor shell mounted while animating fwd/back panes and preserving AiStep state", async () => {
  await act(async () => root.render(<OnboardingScreen />));
  const brandAnchor = document.querySelector(".ob-brand-anchor");
  const panelAnchor = document.querySelector(".ob-panel-anchor");
  expect(brandAnchor).not.toBeNull();
  expect(panelAnchor).not.toBeNull();

  // 勾选协议并切入第 2 步
  await act(async () => {
    document.querySelector<HTMLElement>('[role="checkbox"]')?.click();
  });
  await act(async () => clickBtn("下一步"));

  expect(completeInitialSetupMock).toHaveBeenCalledWith("C:/OmniMail");
  expect(
    document.querySelector(".onboarding-page")?.getAttribute("data-step"),
  ).toBe("2");
  expect(
    document.querySelector(".onboarding-stage")?.getAttribute("data-dir"),
  ).toBe("fwd");
  expect(document.querySelector(".ob-brand-anchor")).toBe(brandAnchor);
  expect(document.querySelector(".ob-panel-anchor")).toBe(panelAnchor);
  expect(
    document
      .querySelector('.ob-body-pane[data-phase="exiting"]')
      ?.getAttribute("aria-hidden"),
  ).toBe("true");
  expect(
    document.querySelector('.ob-body-pane[data-phase="entering"]'),
  ).not.toBeNull();

  await advance(190);
  expect(
    document.querySelector('.ob-body-pane[data-phase="exiting"]'),
  ).toBeNull();
  await advance(260);
  expect(
    document.querySelector('.ob-body-pane[data-phase="idle"]'),
  ).not.toBeNull();

  // 第 3 步为本机导入，跳过进入第 4 步 AI 设置并切换 AI 分组
  await act(async () => clickBtn("稍后设置"));
  await advance(450);
  expect(
    document.querySelector(".onboarding-page")?.getAttribute("data-step"),
  ).toBe("3");
  expect(document.querySelector(".import-step-stub")).not.toBeNull();

  await act(async () => clickBtn("跳过导入"));
  await advance(450);
  expect(
    document.querySelector(".onboarding-page")?.getAttribute("data-step"),
  ).toBe("4");

  await act(async () => clickBtn("国内服务"));
  const selectedTitle = document.querySelector(".ob-head-pane h2")?.textContent;
  expect(selectedTitle).toBeTruthy();
  expect(selectedTitle).not.toContain("Ollama");

  await act(async () => clickBtn("上一步"));
  expect(
    document.querySelector(".onboarding-stage")?.getAttribute("data-dir"),
  ).toBe("back");
  expect(
    document.querySelector('.ob-body-pane[data-phase="exiting"]'),
  ).not.toBeNull();
  await advance(450);

  await act(async () => clickBtn("跳过导入"));
  await advance(450);
  expect(document.querySelector(".ob-head-pane h2")?.textContent).toBe(
    selectedTitle,
  );

  // 点击顶部“欢迎”回第 1 步，取消勾选协议后点击“连接邮箱”仍被协议校验拦截
  await act(async () => clickBtn("欢迎"));
  await advance(450);
  expect(
    document.querySelector(".onboarding-page")?.getAttribute("data-step"),
  ).toBe("1");

  await act(async () => {
    document.querySelector<HTMLElement>('[role="checkbox"]')?.click();
  });
  await act(async () => clickBtn("连接邮箱"));
  expect(
    document.querySelector(".onboarding-page")?.getAttribute("data-step"),
  ).toBe("1");
  expect(document.querySelector('[role="alert"]')).not.toBeNull();
});

it("uses a clean neutral backdrop and safe mark size for Gmail provider icon", () => {
  const css = readFileSync(
    path.resolve(process.cwd(), "src/components/common/provider-icon.css"),
    "utf8",
  );
  const gmailBlock = css.match(
    /\.provider-icon\[data-provider="gmail"\]\s*\{[^}]*\}/,
  )?.[0];
  expect(gmailBlock).toBeTruthy();
  expect(gmailBlock).not.toContain("#ffd2c4");
  const sizeMatch = gmailBlock?.match(/--mark-size:\s*(\d+)%/);
  expect(Number(sizeMatch?.[1])).toBeLessThanOrEqual(88);
});
