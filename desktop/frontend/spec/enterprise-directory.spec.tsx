import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { beforeEach, afterEach, vi, expect, it } from "vitest";
import { EnterpriseDirectoryModal } from "../src/components/contacts/enterprise/EnterpriseDirectoryModal";
import { setCurrentLanguage } from "../src/i18n";
import {
  recipientValue,
  combineSuggestions,
  recipientEmails,
} from "../src/components/contacts/enterprise/recipients";
import type { Member } from "../src/services/enterpriseDirectory";

const one: Member = {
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
const two = {
  ...one,
  name: "李林",
  email: "two@example.test",
  pinyin: "lilin ll",
};
const three = {
  ...one,
  name: "拦截",
  email: "three@example.test",
  blocked: true,
};
const api = vi.hoisted(() => ({
  load: vi.fn(),
  sync: vi.fn(),
}));
const workspace = {
  accounts: [
    { id: "a", provider: "imap", email: "personal@example.test" },
    {
      id: "b",
      provider: "mail263",
      authMode: "app-password",
      imap: { host: "imap.263.net" },
      email: "work@example.test",
    },
  ],
  activeProfileId: "p",
  setOverlay: vi.fn(),
  setScreen: vi.fn(),
};
const composeStore = {
  draft: {
    id: "draft",
    accountId: "b",
    to: ["王明 <ONE@example.test>"],
    cc: [],
    bcc: ["prior@example.test"],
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
let root: Root;
function button(label: string) {
  const el = Array.from(document.querySelectorAll("button")).find(
    (b) =>
      b.textContent?.trim() === label || b.getAttribute("aria-label") === label,
  );
  if (!el) throw new Error("Missing button " + label);
  return el;
}
function click(label: string) {
  return act(async () => button(label).click());
}
beforeEach(() => {
  vi.clearAllMocks();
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
    members: [one, two, three],
    updatedAt: Date.now(),
    revision: 3,
  });
});
afterEach(async () => {
  await act(async () => root.unmount());
  vi.unstubAllGlobals();
});
it("已有缓存的邮箱直接选人，不要求输入地址或管理员凭据", async () => {
  api.load.mockResolvedValue({
    members: [one],
    updatedAt: Date.now(),
    revision: 1,
  });
  await act(async () => root.render(<EnterpriseDirectoryModal />));
  expect(api.load).toHaveBeenCalledWith("p", "b");
  expect(api.sync).not.toHaveBeenCalled();
  expect(document.body.textContent).not.toContain("联网同步已停用");
  expect(
    document.querySelectorAll("input:not([type=search]):not([type=checkbox])"),
  ).toHaveLength(0);
  expect(document.body.textContent).toContain("上次同步");
  expect(button("刷新通讯录")).toBeTruthy();
  await click(one.name + " " + one.email);
  expect(button("写邮件").disabled).toBe(false);
});
it("过期名单打开时自动同步，手动刷新后移除失效的选择", async () => {
  const cache = { members: [one], updatedAt: 1, revision: 1 };
  api.load.mockResolvedValue(cache);
  api.sync
    .mockResolvedValueOnce(cache)
    .mockResolvedValueOnce({ ...cache, members: [two], revision: 2 });
  await act(async () => root.render(<EnterpriseDirectoryModal />));
  expect(api.sync).toHaveBeenCalledWith("p", "b", false);
  await click(one.name + " " + one.email);
  expect(button("写邮件").disabled).toBe(false);
  await click("刷新通讯录");
  expect(api.sync).toHaveBeenLastCalledWith("p", "b", true);
  expect(document.body.textContent).toContain(two.email);
  expect(button("写邮件").disabled).toBe(true);
});
it("当前草稿抑制已选和拦截项，保留已有密送并维持身份", async () => {
  await act(async () =>
    root.render(<EnterpriseDirectoryModal draftId="draft" field="bcc" />),
  );
  expect(button("王明 one@example.test").disabled).toBe(true);
  expect(button("拦截 three@example.test").disabled).toBe(true);
  await click("全选");
  await click("添加");
  const apply = composeStore.setDraft.mock.calls[0][0];
  const prior = { ...composeStore.draft, subject: "未保存", body: "内容" };
  expect(apply(prior)).toEqual({
    ...prior,
    bcc: ["prior@example.test", two.name + " <two@example.test>"],
    showCcBcc: true,
  });
  const other = { ...prior, accountId: "a" };
  expect(apply(other)).toBe(other);
  expect(composeStore.openPrefilledCompose).not.toHaveBeenCalled();
});
it("支持拼音检索并从目录所属邮箱创建草稿", async () => {
  composeStore.openPrefilledCompose.mockResolvedValue({ status: "opened" });
  await act(async () => root.render(<EnterpriseDirectoryModal />));
  const input = document.querySelector('input[type="search"]')!;
  await act(async () => {
    Object.getOwnPropertyDescriptor(
      HTMLInputElement.prototype,
      "value",
    )!.set!.call(input, "wm");
    input.dispatchEvent(new Event("input", { bubbles: true }));
  });
  expect(document.body.textContent).not.toContain(two.email);
  await click("王明 one@example.test");
  await click("抄送");
  await click("王明 one@example.test");
  await click("写邮件");
  expect(composeStore.openPrefilledCompose).toHaveBeenCalledWith({
    accountId: "b",
    to: [],
    cc: ["王明 <one@example.test>"],
    bcc: [],
  });
});
it("拒绝把显示名中的分隔符转成额外收件人", () => {
  expect(recipientValue({ ...one, name: "Team, another@example.test" })).toBe(
    one.email,
  );
  expect(
    combineSuggestions(
      [],
      [one, one, two, three],
      recipientEmails(["old <TWO@example.test>"]),
    ),
  ).toEqual([one]);
});
