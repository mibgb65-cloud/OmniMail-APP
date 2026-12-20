import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { beforeEach, afterEach, vi, expect, it } from "vitest";
import { EnterpriseDirectoryModal } from "../src/components/contacts/enterprise/EnterpriseDirectoryModal";
import { setCurrentLanguage } from "../src/i18n";
import type { Member } from "../src/services/enterpriseDirectory";
import type { ContactItem } from "../src/types/workspace";

const member: Member = {
  name: "王明",
  email: "one@example.test",
  department: "设计部",
  title: "设计师",
  phone: "100",
  mobile: "",
  fax: "",
  pinyin: "wangming wm",
  blocked: false,
};
const api = vi.hoisted(() => ({ load: vi.fn(), sync: vi.fn() }));
const workspace = {
  accounts: [
    {
      id: "b",
      provider: "mail263",
      authMode: "app-password",
      imap: { host: "imap.263.net" },
      email: "work@example.test",
    },
  ],
  activeProfileId: "p",
  contacts: [] as ContactItem[],
  contactGroupNames: [] as string[],
  blacklist: [],
  setOverlay: vi.fn(),
  setScreen: vi.fn(),
};
const composeStore = {
  draft: {
    id: "draft",
    accountId: "b",
    to: [],
    cc: [],
    bcc: [],
    showCcBcc: false,
  },
  openPrefilledCompose: vi.fn(),
  setDraft: vi.fn(),
};
vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({
    workspace,
    composeStore,
    toastStore: { pushToast: vi.fn() },
  }),
}));
vi.mock("../src/services/enterpriseDirectory", () => ({
  enterpriseDirectory: api,
}));
vi.mock("../src/services/backendClient", () => ({
  parseBackendError: () => ({ message: "error" }),
}));
let root: Root;
function button(label: string) {
  const el = Array.from(document.querySelectorAll("button")).find(
    (b) =>
      b.textContent?.trim() === label || b.getAttribute("aria-label") === label,
  );
  if (!el) throw new Error("Missing button " + label);
  return el as HTMLButtonElement;
}
beforeEach(() => {
  vi.clearAllMocks();
  workspace.contacts = [
    {
      id: "local-1",
      name: "本机联系人",
      email: "local@example.test",
      alternateEmails: [],
      avatarText: "本",
      avatarTone: "blue",
      company: "本地",
      title: "同事",
      sourceAccountId: "b",
      sourceTag: "工作",
      groups: [],
      vip: false,
      blocked: false,
      mailCount: 1,
      lastContactAt: 1,
      lastContactText: "暂无往来",
    },
  ];
  setCurrentLanguage("zh-CN");
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  vi.stubGlobal(
    "ResizeObserver",
    class {
      observe() {}
      unobserve() {}
      disconnect() {}
    },
  );
  document.body.innerHTML = "<div id='mount'></div>";
  root = createRoot(document.getElementById("mount")!);
  api.load.mockResolvedValue({ members: [member], updatedAt: 1, revision: 1 });
});
afterEach(async () => {
  await act(async () => root.unmount());
  vi.unstubAllGlobals();
});
it("停用后仍可查看缓存目录并切换本机通讯录，且不触发联网同步", async () => {
  await act(async () =>
    root.render(<EnterpriseDirectoryModal draftId="draft" field="to" />),
  );
  expect(api.sync).not.toHaveBeenCalled();
  expect(document.body.textContent).toContain("本机联系人");
  await act(async () => button("企业通讯录").click());
  expect(document.body.textContent).toContain("联网同步已停用");
  expect(document.body.textContent).toContain("王明");
  expect(document.querySelector('button[aria-label="刷新通讯录"]')).toBeNull();
  expect(api.sync).not.toHaveBeenCalled();
  await act(async () => button("本机通讯录").click());
  expect(document.body.textContent).toContain("本机联系人");
  expect(document.body.textContent).not.toContain("联网同步已停用");
  await act(async () => button("本机联系人 local@example.test").click());
  expect(button("确定").disabled).toBe(false);
});
