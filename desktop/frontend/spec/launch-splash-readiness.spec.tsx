import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { setCurrentLanguage } from "../src/i18n";
import { useLaunchSplash } from "../src/state/useLaunchSplash";

vi.mock("../bindings/omnimail/desktopservice", () => ({
  CheckConnection: vi.fn().mockResolvedValue("ok"),
}));

let root: Root;

function SplashHarness({
  accountCount,
  workspaceReady,
}: {
  accountCount: number;
  workspaceReady: boolean;
}) {
  const splash = useLaunchSplash({ accountCount, workspaceReady });
  return (
    <div
      data-testid="splash-probe"
      data-phase={splash.phase}
      data-state={splash.workspaceSplashState ?? "none"}
    >
      {splash.statusText}
    </div>
  );
}

beforeEach(() => {
  vi.useFakeTimers();
  setCurrentLanguage("zh-CN");
  delete window.__OMNIMAIL_SPLASH_STATE__;
  Object.defineProperty(document, "visibilityState", {
    configurable: true,
    value: "visible",
  });
  vi.spyOn(window, "requestAnimationFrame").mockImplementation((cb) => {
    return window.setTimeout(() => cb(performance.now()), 0);
  });
  document.body.innerHTML = "<div id='mount'></div>";
  root = createRoot(document.getElementById("mount")!);
});

afterEach(async () => {
  await act(async () => root.unmount());
  delete window.__OMNIMAIL_SPLASH_STATE__;
  vi.restoreAllMocks();
  vi.useRealTimers();
});

it("开屏动画必须同时满足最小品牌时长与首屏数据就绪后才揭幕，且未加载完账户时不误报 0 个邮箱", async () => {
  await act(async () =>
    root.render(<SplashHarness accountCount={0} workspaceReady={false} />),
  );
  await act(async () => vi.advanceTimersByTime(16));

  const probe = () =>
    document.querySelector<HTMLElement>("[data-testid='splash-probe']")!;
  expect(probe().dataset.phase).toBe("active");
  expect(probe().textContent).toBe("正在恢复本地邮件缓存…");

  // 即使已超过 850ms 最小动画时长，首屏账户与邮件列表尚未就绪前开屏保持遮罩不提前退幕
  await act(async () => vi.advanceTimersByTime(1200));
  expect(probe().dataset.phase).toBe("active");
  expect(probe().dataset.state).toBe("holding");

  // 真实账户数量与首屏列表就绪后，状态文案即时更新并进入 260ms 退幕动画
  await act(async () =>
    root.render(<SplashHarness accountCount={15} workspaceReady />),
  );
  expect(probe().textContent).toContain("15 个邮箱账户");
  expect(probe().dataset.phase).toBe("exiting");
  expect(probe().dataset.state).toBe("revealing");

  await act(async () => vi.advanceTimersByTime(280));
  expect(probe().dataset.phase).toBe("done");
});

it("极端异常阻塞超过 4s 安全上限时自动放行退幕，避免界面永久锁死", async () => {
  await act(async () =>
    root.render(<SplashHarness accountCount={3} workspaceReady={false} />),
  );
  await act(async () => vi.advanceTimersByTime(16));
  await act(async () => vi.advanceTimersByTime(4050));

  const probe = document.querySelector<HTMLElement>(
    "[data-testid='splash-probe']",
  )!;
  expect(probe.dataset.phase).toBe("exiting");
  await act(async () => vi.advanceTimersByTime(280));
  expect(probe.dataset.phase).toBe("done");
});
