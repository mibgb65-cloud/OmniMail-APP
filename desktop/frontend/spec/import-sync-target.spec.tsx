import { act } from "react";
import { createRoot } from "react-dom/client";
import { beforeEach, afterEach, it, expect, vi } from "vitest";
import {
  SyncReview,
  type SyncPlan,
} from "../src/components/overlays/mail-import/sync/SyncReview";

const targets = [
  "INBOX",
  "Listmonk",
  "客户",
  "客户.订单",
  "无子目录",
  "仅父级",
  "归档",
  "Sent",
].map((path, i) => ({
  id: String(i),
  path,
  delimiter: ".",
  selectable: i !== 5,
  canCreate: i !== 4,
  role: i === 0 ? "inbox" : "custom",
}));
const plan: SyncPlan = {
  id: "p",
  accountId: "a",
  email: "test@example.test",
  total: 0,
  folders: 1,
  matched: 0,
  textOnly: 0,
  incomplete: 0,
  missing: [
    "根目录 - 邮箱",
    "根目录 - 邮箱/IPM_SUBTREE",
    "根目录 - 邮箱/IPM_SUBTREE/Listmonk",
  ],
  unavailable: [],
  targets,
  suggestedId: "1",
  suggestedName: "Listmonk",
  delimiter: ".",
};
const onSync = vi.fn();
const cancel = vi.fn();
let host: HTMLElement;
let root: ReturnType<typeof createRoot>;
async function show(p: SyncPlan = plan) {
  await act(async () =>
    root.render(
      <SyncReview
        key={p.id}
        plan={p}
        onSync={onSync}
        onCancel={cancel}
        busy={false}
      />,
    ),
  );
}
function button(name: string) {
  const button = Array.from(host.querySelectorAll("button")).find(
    (el) => el.textContent?.trim() === name,
  );
  if (!button) throw Error(name);
  return button;
}
async function click(name: string) {
  await act(async () => button(name).click());
}
async function change(selector: string, value: string) {
  const input = host.querySelector(selector)!;
  await act(async () => {
    Object.getOwnPropertyDescriptor(
      HTMLInputElement.prototype,
      "value",
    )?.set?.call(input, value);
    input.dispatchEvent(new Event("input", { bubbles: true }));
  });
}
beforeEach(() => {
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  host = document.createElement("div");
  document.body.appendChild(host);
  root = createRoot(host);
});
afterEach(async () => {
  await act(async () => root.unmount());
  host.remove();
  vi.clearAllMocks();
  vi.unstubAllGlobals();
});

it("旧 Outlook 空目录先选中同名云端目录，允许搜索并改选", async () => {
  await show();
  expect(button("Listmonk").getAttribute("aria-checked")).toBe("true");
  expect(host.textContent).not.toContain("IPM_SUBTREE");
  expect(host.textContent).not.toContain("仅父级");
  await change('input[type="search"]', "订单");
  await click("客户 / 订单");
  expect(onSync).not.toHaveBeenCalled();
  await click("合并文件夹");
  expect(onSync).toHaveBeenCalledExactlyOnceWith({
    create: false,
    folderId: "3",
    name: "",
  });
});

it("新建可选父级，同名、空名称和非法名称不能提交", async () => {
  await show();
  await click("新建文件夹");
  expect(button("创建并同步").disabled).toBe(true);
  expect(host.textContent).toContain("此位置已存在同名文件夹");
  expect(host.textContent).not.toContain("无子目录");
  await click("仅父级");
  for (const value of ["a.b", " ", "a/b", "a%", "a".repeat(101)]) {
    await change(".sync-field > input", value);
    expect(button("创建并同步").disabled).toBe(true);
  }
  await change(".sync-field > input", " 客户回访 ");
  await click("创建并同步");
  expect(onSync).toHaveBeenCalledExactlyOnceWith({
    create: true,
    folderId: "5",
    name: "客户回访",
  });
});

it("原始目录不可用时仍可改用已有目录，按方向键选择，切换预览清空旧选择", async () => {
  const multi = {
    ...plan,
    id: "blocked",
    total: 42,
    folders: 2,
    suggestedId: "",
    suggestedName: "",
    missing: [],
    unavailable: ["a", "b"],
  };
  await show(multi);
  await click("已有文件夹");
  expect(button("同步到邮箱").disabled).toBe(true);
  expect(host.textContent).toContain("合并到一个文件夹");
  await act(async () => {
    button("客户").dispatchEvent(
      new KeyboardEvent("keydown", { key: "ArrowDown", bubbles: true }),
    );
  });
  expect(button("客户 / 订单").getAttribute("aria-checked")).toBe("true");
  await show({ ...multi, id: "another" });
  await click("已有文件夹");
  expect(button("同步到邮箱").disabled).toBe(true);
  await click("新建文件夹");
  await change(".sync-field > input", "往来");
  await click("创建并同步");
  expect(onSync).toHaveBeenCalledExactlyOnceWith({
    create: true,
    folderId: "",
    name: "往来",
  });
});
