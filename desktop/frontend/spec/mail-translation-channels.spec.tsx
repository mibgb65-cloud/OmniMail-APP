import { act, createContext, useContext, useState } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { ReaderTranslateButton } from "../src/components/mail/translation/ReaderTranslateButton";
import { TranslationProvider } from "../src/components/mail/translation/TranslationContext";
import { TranslationSettingsTab } from "../src/components/settings/TranslationSettingsTab";
import { INITIAL_SETTINGS } from "../src/data/settingsDefaults";
import { setCurrentLanguage } from "../src/i18n";
import type { AppSettings } from "../src/types/settings";

const app = createContext<unknown>(null);
const api = vi.hoisted(() => ({
  save: vi.fn(async (_id: string, patch: Partial<AppSettings>) => patch),
  translate: vi.fn(async (key) => ({
    ...key,
    segments: { Hello: "你好" },
    totalSegments: 1,
    completedSegments: 1,
    totalBatches: 1,
    completedBatches: 1,
  })),
}));
vi.mock("../src/state/AppContext", () => ({ useApp: () => useContext(app) }));
vi.mock("../src/state/storageHelpers", () => ({ isWailsDesktop: () => true }));
vi.mock("../src/services/backendClient", () => ({
  profileApi: { updateAppSettings: api.save },
  parseBackendError: (err: Error) => err,
}));
vi.mock("@wailsio/runtime", () => ({ Events: { On: () => () => {} } }));
vi.mock("../bindings/omnimail/services/aiservice", () => ({
  TranslateMail: api.translate,
  GetCachedMailTranslation: () =>
    Object.assign(Promise.resolve({ found: false }), {
      cancel: async () => {},
    }),
}));

function Harness({
  reader,
  enabled = true,
}: {
  reader: boolean;
  enabled?: boolean;
}) {
  const [settings, setSettings] = useState({
    ...INITIAL_SETTINGS,
    aiEnabled: enabled,
    aiProvider: "ollama",
    aiModel: "test-model",
  });
  const workspace = {
    settings,
    activeProfileId: "work",
    applySettingsFromBackend: (patch: Partial<AppSettings>) =>
      setSettings((prev) => ({ ...prev, ...patch })),
  };
  return (
    <app.Provider
      value={{
        workspace,
        mailStore: {
          selectedMail: { id: "sample", subject: "Hello", messages: [] },
        },
        aiStore: { sensitiveBlocks: {}, overriddenSensitiveIds: new Set() },
      }}
    >
      <TranslationProvider>
        {reader ? (
          <ReaderTranslateButton />
        ) : (
          <TranslationSettingsTab onOpenAi={vi.fn()} />
        )}
      </TranslationProvider>
    </app.Provider>
  );
}

let root: Root;
const button = (selector: string) =>
  document.querySelector<HTMLButtonElement>(selector)!;
const click = async (selector: string) =>
  act(async () => button(selector).click());
async function select(label: string) {
  await click('[aria-label="默认翻译服务"]');
  const options = Array.from(
    document.querySelectorAll<HTMLButtonElement>(
      '[data-closing="false"] [role="option"]',
    ),
  );
  expect(options).toHaveLength(5);
  await act(async () =>
    options.find((el) => el.textContent?.includes(label))!.click(),
  );
}

beforeEach(() => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  vi.stubGlobal(
    "ResizeObserver",
    class {
      observe() {}
      disconnect() {}
      unobserve() {}
    },
  );
  vi.clearAllMocks();
  localStorage.clear();
  setCurrentLanguage("zh-CN");
  document.body.innerHTML = '<div id="root"></div>';
  root = createRoot(button("#root"));
});
afterEach(async () => {
  await act(async () => root.unmount());
  vi.unstubAllGlobals();
  document.body.innerHTML = "";
});

it("阅读器切换服务后，只有点击开始才用已选 AI 渠道翻译", async () => {
  await act(async () => root.render(<Harness reader />));
  await click(".translation-menu-action");
  await select("AI 翻译");
  expect(api.save).toHaveBeenCalledWith("work", { translationProvider: "ai" });
  expect(
    document.querySelector(".translation-setting-note")?.textContent,
  ).toContain("test-model");
  expect(api.translate).not.toHaveBeenCalled();
  await click(".translation-popover footer button:last-child");
  expect(api.translate).toHaveBeenCalledWith(
    expect.objectContaining({
      provider: "ai",
      mailId: "sample",
      consentConfirmed: true,
    }),
  );
});

it("未启用 AI 仍能在翻译选项切回免费渠道", async () => {
  await act(async () => root.render(<Harness reader enabled={false} />));
  await click(".translation-menu-action");
  await select("AI 翻译");
  expect(button(".translation-popover footer button:last-child").disabled).toBe(
    true,
  );
  await select("Google");
  expect(api.save).toHaveBeenLastCalledWith("work", {
    translationProvider: "google",
  });
  expect(button(".translation-popover footer button:last-child").disabled).toBe(
    false,
  );
});

it("设置里提示保留政策和自建服务要求", async () => {
  await act(async () => root.render(<Harness reader={false} />));
  await select("MyMemory");
  expect(
    document.querySelector(".translation-setting-note")?.textContent,
  ).toContain("长期保存");
  await select("LibreTranslate");
  expect(api.save).toHaveBeenLastCalledWith("work", {
    translationProvider: "libretranslate",
  });
  expect(
    document.querySelector(".translation-setting-note")?.textContent,
  ).toContain("自行部署");
});
