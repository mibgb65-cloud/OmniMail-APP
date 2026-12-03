import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { INITIAL_ACCOUNTS } from "../src/data/accounts";
import { setCurrentLanguage } from "../src/i18n";
import { LeftNavDrawer } from "../src/components/shell/LeftNavDrawer";
import type { EmailAccount } from "../src/types/account";

const state = vi.hoisted(() => ({
  activeProfileId: "prof-1",
  accounts: [] as EmailAccount[],
  folderCounts: {} as Record<string, number>,
  activeFolder: "inbox",
  searchQuery: "",
  setOverlay: vi.fn(),
  setScreen: vi.fn(),
  setLeftNavOpen: vi.fn(),
  selectAccount: vi.fn(),
  selectFolder: vi.fn(),
}));

vi.mock("../src/state/storageHelpers", () => ({
  isWailsDesktop: () => true,
}));

vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({
    workspace: {
      activeProfileId: state.activeProfileId,
      activeProfile: { id: state.activeProfileId, name: "个人", badge: "个" },
      profiles: [{ id: state.activeProfileId, name: "个人", badge: "个" }],
      screen: "mail",
      accounts: state.accounts,
      contacts: [],
      setOverlay: state.setOverlay,
      setScreen: state.setScreen,
      setLeftNavOpen: state.setLeftNavOpen,
    },
    mailStore: {
      mails: [],
      labels: [],
      labelCounts: {},
      folderCounts: state.folderCounts,
      activeFolder: state.activeFolder,
      activeAccountId: null,
      activeLabelId: null,
      searchQuery: state.searchQuery,
      selectAccount: state.selectAccount,
      selectFolder: state.selectFolder,
      selectLabel: vi.fn(),
    },
    composeStore: { openNewCompose: vi.fn() },
    museStore: { status: { bound: false, verifiedEmail: "" } },
    workBuddyStore: { accounts: [], activeAccount: null, messages: [] },
    triggerSyncAccount: vi.fn(),
    requestMarkAllRead: vi.fn(),
  }),
}));

let root: Root;

beforeEach(() => {
  vi.stubGlobal(
    "ResizeObserver",
    class {
      observe() {}
      disconnect() {}
    },
  );
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  setCurrentLanguage("zh-CN");
  window.localStorage.clear();
  vi.clearAllMocks();
  state.accounts = [{ ...INITIAL_ACCOUNTS[0], id: "acc-1" }];
  state.folderCounts = {};
  state.activeFolder = "inbox";
  state.searchQuery = "";
  root = createRoot(document.body.appendChild(document.createElement("div")));
});

afterEach(() => {
  act(() => {
    root.unmount();
    document.body.replaceChildren();
  });
  vi.unstubAllGlobals();
});

it("窄窗口抽屉在有待发或定时邮件时展示入口并可导航关闭，清零后隐藏", () => {
  state.folderCounts = { outbox: 1, scheduled: 2 };
  act(() => root.render(<LeftNavDrawer />));

  const findBtn = (label: string) =>
    [...document.querySelectorAll("button")].find((btn) =>
      btn.textContent?.includes(label),
    );
  const outboxBtn = findBtn("待发送队列");
  const scheduledBtn = findBtn("定时邮件");
  expect(outboxBtn?.textContent).toContain("1");
  expect(scheduledBtn?.textContent).toContain("2");

  act(() => outboxBtn?.click());
  expect(state.setScreen).toHaveBeenCalledWith("mail");
  expect(state.selectFolder).toHaveBeenCalledWith("outbox");
  expect(state.setLeftNavOpen).toHaveBeenCalledWith(false);

  act(() => scheduledBtn?.click());
  expect(state.selectFolder).toHaveBeenCalledWith("scheduled");
  expect(state.setLeftNavOpen).toHaveBeenCalledTimes(2);

  state.activeFolder = "outbox";
  state.searchQuery = "";
  act(() => root.render(<LeftNavDrawer />));
  expect(findBtn("待发送队列")?.classList.contains("active")).toBe(true);

  // 搜索态下与核心文件夹一致，待发入口不显示激活高亮
  state.searchQuery = "invoice";
  act(() => root.render(<LeftNavDrawer />));
  expect(findBtn("待发送队列")?.classList.contains("active")).toBe(false);

  state.folderCounts = { outbox: 0, scheduled: 0 };
  act(() => root.render(<LeftNavDrawer />));
  expect(findBtn("待发送队列")).toBeUndefined();
  expect(findBtn("定时邮件")).toBeUndefined();
});
