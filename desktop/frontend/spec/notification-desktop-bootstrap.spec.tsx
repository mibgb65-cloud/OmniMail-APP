import { StrictMode, act } from "react";
import { createRoot } from "react-dom/client";
import { expect, it, vi } from "vitest";
import { useDesktopBootstrap } from "../src/state/useDesktopBootstrap";

const target = { profileId: "p", accountId: "a", mailId: "m" };
const getBootstrapState = vi.hoisted(() => vi.fn());
vi.mock("../bindings/omnimail/desktopservice", () => ({
  GetBootstrapState: getBootstrapState,
}));

it("StrictMode 冷启动仅读取一次通知意图，在空间就绪后交给公共导航入口", async () => {
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  getBootstrapState.mockResolvedValue({
    storage: {},
    preferences: { themePreference: "light" },
    bootstrap: { initialized: true },
    launchIntent: { openMail: target },
  });
  const open = vi.fn();
  const ready = vi.fn();
  const setOverlay = vi.fn();
  let finishProfiles: (() => void) | undefined;
  const refreshProfilesAndAccounts = () =>
    new Promise<{ requiresUnlock: boolean; launchBehavior: "ask-on-launch" }>(
      (resolve) => {
        finishProfiles = () =>
          resolve({ requiresUnlock: false, launchBehavior: "ask-on-launch" });
      },
    );
  function Fixture() {
    useDesktopBootstrap({
      setStorage: vi.fn(),
      applySettingsFromBackend: vi.fn(),
      refreshProfilesAndAccounts,
      setScreen: vi.fn(),
      onTrayCompose: vi.fn(),
      onOpenExternalFile: vi.fn(),
      setOverlay,
      onOpenNotification: open,
      onNotificationReady: ready,
    });
    return null;
  }
  const root = createRoot(document.createElement("div"));
  try {
    await act(async () =>
      root.render(
        <StrictMode>
          <Fixture />
        </StrictMode>,
      ),
    );
    expect(getBootstrapState).toHaveBeenCalledTimes(1);
    expect(open).not.toHaveBeenCalled();
    await act(async () => finishProfiles?.());
    expect(open).toHaveBeenCalledExactlyOnceWith(target, true);
    expect(ready).toHaveBeenCalledExactlyOnceWith(true);
    expect(setOverlay).not.toHaveBeenCalled();
  } finally {
    await act(async () => root.unmount());
  }
});
