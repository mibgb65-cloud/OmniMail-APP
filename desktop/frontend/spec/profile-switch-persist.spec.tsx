import { act } from "react";
import { createThemeRaceEnv } from "./themeRaceHarness";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { INITIAL_SETTINGS } from "../src/data/settingsDefaults";
import { profileApi } from "../src/services/profileApi";
import {
  scheduleSettingsPersist,
  setActiveSettingsProfile,
} from "../src/state/themeStorage";

const calls = vi.hoisted(() => ({
  save: vi.fn(),
  change: vi.fn(),
  sync: vi.fn(),
}));
vi.mock("../src/services/backendClient", () => ({
  profileApi: { updateAppSettings: calls.save },
}));
vi.mock("../src/services/profileBrowserState", () => ({
  browserProfileState: { switchTo: calls.change },
}));
vi.mock("../src/state/desktopActions", () => ({
  syncDesktopPreferences: calls.sync,
}));
vi.mock("../src/state/storageHelpers", async (importOriginal) => ({
  ...(await importOriginal<typeof import("../src/state/storageHelpers")>()),
  isWailsDesktop: () => false,
}));

beforeEach(() => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  vi.useFakeTimers();
  vi.clearAllMocks();
  calls.save.mockResolvedValue({});
  setActiveSettingsProfile("a");
});
afterEach(() => {
  vi.useRealTimers();
  vi.unstubAllGlobals();
  setActiveSettingsProfile("");
});

it.each([75, 250])(
  "修改后 %i 毫秒切换，等原空间写入结束才激活下一空间",
  async (ms) => {
    const wait = Promise.withResolvers<void>();
    calls.save.mockReturnValueOnce(wait.promise);
    scheduleSettingsPersist(
      "a",
      { ...INITIAL_SETTINGS, cornerRadius: "large" },
      { cornerRadius: "large" },
    );
    await vi.advanceTimersByTimeAsync(ms);
    const switched = profileApi.switchProfile("b");
    await vi.advanceTimersByTimeAsync(0);
    expect(calls.save).toHaveBeenCalledWith("a", { cornerRadius: "large" });
    expect(calls.change).not.toHaveBeenCalled();
    wait.resolve();
    await switched;
    expect(calls.change).toHaveBeenCalledWith("b");
    setActiveSettingsProfile("b");
    scheduleSettingsPersist(
      "b",
      { ...INITIAL_SETTINGS, density: "compact" },
      { density: "compact" },
    );
    await vi.advanceTimersByTimeAsync(221);
    expect(calls.save).toHaveBeenCalledTimes(2);
    expect(calls.save).toHaveBeenLastCalledWith("b", { density: "compact" });
  },
);

it("保存失败时保留原空间和待提交内容，再次切换可以重试", async () => {
  calls.save.mockRejectedValueOnce(new Error("无法保存"));
  scheduleSettingsPersist(
    "a",
    { ...INITIAL_SETTINGS, cornerRadius: "small" },
    { cornerRadius: "small" },
  );
  await expect(profileApi.switchProfile("b")).rejects.toThrow("无法保存");
  expect(calls.change).not.toHaveBeenCalled();
  await profileApi.switchProfile("b");
  expect(calls.save).toHaveBeenCalledTimes(2);
  expect(calls.save).toHaveBeenLastCalledWith("a", { cornerRadius: "small" });
  expect(calls.change).toHaveBeenCalledOnce();
});

it("动画未结束就切换空间时，保存已选主题和同一轮修改的圆角", async () => {
  const env = createThemeRaceEnv(calls.save);
  try {
    await env.render("a", {
      ...INITIAL_SETTINGS,
      theme: "light",
      themePreference: "light",
    });
    await act(async () => {
      env.update({ themePreference: "dark" });
      env.update({ cornerRadius: "large" });
      await profileApi.switchProfile("b");
    });
    expect(env.startCalls).toHaveLength(1);
    const changed = {
      theme: "dark",
      themePreference: "dark",
      cornerRadius: "large",
    };
    expect(calls.save).toHaveBeenCalledExactlyOnceWith("a", changed);
    expect(calls.sync).toHaveBeenCalledWith(expect.objectContaining(changed));
    await env.render("b", { ...INITIAL_SETTINGS, theme: "light" });
    expect(document.documentElement.dataset.theme).toBe("light");
  } finally {
    await env.cleanup();
  }
});

it("前一笔写入期间修改设置，后续补丁按顺序提交", async () => {
  const wait = Promise.withResolvers<void>();
  calls.save.mockReturnValueOnce(wait.promise);
  scheduleSettingsPersist("a", INITIAL_SETTINGS, { cornerRadius: "small" });
  await vi.advanceTimersByTimeAsync(220);
  scheduleSettingsPersist("a", INITIAL_SETTINGS, { cornerRadius: "large" });
  await vi.advanceTimersByTimeAsync(220);
  expect(calls.save).toHaveBeenCalledTimes(1);
  const switched = profileApi.switchProfile("b");
  wait.resolve();
  await switched;
  expect(calls.save).toHaveBeenLastCalledWith("a", { cornerRadius: "large" });
  expect(calls.change).toHaveBeenCalledOnce();
});

it("后台保存失败后保留未写入的字段，优先采用新值", async () => {
  calls.save.mockRejectedValueOnce(new Error("写入失败"));
  scheduleSettingsPersist("a", INITIAL_SETTINGS, {
    cornerRadius: "small",
    language: "en-US",
  });
  await vi.advanceTimersByTimeAsync(400);
  expect(calls.save).toHaveBeenCalledTimes(1);
  scheduleSettingsPersist("a", INITIAL_SETTINGS, { cornerRadius: "large" });
  await profileApi.switchProfile("b");
  expect(calls.save).toHaveBeenLastCalledWith("a", {
    cornerRadius: "large",
    language: "en-US",
  });
});

it("上一笔在新补丁计时结束后失败，合并后仍自动写入一次", async () => {
  const wait = Promise.withResolvers<void>();
  calls.save.mockReturnValueOnce(wait.promise);
  scheduleSettingsPersist("a", INITIAL_SETTINGS, {
    language: "en-US",
    cornerRadius: "small",
  });
  await vi.advanceTimersByTimeAsync(230);
  scheduleSettingsPersist("a", INITIAL_SETTINGS, {
    cornerRadius: "large",
    density: "compact",
  });
  await vi.advanceTimersByTimeAsync(240);
  wait.reject(new Error("暂时无法写入"));
  await vi.advanceTimersByTimeAsync(1000);
  expect(calls.save).toHaveBeenCalledTimes(2);
  expect(calls.save).toHaveBeenLastCalledWith("a", {
    language: "en-US",
    cornerRadius: "large",
    density: "compact",
  });
});

it("后端设置与本地外观在同批次到达时按最新状态同步桌面偏好", async () => {
  const env = createThemeRaceEnv(calls.save);
  try {
    await env.render("a", INITIAL_SETTINGS);
    const current = {
      language: "en-US",
      theme: "dark",
      themePreference: "dark",
      launchAtStartup: true,
    } as const;
    await act(async () => {
      env.api()!.applySettingsFromBackend(current);
      env.update({ cornerRadius: "large" });
      await vi.advanceTimersByTimeAsync(220);
    });
    expect(calls.sync).toHaveBeenCalledWith(
      expect.objectContaining({ ...current, cornerRadius: "large" }),
    );
  } finally {
    await env.cleanup();
  }
});
