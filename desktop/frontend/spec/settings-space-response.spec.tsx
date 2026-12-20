import { act } from "react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { INITIAL_SETTINGS } from "../src/data/settingsDefaults";
import { getCurrentLanguage, setCurrentLanguage } from "../src/i18n";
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
const base: AppSettings = {
  ...INITIAL_SETTINGS,
  theme: "light",
  themePreference: "light",
  language: "zh-CN",
  aiRequireConfirmEachTime: true,
  density: "comfortable",
};

beforeEach(() => {
  setCurrentLanguage("zh-CN");
  env = createThemeRaceEnv(updateMock);
});

afterEach(async () => {
  await env.cleanup();
});

describe("异步设置响应按发起空间绑定", () => {
  it("旧空间保存的 applySettingsFromBackend 回调在切空间后不修改新空间设置与语言", async () => {
    await env.render("space-a", base);
    const apiA = env.api()!;
    await env.render("space-b", base);
    await act(async () => {
      apiA.applySettingsFromBackend(
        { aiRequireConfirmEachTime: false, language: "en-US" },
        "space-a",
      );
    });
    expect(env.settings().aiRequireConfirmEachTime).toBe(true);
    expect(env.settings().language).toBe("zh-CN");
    expect(getCurrentLanguage()).toBe("zh-CN");
    expect(document.documentElement.lang).toBe("zh-CN");
    await act(async () => {
      env
        .api()!
        .applySettingsFromBackend(
          { aiRequireConfirmEachTime: false },
          "space-a",
        );
    });
    expect(env.settings().aiRequireConfirmEachTime).toBe(true);
    await act(async () => {
      env
        .api()!
        .applySettingsFromBackend(
          { aiRequireConfirmEachTime: false },
          "space-b",
        );
    });
    expect(env.settings().aiRequireConfirmEachTime).toBe(false);
  });

  it("旧空间保存的 updateSettings 回调在切空间后不修改设置、主题或语言", async () => {
    await env.render("space-a", base);
    const apiA = env.api()!;
    await env.render("space-b", base);
    await act(async () => {
      apiA.updateSettings(
        {
          language: "en-US",
          theme: "dark",
          themePreference: "dark",
          density: "compact",
        },
        "space-a",
      );
    });
    expect(env.settings().language).toBe("zh-CN");
    expect(env.settings().theme).toBe("light");
    expect(env.settings().density).toBe("comfortable");
    expect(getCurrentLanguage()).toBe("zh-CN");
    expect(env.startCalls).toHaveLength(0);
    await act(async () => {
      vi.advanceTimersByTime(220);
    });
    expect(updateMock).not.toHaveBeenCalled();
    await act(async () => {
      env.api()!.updateSettings({ density: "compact" }, "space-b");
    });
    expect(env.settings().density).toBe("compact");
  });

  it("延迟返回的设置响应在切空间后不会污染新空间状态", async () => {
    const gate = Promise.withResolvers<void>();
    await env.render("space-a", base);
    const apiA = env.api()!;
    const pending = profileUpdate(gate.promise).then(() =>
      apiA.applySettingsFromBackend(
        { aiRequireConfirmEachTime: false, language: "en-US" },
        "space-a",
      ),
    );
    await env.render("space-b", base);
    await act(async () => {
      gate.resolve();
      await pending;
    });
    expect(env.settings().aiRequireConfirmEachTime).toBe(true);
    expect(env.settings().language).toBe("zh-CN");
    expect(getCurrentLanguage()).toBe("zh-CN");
  });
});

function profileUpdate(gate: Promise<void>) {
  return gate.then(() => updateMock("space-a", {}));
}
