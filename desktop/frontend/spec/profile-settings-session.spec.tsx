import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { INITIAL_SETTINGS } from "../src/data/settingsDefaults";
import { profileApi } from "../src/services/profileApi";
import { switchTrayProfile } from "../src/state/trayProfile";
import {
  scheduleSettingsPersist,
  setActiveSettingsProfile,
} from "../src/state/themeStorage";

const api = vi.hoisted(() => ({
  save: vi.fn(),
  sync: vi.fn(),
  lock: vi.fn(),
  switchTo: vi.fn(),
  create: vi.fn(),
}));
vi.mock("../src/services/backendClient", async () => ({
  ...(await import("../src/services/profileApi")),
  ...(await import("../src/services/errorParser")),
}));
vi.mock("../src/state/desktopActions", () => ({
  syncDesktopPreferences: api.sync,
}));
vi.mock("../src/state/storageHelpers", async (original) => ({
  ...(await original<typeof import("../src/state/storageHelpers")>()),
  isWailsDesktop: () => true,
}));
vi.mock("../bindings/omnimail/services/profileservice", () => ({
  UpdateAppSettings: api.save,
  LockProfile: api.lock,
  SwitchProfile: api.switchTo,
  CreateProfile: api.create,
}));

function change(radius: "large" | "small") {
  scheduleSettingsPersist(
    "a",
    { ...INITIAL_SETTINGS, cornerRadius: radius },
    { cornerRadius: radius },
  );
}

beforeEach(() => {
  vi.useFakeTimers();
  vi.resetAllMocks();
  api.save.mockResolvedValue({});
  api.sync.mockResolvedValue(undefined);
  api.lock.mockResolvedValue(undefined);
  api.switchTo.mockImplementation(async (id: string) => ({
    profile: { id },
    settings: INITIAL_SETTINGS,
  }));
  setActiveSettingsProfile("a");
});
afterEach(() => {
  setActiveSettingsProfile("");
  vi.useRealTimers();
});

it("外部切换后，原空间的延迟请求失败不会妨碍下次创建或切换", async () => {
  api.save.mockRejectedValue(new Error("活动空间已切换"));
  change("small");
  setActiveSettingsProfile("b");
  await vi.advanceTimersByTimeAsync(300);
  await profileApi.createProfile({ name: "new" });
  await profileApi.switchProfile("a");
  expect(api.create).toHaveBeenCalledOnce();
  expect(api.switchTo).toHaveBeenCalledOnce();
  expect(api.save.mock.calls.length).toBeLessThanOrEqual(1);
});

it("空间切换返回前的旧回调不能影响下一次切换", async () => {
  const switching = Promise.withResolvers<unknown>();
  api.switchTo.mockReturnValueOnce(switching.promise);
  const operation = profileApi.switchProfile("b");
  await vi.advanceTimersByTimeAsync(0);
  api.save.mockRejectedValue(new Error("活动空间已切换"));
  change("large");
  switching.resolve({ profile: { id: "b" }, settings: INITIAL_SETTINGS });
  await operation;
  setActiveSettingsProfile("b");
  await vi.advanceTimersByTimeAsync(300);
  await profileApi.switchProfile("a");
  expect(api.switchTo).toHaveBeenCalledTimes(2);
});

it("已锁定时不接受快捷键新修改，解锁不依赖锁定前挂起的请求", async () => {
  const gate = Promise.withResolvers<typeof INITIAL_SETTINGS>();
  api.save.mockReturnValueOnce(gate.promise);
  change("small");
  await profileApi.lockProfile("a");
  change("large");
  await vi.advanceTimersByTimeAsync(250);
  expect(api.save).toHaveBeenCalledTimes(1);
  await profileApi.switchProfile("a", "1234");
  change("large");
  gate.resolve(INITIAL_SETTINGS);
  await vi.advanceTimersByTimeAsync(219);
  expect(api.save).toHaveBeenCalledTimes(1);
  await vi.advanceTimersByTimeAsync(1);
  expect(api.save).toHaveBeenCalledTimes(2);
});

it("桌面偏好同步迟到时，锁定仍提交后续工作空间修改", async () => {
  const gate = Promise.withResolvers<void>();
  api.sync.mockReturnValueOnce(gate.promise);
  change("small");
  await vi.advanceTimersByTimeAsync(240);
  change("large");
  await profileApi.lockProfile("a");
  expect(api.lock).toHaveBeenCalledOnce();
  expect(api.save).toHaveBeenLastCalledWith("a", { cornerRadius: "large" });
  gate.resolve();
  await vi.advanceTimersByTimeAsync(1);
});

it("另一空间锁定完成时，当前空间仍可写入", async () => {
  const locking = Promise.withResolvers<void>();
  api.lock.mockReturnValueOnce(locking.promise);
  const locked = profileApi.lockProfile("a");
  await profileApi.switchProfile("b");
  locking.resolve();
  await locked;
  scheduleSettingsPersist("b", INITIAL_SETTINGS, { cornerRadius: "large" });
  await vi.advanceTimersByTimeAsync(220);
  expect(api.save).toHaveBeenCalledExactlyOnceWith("b", {
    cornerRadius: "large",
  });
});

const tray = { setOverlay: vi.fn(), pushToast: vi.fn() };

it("托盘切换等待设置写完，由后端切换事件刷新空间", async () => {
  const gate = Promise.withResolvers<typeof INITIAL_SETTINGS>();
  api.save.mockReturnValueOnce(gate.promise);
  change("large");
  const switching = switchTrayProfile("b", tray);
  expect(api.save).toHaveBeenCalledExactlyOnceWith("a", {
    cornerRadius: "large",
  });
  expect(api.switchTo).not.toHaveBeenCalled();
  gate.resolve(INITIAL_SETTINGS);
  await switching;
  expect(api.switchTo).toHaveBeenCalledExactlyOnceWith("b", "");
  expect(tray.setOverlay).not.toHaveBeenCalled();
  expect(tray.pushToast).not.toHaveBeenCalled();
});

it("托盘切换未保存成功时提示并留在旧空间，重试时仍需 PIN", async () => {
  change("small");
  api.save.mockRejectedValueOnce(new Error("写入失败"));
  await switchTrayProfile("b", tray);
  expect(api.switchTo).not.toHaveBeenCalled();
  expect(tray.pushToast).toHaveBeenCalledWith({
    tone: "danger",
    title: "写入失败",
  });
  api.switchTo.mockRejectedValueOnce(new Error("[ERR_PIN_REQUIRED] 需要解锁"));
  await switchTrayProfile("b", tray);
  expect(api.save).toHaveBeenCalledTimes(2);
  expect(tray.pushToast).toHaveBeenCalledTimes(1);
  expect(tray.setOverlay).toHaveBeenCalledExactlyOnceWith({
    type: "profile-manage",
    mode: "unlock",
    targetProfileId: "b",
  });
});
