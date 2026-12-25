import { afterEach, expect, it, vi } from "vitest";
import { INITIAL_SETTINGS } from "../src/data/settingsDefaults";
import { persistLocalLanguage } from "../src/i18n";
import {
  readBrowserAppearance,
  saveBrowserAppearance,
} from "../src/services/browserAppearance";
import {
  DARK_HTML_MODE_STORAGE_KEY,
  THEME_PREF_STORAGE_KEY,
} from "../src/state/storageHelpers";

afterEach(() => {
  localStorage.clear();
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
  vi.resetModules();
});

it("浏览器演示切换空间后分别恢复语言、主题、阅读模式和圆角", async () => {
  const first = {
    language: "en-US",
    themePreference: "dark",
    darkHtmlMode: "paper",
    cornerRadius: "large",
  } as const;
  const second = {
    language: "zh-CN",
    themePreference: "light",
    darkHtmlMode: "adaptive",
    cornerRadius: "small",
  } as const;
  saveBrowserAppearance("personal", { ...INITIAL_SETTINGS, ...first });
  saveBrowserAppearance("other", { ...INITIAL_SETTINGS, ...second });
  const { browserProfileState } =
    await import("../src/services/profileBrowserState");
  const before = browserProfileState.getSettings();
  expect(browserProfileState.switchTo("other").settings).toMatchObject({
    ...second,
    theme: "light",
  });
  expect(before).toMatchObject({ ...first, theme: "dark" });
  expect(browserProfileState.switchTo("personal").settings).toMatchObject(
    first,
  );
});

it("旧版记录缺失或外观值无效时，沿用本机偏好", () => {
  localStorage.setItem(THEME_PREF_STORAGE_KEY, "dark");
  localStorage.setItem(DARK_HTML_MODE_STORAGE_KEY, "paper");
  persistLocalLanguage("en-US");
  localStorage.setItem(
    "omnimail:appearance:old",
    JSON.stringify({
      language: "?",
      themePreference: "?",
      cornerRadius: "small",
    }),
  );
  expect(readBrowserAppearance("old")).toMatchObject({
    language: "en-US",
    themePreference: "dark",
    darkHtmlMode: "paper",
    cornerRadius: "small",
  });
});

it.each([null, '{"cornerRadius":"large"}'])(
  "空白或旧记录 %s 保留首次进入时的外观",
  async (raw) => {
    if (raw) localStorage.setItem("omnimail:appearance:personal", raw);
    persistLocalLanguage("zh-CN");
    const { browserProfileState: state } =
      await import("../src/services/profileBrowserState");
    const original = state.getSettings();
    state.switchTo("other");
    localStorage.setItem(THEME_PREF_STORAGE_KEY, "dark");
    localStorage.setItem(DARK_HTML_MODE_STORAGE_KEY, "paper");
    persistLocalLanguage("en-US");
    state.updateSettings("other", {
      language: "en-US",
      themePreference: "dark",
      darkHtmlMode: "paper",
      undoSendSeconds: 5,
    });
    expect(state.switchTo("personal").settings).toEqual(original);
  },
);

it("损坏记录回落到新空间默认值，受限存储下同一会话可恢复修改", async () => {
  const { browserProfileState: state } =
    await import("../src/services/profileBrowserState");
  localStorage.setItem("omnimail:appearance:other", "{");
  vi.spyOn(Storage.prototype, "setItem").mockImplementation(() => {
    throw new Error("存储受限");
  });
  const own = {
    cornerRadius: "large",
    themePreference: "dark",
    undoSendSeconds: 20,
  } as const;
  state.updateSettings("personal", own);
  expect(state.switchTo("other").settings).toMatchObject({
    cornerRadius: "medium",
    themePreference: "system",
    undoSendSeconds: 10,
  });
  state.updateSettings("other", { undoSendSeconds: 5 });
  expect(state.switchTo("personal").settings).toMatchObject(own);
});

it("返回跟随系统的空间时，以当前系统主题重新计算外观", async () => {
  let dark = false;
  vi.stubGlobal("matchMedia", () => ({ matches: dark }));
  const { browserProfileState: state } =
    await import("../src/services/profileBrowserState");
  expect(state.getSettings().theme).toBe("light");
  state.switchTo("other");
  dark = true;
  expect(state.switchTo("personal").settings.theme).toBe("dark");
});
