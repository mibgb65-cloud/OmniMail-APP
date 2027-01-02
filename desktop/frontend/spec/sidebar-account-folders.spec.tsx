import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { SidebarAccountSection } from "../src/components/shell/SidebarAccountSection";
import { INITIAL_ACCOUNTS } from "../src/data/accounts";
import { setCurrentLanguage } from "../src/i18n";
import {
  ArchiveUnreadDot,
  FolderListDot,
} from "../src/components/folders/FolderUnreadDot";

const workspace = {
  activeProfileId: "one",
  screen: "mail",
  accounts: ["a", "b"].map((id) => ({
    ...INITIAL_ACCOUNTS[0],
    id,
    name: id,
    protocol: "imap",
  })),
  folders: ["a", "b"].map((accountId) => ({
    accountId,
    id: "imap:" + accountId,
    path: "客户",
    delimiter: "/",
    present: true,
    selectable: true,
  })),
  setOverlay: vi.fn(),
  setScreen: vi.fn(),
  setCompactView: vi.fn(),
};
const mailStore = {
  mails: [],
  folderCounts: {} as Record<string, number>,
  activeAccountId: "a",
  activeFolder: "imap:a",
  setAccountFilter: vi.fn(),
  selectFolder: vi.fn(),
  selectAccount: vi.fn(),
  setFilterTab: vi.fn(),
  resetAdvSearch: vi.fn(),
};
const closeDrawer = vi.fn();
vi.mock("../src/state/storageHelpers", () => ({ isWailsDesktop: () => true }));
vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({ workspace, mailStore }),
}));
let root: Root;
const render = () =>
  act(() => root.render(<SidebarAccountSection onNavigate={closeDrawer} />));
const buttons = (selector: string) =>
  document.querySelectorAll<HTMLButtonElement>(selector);
beforeEach(() => {
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  setCurrentLanguage("zh-CN");
  window.localStorage.clear();
  vi.clearAllMocks();
  workspace.activeProfileId = "one";
  workspace.folders = workspace.folders.slice(0, 2);
  mailStore.folderCounts = {};
  root = createRoot(document.body.appendChild(document.createElement("div")));
  render();
});
afterEach(() =>
  act(() => {
    root.unmount();
    document.body.replaceChildren();
  }),
);

it("当前目录与其他邮箱同名时可以直接切换，独立折叠不改变筛选或关闭抽屉", () => {
  const links = buttons(".folder-link");
  expect(links).toHaveLength(2);
  expect(links[0].getAttribute("aria-current")).toBe("page");
  act(() => buttons(".account-expander")[0].click());
  expect(buttons(".folder-link")).toHaveLength(1);
  expect(mailStore.selectAccount).not.toHaveBeenCalled();
  expect(closeDrawer).not.toHaveBeenCalled();
  act(() => buttons(".folder-link")[0].click());
  expect(mailStore.setAccountFilter).toHaveBeenCalledWith("b");
  expect(mailStore.selectFolder).toHaveBeenCalledWith("imap:b");
  expect(closeDrawer).toHaveBeenCalledTimes(1);
});

it("未读红点常显，逐层折叠时提示上级，读完后清除", () => {
  workspace.folders = [
    ...workspace.folders,
    {
      ...workspace.folders[0],
      id: "imap:child",
      path: "客户/欧洲",
    },
  ];
  mailStore.folderCounts = { "imap:child": 1 };
  render();
  const dots = () => document.querySelectorAll(".folder-unread-dot");
  expect(dots()).toHaveLength(1);
  expect(dots()[0].closest(".folder-link")?.textContent).toBe("欧洲1");
  act(() => buttons(".folder-expander")[0].click());
  expect(dots()).toHaveLength(1);
  expect(dots()[0].closest(".folder-link")?.textContent).toBe("客户");
  act(() => buttons(".account-expander")[0].click());
  expect(dots()[0].closest(".account-expander")).toBe(
    buttons(".account-expander")[0],
  );
  act(() => buttons(".nav-section-toggle")[0].click());
  expect(dots()[0].closest(".nav-section-toggle")).toBeTruthy();
  mailStore.folderCounts = {};
  render();
  expect(dots()).toHaveLength(0);
});

it("图标栏按当前邮箱标出文件夹和归档未读，选中目录仍显示红点", () => {
  mailStore.folderCounts = { "imap:a": 2, "imap:b": 5, archive: 1 };
  render();
  expect(
    document.querySelector(
      '.folder-link[aria-current="page"] .folder-unread-dot',
    ),
  ).toBeTruthy();
  const rail = () =>
    act(() =>
      root.render(
        <>
          <ArchiveUnreadDot />
          <FolderListDot />
        </>,
      ),
    );
  rail();
  expect(document.querySelectorAll(".folder-unread-dot")).toHaveLength(2);
  mailStore.folderCounts = { "imap:b": 5, drafts: 7 };
  rail();
  expect(document.querySelectorAll(".folder-unread-dot")).toHaveLength(0);
});

it("折叠记录按空间隔离，新建文件夹使用目标邮箱并展开其目录", () => {
  act(() => buttons(".account-expander")[1].click());
  workspace.activeProfileId = "two";
  render();
  expect(buttons(".folder-link")).toHaveLength(2);
  workspace.activeProfileId = "one";
  render();
  expect(buttons(".folder-link")).toHaveLength(1);
  act(() => buttons(".account-create-btn")[1].click());
  expect(workspace.setOverlay).toHaveBeenCalledWith({
    type: "create-folder",
    accountId: "b",
  });
  expect(mailStore.selectAccount).not.toHaveBeenCalled();
  expect(buttons(".folder-link")).toHaveLength(2);
});
