import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { ProfileSwitchList } from "../src/components/overlays/ProfileSwitchList";
import { WorkspaceMenuActions } from "../src/components/shell/WorkspaceMenuActions";

const setOverlay = vi.fn();
const updateProfile = vi.fn();
const setLaunchBehavior = vi.fn();
vi.mock("../src/services/backendClient", () => ({
  profileApi: { updateProfile: (request: unknown) => updateProfile(request) },
}));
vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({
    workspace: {
      setOverlay,
      setLaunchBehavior,
      activeProfileId: "personal",
      activeProfile: { id: "personal" },
      profiles: [
        {
          id: "personal",
          name: "  example",
          color: "#4179ff",
          accountCount: 0,
        },
        { id: "work", name: "工作", locked: true, accountCount: 1 },
      ],
      accounts: [{}, {}],
    },
    updateStore: { chipVisible: true, buildInfo: { platform: "windows" } },
  }),
}));

let root: Root;
beforeEach(() => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  document.body.innerHTML = "<div id='mount'></div>";
  root = createRoot(document.getElementById("mount")!);
});
afterEach(async () => {
  await act(async () => root.unmount());
  vi.unstubAllGlobals();
  vi.clearAllMocks();
});

it("管理列表显示空间首字和邮箱数，当前空间使用实时数量并可修改启动偏好", async () => {
  await act(async () =>
    root.render(
      <ProfileSwitchList
        busy={false}
        askOnLaunch={false}
        onSaving={vi.fn()}
        onError={vi.fn()}
        onSelectSwitch={vi.fn()}
        onSelectUnlock={vi.fn()}
      />,
    ),
  );
  const [current, locked] = document.querySelectorAll(".space-manage-row");
  expect(current.querySelector(".space-symbol")?.textContent).toBe("E");
  expect(current.querySelector("small")?.textContent).toContain("2");
  expect(current.querySelector(".space-check")).not.toBeNull();
  expect(locked.querySelector(".space-symbol")?.textContent).toBe("工");
  expect(locked.querySelector("small")?.textContent).toContain("1");
  expect(locked.querySelector(".space-lock")).not.toBeNull();
  const toggle = document.querySelector<HTMLButtonElement>('[role="switch"]')!;
  expect(toggle.getAttribute("aria-label")).toBeTruthy();
  await act(async () => toggle.click());
  expect(updateProfile).toHaveBeenCalledWith({
    id: "personal",
    launchBehavior: "ask-on-launch",
  });
  expect(setLaunchBehavior).toHaveBeenCalledWith("ask-on-launch");
});

it.each([859, 860])(
  "%i 像素可从空间菜单进通用设置，窄窗另有更新入口",
  async (width) => {
    vi.stubGlobal("innerWidth", width);
    const dismiss = vi.fn();
    await act(async () =>
      root.render(
        <WorkspaceMenuActions
          dismiss={dismiss}
          manage={vi.fn()}
          lock={vi.fn()}
        />,
      ),
    );
    const settings =
      document.querySelector<HTMLButtonElement>(".space-settings")!;
    expect(settings.textContent).toContain("Ctrl+,");
    await act(async () => settings.click());
    expect(dismiss).toHaveBeenCalledOnce();
    expect(setOverlay).toHaveBeenCalledWith({
      type: "settings",
      tab: "general",
    });
    const update = document.querySelector<HTMLButtonElement>(".space-update");
    expect(Boolean(update)).toBe(width < 860);
    if (update) {
      await act(async () => update.click());
      expect(setOverlay).toHaveBeenLastCalledWith({
        type: "settings",
        tab: "about",
      });
    }
  },
);
