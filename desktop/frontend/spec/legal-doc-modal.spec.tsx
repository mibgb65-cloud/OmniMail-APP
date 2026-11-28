import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { LegalDocModal } from "../src/components/onboarding/LegalDocModal";
import { AboutTab } from "../src/components/settings/ShortcutsAndAboutTabs";
import { setCurrentLanguage } from "../src/i18n";
import {
  OFFICIAL_PRIVACY_URL,
  OFFICIAL_TERMS_URL,
  OFFICIAL_WEBSITE_URL,
} from "../src/services/updaterApi";

const openSafeExternalUrlMock = vi.fn(async () => undefined);
const setOverlayMock = vi.fn();

vi.mock("../src/state/desktopActions", () => ({
  openSafeExternalUrl: (url: string) => openSafeExternalUrlMock(url),
}));

vi.mock("../src/components/settings/AboutVersionCard", () => ({
  AboutVersionCard: () => null,
}));

vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({
    workspace: {
      accounts: [{ id: "acc-gmail" }],
      setOverlay: setOverlayMock,
    },
    updateStore: {
      buildInfo: {
        version: "v0.0.2",
        channel: "stable",
        buildTime: "2026-11-28T00:00:00Z",
        platform: "windows",
        arch: "amd64",
        isAlpha: false,
        isBeta: false,
        isPrerelease: false,
      },
      prefs: {
        autoCheckUpdates: true,
        updateChannel: "stable",
        skippedVersion: "",
        lastUpdateCheckAt: 0,
      },
      checkResult: null,
      setAutoCheck: vi.fn(),
      setChannel: vi.fn(),
    },
  }),
}));

let root: Root;

beforeEach(() => {
  Object.assign(globalThis, {
    IS_REACT_ACT_ENVIRONMENT: true,
    ResizeObserver: class {
      observe() {}
      unobserve() {}
      disconnect() {}
    },
  });
  openSafeExternalUrlMock.mockClear();
  setOverlayMock.mockClear();
  setCurrentLanguage("en-US");
  document.body.innerHTML = "<div id='mount'></div>";
  root = createRoot(document.getElementById("mount")!);
});

afterEach(async () => {
  await act(async () => root.unmount());
  setCurrentLanguage("zh-CN");
});

it("renders V1.1 Google Limited Use disclosure and opens official privacy/terms URLs", async () => {
  await act(async () => {
    root.render(<LegalDocModal doc="privacy" />);
  });
  expect(document.body.textContent).toContain("Official · V1.1");
  expect(document.body.textContent).toContain(
    "Google API Services User Data Policy, including the Limited Use requirements",
  );

  const onlineBtn = Array.from(document.querySelectorAll("button")).find((b) =>
    b.textContent?.includes("View Online"),
  );
  expect(onlineBtn).toBeDefined();
  await act(async () => {
    onlineBtn?.click();
  });
  expect(openSafeExternalUrlMock).toHaveBeenCalledWith(OFFICIAL_PRIVACY_URL);

  await act(async () => {
    root.render(<LegalDocModal doc="terms" />);
  });
  const termsOnlineBtn = Array.from(document.querySelectorAll("button")).find(
    (b) => b.textContent?.includes("View Online"),
  );
  await act(async () => {
    termsOnlineBtn?.click();
  });
  expect(openSafeExternalUrlMock).toHaveBeenCalledWith(OFFICIAL_TERMS_URL);
});

it("opens official website from AboutTab links card", async () => {
  await act(async () => {
    root.render(<AboutTab />);
  });
  const siteBtn = Array.from(document.querySelectorAll("button")).find((b) =>
    b.textContent?.includes("Official Website"),
  );
  expect(siteBtn).toBeDefined();
  await act(async () => {
    siteBtn?.click();
  });
  expect(openSafeExternalUrlMock).toHaveBeenCalledWith(OFFICIAL_WEBSITE_URL);
});
