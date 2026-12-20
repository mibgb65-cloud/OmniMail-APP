import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { INITIAL_ACCOUNTS } from "../src/data/accounts";
import { setCurrentLanguage } from "../src/i18n";
import { SidebarAccountSection } from "../src/components/shell/SidebarAccountSection";
import {
  getAccountsCollapseStorageKey,
  useSidebarAccountsCollapse,
} from "../src/components/shell/useSidebarAccountsCollapse";
import type { EmailAccount } from "../src/types/account";

const mockState = {
  profileId: "profile-1",
  accounts: [] as EmailAccount[],
  activeAccountId: null as string | null,
  setOverlay: vi.fn(),
  setScreen: vi.fn(),
  selectAccount: vi.fn(),
};

vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({
    workspace: {
      activeProfileId: mockState.profileId,
      screen: "mail",
      accounts: mockState.accounts,
      setOverlay: mockState.setOverlay,
      setScreen: mockState.setScreen,
    },
    mailStore: {
      mails: [],
      activeAccountId: mockState.activeAccountId,
      selectAccount: mockState.selectAccount,
    },
    triggerSyncAccount: vi.fn(),
    requestMarkAllRead: vi.fn(),
  }),
}));

vi.mock("../src/state/storageHelpers", () => ({
  isWailsDesktop: () => true,
}));

function makeAccounts(count: number): EmailAccount[] {
  return Array.from({ length: count }, (_, idx) => ({
    ...INITIAL_ACCOUNTS[0],
    id: `acc-${idx + 1}`,
    name: `邮箱 ${idx + 1}`,
    shortTag: `邮箱${idx + 1}`,
    email: `user${idx + 1}@example.test`,
    status: idx === 2 ? "error" : "connected",
    unreadCount: idx % 3,
  }));
}

let root: Root;

beforeEach(() => {
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  setCurrentLanguage("zh-CN");
  window.localStorage.clear();
  vi.clearAllMocks();
  mockState.profileId = "profile-1";
  mockState.accounts = makeAccounts(30);
  mockState.activeAccountId = null;
  root = createRoot(document.body.appendChild(document.createElement("div")));
});

afterEach(() => {
  act(() => {
    root.unmount();
    document.body.replaceChildren();
  });
});

it("30 个账户支持收起展开、保留独立添加按钮并跨重挂载持久化", () => {
  act(() => root.render(<SidebarAccountSection />));

  const toggle = document.querySelector<HTMLButtonElement>(
    ".nav-section-toggle",
  );
  const addBtn = document.querySelector<HTMLButtonElement>(
    ".nav-section-action",
  );
  expect(toggle).not.toBeNull();
  expect(addBtn).not.toBeNull();
  expect(toggle?.querySelector("button")).toBeNull();
  expect(toggle?.getAttribute("aria-expanded")).toBe("true");
  const listId = toggle?.getAttribute("aria-controls") ?? "";
  expect(listId.length).toBeGreaterThan(0);
  expect(document.getElementById(listId)).not.toBeNull();
  expect(document.querySelectorAll(".account-row")).toHaveLength(30);

  // 点击标题收起后隐藏账户行，保留总数、异常圆点与独立添加入口
  act(() => toggle?.click());
  expect(toggle?.getAttribute("aria-expanded")).toBe("false");
  expect(toggle?.textContent).toContain("邮箱账户 (30)");
  expect(document.querySelectorAll(".account-row")).toHaveLength(0);
  const issueDot = document.querySelector(".nav-section-issue-dot");
  expect(issueDot?.getAttribute("role")).toBe("img");
  expect(document.querySelector(".sidebar-account-filter-pill")).toBeNull();
  expect(
    window.localStorage.getItem(getAccountsCollapseStorageKey("profile-1")),
  ).toBe("1");

  // 点击右侧 ＋添加 触发弹窗且不会误展开列表
  act(() => addBtn?.click());
  expect(mockState.setOverlay).toHaveBeenCalledWith({ type: "add-account" });
  expect(toggle?.getAttribute("aria-expanded")).toBe("false");
  expect(document.querySelectorAll(".account-row")).toHaveLength(0);

  // 卸载重挂载后恢复收起态，展开时才显示当前选中的邮箱
  mockState.activeAccountId = "acc-1";
  act(() => root.unmount());
  const container = document.body.appendChild(document.createElement("div"));
  root = createRoot(container);
  act(() => root.render(<SidebarAccountSection />));

  const remountToggle = document.querySelector<HTMLButtonElement>(
    ".nav-section-toggle",
  );
  expect(remountToggle?.getAttribute("aria-expanded")).toBe("false");
  expect(document.querySelectorAll(".account-row")).toHaveLength(0);
  expect(document.querySelector(".sidebar-account-filter-pill")).toBeNull();
  act(() => remountToggle?.click());
  expect(document.querySelectorAll(".account-selected-dot")).toHaveLength(1);
});

it("只在当前邮箱名称旁显示实心点，再点一次恢复全部邮箱", () => {
  mockState.activeAccountId = "acc-2";
  act(() => root.render(<SidebarAccountSection />));
  expect(document.body.textContent).not.toContain("仅看");
  const selected = document.querySelector<HTMLButtonElement>(
    '.account-row-main-btn[aria-pressed="true"]',
  );
  expect(selected?.textContent).toContain("邮箱 2");
  expect(selected?.querySelector(".account-selected-dot")).not.toBeNull();
  expect(document.querySelectorAll(".account-selected-dot")).toHaveLength(1);
  act(() => selected?.click());
  expect(mockState.selectAccount).toHaveBeenCalledWith("acc-2");
  mockState.activeAccountId = null;
  act(() => root.render(<SidebarAccountSection />));
  expect(document.querySelector(".account-selected-dot")).toBeNull();
});

it("零账户时不折叠隐藏，始终展示空态添加引导卡", () => {
  window.localStorage.setItem(getAccountsCollapseStorageKey("profile-1"), "1");
  mockState.accounts = [];
  act(() => root.render(<SidebarAccountSection />));

  expect(document.querySelector(".account-empty-card")).not.toBeNull();
  expect(document.querySelector(".nav-section-toggle")).toBeNull();
});

it("useSidebarAccountsCollapse 切换空间独立记忆、不重复读存储且双实例实时同步", () => {
  window.localStorage.setItem(getAccountsCollapseStorageKey("prof-a"), "1");
  window.localStorage.setItem(getAccountsCollapseStorageKey("prof-b"), "0");

  function Probe({ id, profileId }: { id: string; profileId: string }) {
    const { isCollapsed, toggleCollapsed } =
      useSidebarAccountsCollapse(profileId);
    return (
      <button type="button" id={id} onClick={toggleCollapsed}>
        {String(isCollapsed)}
      </button>
    );
  }

  const renderPair = (profileId: string) =>
    act(() =>
      root.render(
        <>
          <Probe id="wide" profileId={profileId} />
          <Probe id="drawer" profileId={profileId} />
        </>,
      ),
    );

  const getItemSpy = vi.spyOn(Storage.prototype, "getItem");
  renderPair("prof-a");
  expect(document.getElementById("wide")?.textContent).toBe("true");
  expect(document.getElementById("drawer")?.textContent).toBe("true");

  // 切换到 prof-b 仅读存储一次，后续同空间重渲染不再重复调用 getItem
  getItemSpy.mockClear();
  renderPair("prof-b");
  expect(document.getElementById("wide")?.textContent).toBe("false");
  const readsAfterSwitch = getItemSpy.mock.calls.length;
  expect(readsAfterSwitch).toBe(2);

  renderPair("prof-b");
  expect(getItemSpy.mock.calls.length).toBe(readsAfterSwitch);

  // 点击宽侧栏实例，窄抽屉实例通过自定义事件实时同步
  act(() => document.getElementById("wide")?.click());
  expect(document.getElementById("wide")?.textContent).toBe("true");
  expect(document.getElementById("drawer")?.textContent).toBe("true");
  getItemSpy.mockRestore();
});
