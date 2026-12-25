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
  api.load.mockResolvedValue({
    members: [member],
    updatedAt: Date.now(),
    revision: 1,
  });
  api.sync.mockResolvedValue({
    members: [member],
    updatedAt: Date.now(),
    revision: 1,
  });
});
afterEach(async () => {
  await act(async () => root.unmount());
  vi.unstubAllGlobals();
});
it("没有联网来源时可查看缓存并切换本机通讯录", async () => {
  await act(async () =>
    root.render(<EnterpriseDirectoryModal draftId="draft" field="to" />),
  );
  expect(api.sync).not.toHaveBeenCalled();
  expect(document.body.textContent).toContain("本机联系人");
  await act(async () => button("企业通讯录").click());
  expect(button("刷新通讯录").disabled).toBe(false);
  expect(document.body.textContent).toContain("王明");
  expect(
    document.querySelector('button[aria-label="刷新通讯录"]'),
  ).not.toBeNull();
  expect(api.sync).not.toHaveBeenCalled();
  await act(async () => button("本地通讯录").click());
  expect(document.body.textContent).toContain("本机联系人");
  expect(document.body.textContent).not.toContain("联网同步已停用");
  await act(async () => button("本机联系人 local@example.test").click());
  expect(button("添加").disabled).toBe(false);
});

it("名单读取失败后可以重试，刷新会核对已选成员与拦截状态", async () => {
  const reload = "刷新通讯录";
  const person = member.name + " " + member.email;
  api.load.mockRejectedValueOnce(new Error("read failed"));
  await act(async () => root.render(<EnterpriseDirectoryModal />));
  expect(document.querySelector('[role="alert"]')?.textContent).toContain(
    "读取失败",
  );
  await act(async () => button(reload).click());
  await act(async () => button(person).click());
  expect(button("写邮件").disabled).toBe(false);
  const blocked = {
    members: [{ ...member, blocked: true }],
    updatedAt: Date.now(),
    revision: 2,
  };
  let finish!: (value: unknown) => void;
  api.load.mockResolvedValueOnce(blocked);
  api.sync.mockReturnValueOnce(
    new Promise((resolve) => {
      finish = resolve;
    }),
  );
  await act(async () => button(reload).click());
  expect(button(reload).disabled).toBe(true);
  expect(button("写邮件").disabled).toBe(true);
  await act(async () => finish(blocked));
  expect(button(person).disabled).toBe(true);
  expect(document.querySelector('[role="alert"]')).toBeNull();
  expect(api.load).toHaveBeenLastCalledWith("p", "b");
  expect(api.sync).toHaveBeenLastCalledWith("p", "b", true);
});

it("写信时按分组全选包含大小写差异的成员，跳过屏蔽地址", async () => {
  const contact = workspace.contacts[0]!;
  workspace.contacts = ["Team", "team", "TEAM", "team", "Other"].map(
    (name, i) => ({
      ...contact,
      id: "member-" + i,
      email: "member" + i + "@example.test",
      name: "成员" + i,
      groups: [name],
      blocked: i === 3,
    }),
  );
  await act(async () =>
    root.render(<EnterpriseDirectoryModal draftId="draft" field="to" />),
  );
  await act(async () => button("联系人分组").click());
  await act(async () => button("全选").click());
  await act(async () => button("添加").click());
  const update = composeStore.setDraft.mock.calls[0]?.[0];
  expect(update).toBeTypeOf("function");
  expect(update(composeStore.draft).to).toEqual([
    "成员0 <member0@example.test>",
    "成员1 <member1@example.test>",
    "成员2 <member2@example.test>",
  ]);
});
