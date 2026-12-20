import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { SidebarAccountSection } from "../src/components/shell/SidebarAccountSection";
import { INITIAL_ACCOUNTS } from "../src/data/accounts";
import { setCurrentLanguage } from "../src/i18n";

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
  activeAccountId: "a",
  activeFolder: "imap:a",
  setAccountFilter: vi.fn(),
  selectFolder: vi.fn(),
  selectAccount: vi.fn(),
  setFilterTab: vi.fn(),
  resetAdvSearch: vi.fn(),
};
const closeDrawer = vi.fn();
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
