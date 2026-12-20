import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { INITIAL_SETTINGS } from "../src/data/settingsDefaults";
import {
  scheduleSettingsPersist,
  setActiveSettingsProfile,
} from "../src/state/themeStorage";
import { THEME_PREF_STORAGE_KEY } from "../src/state/storageHelpers";

const { updateMock, syncMock } = vi.hoisted(() => ({
  updateMock: vi.fn().mockResolvedValue({}),
  syncMock: vi.fn().mockResolvedValue(undefined),
}));

vi.mock("../src/services/backendClient", () => ({
  profileApi: { updateAppSettings: updateMock },
}));

vi.mock("../src/state/desktopActions", () => ({
  syncDesktopPreferences: syncMock,
}));

describe("设置延迟保存按空间绑定", () => {
  beforeEach(() => {
    vi.useFakeTimers();
    updateMock.mockClear();
    syncMock.mockClear();
    window.localStorage.clear();
  });
  afterEach(() => {
    vi.useRealTimers();
    setActiveSettingsProfile("");
  });

  it("220ms 后携带发起时的空间 ID 提交补丁", () => {
    setActiveSettingsProfile("space-a");
    const merged = {
      ...INITIAL_SETTINGS,
      themePreference: "dark" as const,
      theme: "dark" as const,
    };
    scheduleSettingsPersist("space-a", merged, {
      themePreference: "dark",
      theme: "dark",
    });
    vi.advanceTimersByTime(219);
    expect(updateMock).not.toHaveBeenCalled();
    vi.advanceTimersByTime(1);
    expect(updateMock).toHaveBeenCalledWith("space-a", {
      themePreference: "dark",
      theme: "dark",
    });
    expect(syncMock).toHaveBeenCalledWith(merged);
  });

  it("切换空间后旧定时器仍带旧空间 ID，且不覆盖新空间本地外观", () => {
    window.localStorage.setItem(THEME_PREF_STORAGE_KEY, "light");
    setActiveSettingsProfile("space-a");
    const merged = {
      ...INITIAL_SETTINGS,
      themePreference: "dark" as const,
      theme: "dark" as const,
    };
    scheduleSettingsPersist("space-a", merged, {
      themePreference: "dark",
      theme: "dark",
    });
    setActiveSettingsProfile("space-b");
    vi.advanceTimersByTime(220);
    expect(updateMock).toHaveBeenCalledWith("space-a", {
      themePreference: "dark",
      theme: "dark",
    });
    expect(window.localStorage.getItem(THEME_PREF_STORAGE_KEY)).toBe("light");
    expect(syncMock).not.toHaveBeenCalled();
  });

  it("跨空间连续调度不会把旧空间补丁合并进新空间", () => {
    setActiveSettingsProfile("space-a");
    scheduleSettingsPersist(
      "space-a",
      { ...INITIAL_SETTINGS, themePreference: "dark", theme: "dark" },
      { themePreference: "dark", theme: "dark" },
    );
    setActiveSettingsProfile("space-b");
    scheduleSettingsPersist(
      "space-b",
      { ...INITIAL_SETTINGS, density: "compact" },
      { density: "compact" },
    );
    vi.advanceTimersByTime(220);
    expect(updateMock).toHaveBeenCalledTimes(1);
    expect(updateMock).toHaveBeenCalledWith("space-b", { density: "compact" });
  });
});
