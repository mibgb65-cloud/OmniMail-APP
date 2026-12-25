import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { beforeEach, afterEach, vi, expect, it } from "vitest";
import { EnterpriseDirectoryModal } from "../src/components/contacts/enterprise/EnterpriseDirectoryModal";
import { RecipientInputRow } from "../src/components/compose/RecipientInputRow";
import { setCurrentLanguage } from "../src/i18n";
import { INITIAL_CONTACTS } from "../src/data/contacts";

const group = "业务 / 海外";
const one = {
  ...INITIAL_CONTACTS[0],
  name: "本机甲",
  email: "a@example.test",
  groups: [group],
  alternateEmails: ["alias@example.test"],
  blocked: false,
};
const two = {
  ...one,
  name: "乙",
  email: "b@example.test",
  alternateEmails: [],
};
const contacts = [
  one,
  two,
  { ...two, email: "c@example.test", blocked: true },
  { ...two, email: "d@sub.spam.test" },
];
const accounts = [
  { id: "a", email: "sender@example.test", provider: "imap" },
  {
    id: "b",
    email: "corp@example.test",
    provider: "mail263",
    authMode: "app-password",
    imap: { host: "imap.263.net" },
  },
];
const workspace = {
  accounts,
  activeProfileId: "space",
  setOverlay: vi.fn(),
  contacts,
  contactGroupNames: ["空组", group],
  blacklist: [{ kind: "domain", target: "spam.test" }],
};
const composeStore = {
  draft: {
    id: "draft",
    accountId: "a",
    to: [] as string[],
    cc: [],
    bcc: ["ALIAS@example.test"],
  },
  setDraft: vi.fn(),
};
const api = vi.hoisted(() => ({
  load: vi.fn(),
  sync: vi.fn(),
  suggest: vi.fn(),
}));
vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({ workspace, composeStore }),
}));
vi.mock("../src/services/enterpriseDirectory", () => ({
  enterpriseDirectory: api,
}));
let root: Root;
function button(label: string) {
  const node = Array.from(document.querySelectorAll("button")).find(
    (b) =>
      b.textContent?.trim() === label || b.getAttribute("aria-label") === label,
  );
  if (!node) throw new Error("Missing " + label);
  return node;
}
const click = (label: string) => act(async () => button(label).click());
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
  composeStore.draft.accountId = "a";
  composeStore.draft.bcc = ["ALIAS@example.test"];
});
afterEach(async () => {
  await act(async () => root.unmount());
  vi.unstubAllGlobals();
});

it("普通邮箱能从抄送栏选择分组，跳过主地址、别名、拦截项及已在草稿中的成员", async () => {
  await act(async () =>
    root.render(<EnterpriseDirectoryModal draftId="draft" field="cc" />),
  );
  expect(api.load).not.toHaveBeenCalled();
  expect(api.sync).not.toHaveBeenCalled();
  expect(document.body.textContent).not.toContain("企业通讯录");
  await click("联系人分组");
  expect(button("本机甲 a@example.test").disabled).toBe(true);
  expect(button("乙 d@sub.spam.test").disabled).toBe(true);
  await click("全选");
  await click("添加");
  const update = composeStore.setDraft.mock.calls[0][0];
  expect(update(composeStore.draft)).toMatchObject({
    cc: ["乙 <b@example.test>"],
    showCcBcc: true,
  });
  expect(update({ ...composeStore.draft, to: [two.email] }).cc).toEqual([]);
});

it("切换来源保留选择，企业成员别名出现于本机列表时跳过重复", async () => {
  composeStore.draft.accountId = "b";
  composeStore.draft.bcc = [];
  api.load.mockResolvedValue({
    updatedAt: Date.now(),
    members: [
      {
        ...two,
        department: "测试",
        name: "同事",
        email: "work@example.test",
        aliases: [two.email],
      },
    ],
  });
  await act(async () =>
    root.render(<EnterpriseDirectoryModal draftId="draft" />),
  );
  await click("企业通讯录");
  await click("同事 work@example.test");
  await click("本地通讯录");
  expect(button("乙 b@example.test").disabled).toBe(true);
  await click("抄送");
  await click("本机甲 a@example.test");
  await click("添加");
  expect(
    composeStore.setDraft.mock.calls[0][0](composeStore.draft),
  ).toMatchObject({
    to: ["同事 <work@example.test>"],
    cc: ["本机甲 <a@example.test>"],
  });
});

it("普通邮箱的输入框支持打开选人窗口，组名联想提示可添加人数并展开到当前栏", async () => {
  const change = vi.fn();
  await act(async () =>
    root.render(
      <RecipientInputRow
        field="to"
        label="收件人"
        values={[]}
        contacts={contacts}
        onChange={change}
      />,
    ),
  );
  await click("从通讯录选择收件人");
  expect(workspace.setOverlay).toHaveBeenCalledWith({
    type: "enterprise-directory",
    draftId: "draft",
    field: "to",
  });
  const input = document.querySelector("input")!;
  await act(async () => {
    Object.getOwnPropertyDescriptor(
      HTMLInputElement.prototype,
      "value",
    )!.set!.call(input, "海外");
    input.dispatchEvent(new Event("input", { bubbles: true }));
  });
  const option = document.querySelector<HTMLButtonElement>("[role=option]")!;
  expect(option.textContent).toContain("可添加 1 人");
  await act(async () => option.click());
  expect(change).toHaveBeenCalledExactlyOnceWith(["乙 <b@example.test>"]);
});
