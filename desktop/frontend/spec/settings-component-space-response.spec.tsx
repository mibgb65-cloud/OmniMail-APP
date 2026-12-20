import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { PrivacyTab } from "../src/components/settings/PrivacyTab";
import { INITIAL_SETTINGS } from "../src/data/settingsDefaults";
import { setCurrentLanguage } from "../src/i18n";
import type { AppSettings } from "../src/types/settings";

const { updateMock } = vi.hoisted(() => ({
  updateMock: vi.fn(),
}));

vi.mock("../src/services/backendClient", () => ({
  profileApi: { updateAppSettings: updateMock },
}));

type WorkspaceMock = {
  activeProfileId: string;
  settings: AppSettings;
  applySettingsFromBackend: (
    patch: Partial<AppSettings>,
    profileId?: string,
  ) => void;
  updateSettings: (patch: Partial<AppSettings>, profileId?: string) => void;
};

let activeProfileId = "space-a";
let settingsA: AppSettings = { ...INITIAL_SETTINGS, blockRemoteImages: false };
let settingsB: AppSettings = { ...INITIAL_SETTINGS, blockRemoteImages: false };
const applied: Array<{ profileId?: string; patch: Partial<AppSettings> }> = [];

function makeWorkspace(): WorkspaceMock {
  const id = activeProfileId;
  const current = () =>
    activeProfileId === id
      ? id === "space-a"
        ? settingsA
        : settingsB
      : undefined;
  return {
    activeProfileId: id,
    get settings() {
      return activeProfileId === id
        ? id === "space-a"
          ? settingsA
          : settingsB
        : settingsB;
    },
    applySettingsFromBackend(patch, profileId) {
      applied.push({ profileId, patch });
      if ((profileId ?? id) !== activeProfileId) return;
      const target = current();
      if (!target) return;
      if (id === "space-a") settingsA = { ...settingsA, ...patch };
      else settingsB = { ...settingsB, ...patch };
    },
    updateSettings() {},
  };
}

let workspace = makeWorkspace();
vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({
    workspace,
    toastStore: { pushToast: vi.fn() },
  }),
}));

let root: Root;

beforeEach(() => {
  vi.clearAllMocks();
  applied.length = 0;
  activeProfileId = "space-a";
  settingsA = { ...INITIAL_SETTINGS, blockRemoteImages: false };
  settingsB = { ...INITIAL_SETTINGS, blockRemoteImages: false };
  workspace = makeWorkspace();
  setCurrentLanguage("zh-CN");
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  document.body.innerHTML = "<div id='mount'></div>";
  root = createRoot(document.getElementById("mount")!);
});

afterEach(async () => {
  await act(async () => root.unmount());
  vi.unstubAllGlobals();
});

it("PrivacyTab 延迟响应按发起空间绑定，切换空间后不修改新空间设置", async () => {
  const gate = Promise.withResolvers<{ blockRemoteImages: boolean }>();
  updateMock.mockReturnValueOnce(gate.promise);
  await act(async () => root.render(<PrivacyTab openOtp={() => undefined} />));
  const toggle = document.querySelector<HTMLButtonElement>(
    '[role="switch"][aria-label="默认拦截外部图片和跟踪像素"]',
  )!;
  await act(async () => toggle.click());
  expect(updateMock).toHaveBeenCalledWith("space-a", {
    blockRemoteImages: true,
  });
  activeProfileId = "space-b";
  workspace = makeWorkspace();
  await act(async () => root.render(<PrivacyTab openOtp={() => undefined} />));
  await act(async () => {
    gate.resolve({ blockRemoteImages: true });
    await Promise.resolve();
  });
  expect(settingsB.blockRemoteImages).toBe(false);
  expect(applied).toEqual([
    { profileId: "space-a", patch: { blockRemoteImages: true } },
  ]);
});
