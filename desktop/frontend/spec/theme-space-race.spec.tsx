import { act } from "react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { INITIAL_SETTINGS } from "../src/data/settingsDefaults";
import type { AppSettings } from "../src/types/settings";
import { createThemeRaceEnv, type ThemeRaceEnv } from "./themeRaceHarness";

const { updateMock } = vi.hoisted(() => ({
  updateMock: vi.fn().mockResolvedValue({}),
}));

vi.mock("../src/services/backendClient", () => ({
  profileApi: { updateAppSettings: updateMock },
}));

vi.mock("../src/state/desktopActions", () => ({
  syncDesktopPreferences: vi.fn().mockResolvedValue(undefined),
}));

(
  globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }
).IS_REACT_ACT_ENVIRONMENT = true;

let env: ThemeRaceEnv;

describe("主题动画跨空间竞态", () => {
  beforeEach(() => {
    env = createThemeRaceEnv(updateMock);
  });

  afterEach(async () => {
    await env.cleanup();
  });

  it("切换空间取消旧主题过渡并同步新空间 DOM、状态与待存补丁", async () => {
    const settingsA: AppSettings = {
      ...INITIAL_SETTINGS,
      theme: "light",
      themePreference: "light",
    };
    const settingsB: AppSettings = {
      ...INITIAL_SETTINGS,
      theme: "light",
      themePreference: "light",
      density: "comfortable",
    };
    await env.render("space-a", settingsA);
    await act(async () => {
      env.update({ theme: "dark", themePreference: "dark" });
    });
    expect(env.startCalls).toHaveLength(1);
    expect(document.documentElement.getAttribute("data-theme")).toBe("dark");
    expect(document.documentElement.style.colorScheme).toBe("dark");
    expect(document.documentElement.hasAttribute("data-vt-switching")).toBe(
      true,
    );
    await act(async () => {
      env.startCalls[0]!.ready.resolve();
      await Promise.resolve();
    });
    expect(env.animateMock).toHaveBeenCalled();
    const anim = env.animateMock.mock.results[0]!.value as {
      cancel: ReturnType<typeof vi.fn>;
      onfinish: null | (() => void);
    };

    await env.render("space-b", settingsB);
    expect(env.startCalls[0]!.handle.skipTransition).toHaveBeenCalled();
    expect(anim.cancel).toHaveBeenCalled();
    expect(document.documentElement.getAttribute("data-theme")).toBe("light");
    expect(document.documentElement.style.colorScheme).toBe("light");
    expect(document.documentElement.hasAttribute("data-vt-switching")).toBe(
      false,
    );
    await act(async () => {
      env.update({ density: "compact" });
    });
    await act(async () => {
      anim.onfinish?.();
      env.startCalls[0]!.finished.resolve();
      env.startCalls[0]!.cb();
      await Promise.resolve();
    });
    expect(document.documentElement.getAttribute("data-theme")).toBe("light");
    expect(document.documentElement.style.colorScheme).toBe("light");
    expect(env.settings().theme).toBe("light");
    expect(env.settings().density).toBe("compact");
    await act(async () => {
      vi.advanceTimersByTime(220);
    });
    expect(updateMock).toHaveBeenCalledTimes(1);
    expect(updateMock).toHaveBeenCalledWith("space-b", { density: "compact" });
  });

  it("旧空间系统主题回调在切空间后不启动过渡、不修改 DOM 或状态", async () => {
    const settingsA: AppSettings = {
      ...INITIAL_SETTINGS,
      theme: "light",
      themePreference: "system",
    };
    const settingsB: AppSettings = {
      ...INITIAL_SETTINGS,
      theme: "light",
      themePreference: "system",
    };
    await env.render("space-a", settingsA);
    const oldListeners = [
      ...(env.mediaListeners.get("(prefers-color-scheme: dark)") ?? []),
    ];
    expect(oldListeners).toHaveLength(1);
    await env.render("space-b", settingsB);
    await act(async () => {
      env.update({ density: "compact" });
    });
    env.startCalls.length = 0;
    env.setSystemDark(true);
    await act(async () => {
      oldListeners[0]?.({ matches: true } as MediaQueryListEvent);
      await Promise.resolve();
    });
    expect(env.startCalls).toHaveLength(0);
    expect(document.documentElement.getAttribute("data-theme")).toBe("light");
    expect(document.documentElement.style.colorScheme).toBe("light");
    expect(env.settings().theme).toBe("light");
    expect(env.settings().density).toBe("compact");
    await act(async () => {
      vi.advanceTimersByTime(220);
    });
    expect(updateMock).toHaveBeenCalledTimes(1);
    expect(updateMock).toHaveBeenCalledWith("space-b", { density: "compact" });
  });
});
