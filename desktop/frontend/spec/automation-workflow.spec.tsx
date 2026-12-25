import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, it, expect, vi } from "vitest";
import { TaskEditor } from "../src/components/settings/automation/TaskEditor";
import {
  newTask,
  type Task,
} from "../src/components/settings/automation/tasks";
import { workflowFor } from "../src/components/settings/automation/events";
import { editable } from "../src/components/settings/automation/workflow";
import { RuleEditorModal } from "../src/components/overlays/RuleEditorModal";
import { splitRule } from "../src/components/conditions/normalize";
import { setCurrentLanguage } from "../src/i18n";
import type { InboxRule } from "../src/types/workspace";

const app = vi.hoisted(() => ({
  workspace: {
    activeProfileId: "test",
    accounts: [
      { id: "one", email: "a@example.com", name: "A", provider: "gmail" },
    ],
    contacts: [],
    contactGroupNames: [],
    folders: [],
    rules: [{ id: "foo", enabled: true, name: "项目", accountScope: "one" }],
    setOverlay: vi.fn(),
    upsertRule: vi.fn(async (rule: InboxRule) => ({ ...rule, id: "saved" })),
  },
  toastStore: { pushToast: vi.fn() },
  mcpStore: { keys: [] },
  mailStore: { labels: [], mails: [] },
}));
vi.mock("../src/state/AppContext", () => ({ useApp: () => app }));
let root: Root;
const save = vi.fn<(task: Task) => void>();
beforeEach(() => {
  vi.clearAllMocks();
  vi.stubGlobal("IS_REACT_ACT_ENVIRONMENT", true);
  vi.stubGlobal(
    "ResizeObserver",
    class {
      observe() {}
      disconnect() {}
    },
  );
  setCurrentLanguage("zh-CN");
  root = createRoot(document.body.appendChild(document.createElement("div")));
});
afterEach(async () => {
  await act(async () => root.unmount());
  document.body.replaceChildren();
  vi.unstubAllGlobals();
});
async function render(event: string) {
  const task = {
    ...newTask(),
    name: "采购",
    prompt: "整理",
    workflow: workflowFor(event),
  };
  if (event === "rule_hit")
    Object.assign(task.workflow, { target: "foo", accounts: ["one"] });
  await act(async () =>
    root.render(
      <TaskEditor
        initial={task}
        save={save}
        remove={vi.fn()}
        cancel={vi.fn()}
        choices={[]}
        error=""
        busy={false}
      />,
    ),
  );
}
async function click(name: string, selector = "button") {
  const button = [
    ...document.querySelectorAll<HTMLButtonElement>(selector),
  ].find(
    (b) =>
      !b.closest("[inert]") &&
      (b.getAttribute("aria-label") === name || b.textContent?.trim() === name),
  );
  expect(button, name).toBeDefined();
  await act(async () => button!.click());
}
async function pick(field: string, option: string) {
  await click(field, "[role=combobox]");
  await click(option, "[role=option]");
}
async function fill(
  value: string,
  index = 0,
  selector = ".condition-line input",
) {
  const input = document.querySelectorAll<HTMLInputElement>(selector)[index];
  await act(async () => {
    Object.getOwnPropertyDescriptor(
      HTMLInputElement.prototype,
      "value",
    )!.set!.call(input, value);
    input.dispatchEvent(new Event("input", { bubbles: true }));
  });
}
it("关联规则后，任一命中、嵌套条件和独立排除可与多个本地动作一起提交", async () => {
  await render("rule_hit");
  expect(document.body.textContent).toContain("项目");
  await click("添加条件");
  await fill("报价");
  await pick("匹配方式", "满足任一");
  await click("添加条件组");
  await fill("订单", 1);
  await click("添加排除条件");
  await fill("广告", 2);
  await click("交给智能体");
  await pick("执行操作", "添加星标");
  await click("添加操作");
  await click("创建并启用");
  expect(save).toHaveBeenCalledOnce();
  expect(save.mock.calls[0][0]).toMatchObject({
    prompt: "",
    workflow: {
      event: "rule_hit",
      target: "foo",
      accounts: ["one"],
      mode: "OR",
      conditions: [
        { value: "报价" },
        { mode: "AND", children: [{ value: "订单" }] },
      ],
      exclude: [{ value: "广告" }],
      actions: [{ type: "star" }, { type: "notify" }],
    },
  });
});
it("搜索能跨分类选事件，切换发送检查时只有当前事件的控件", async () => {
  await render("received");
  await click("添加条件");
  await fill("跟进");
  await click("触发事件");
  await fill("对方未回复", 0, "input[type=search]");
  await click("发出后对方未回复回复与跟进", "[role=option]");
  expect(document.querySelectorAll("textarea")).toHaveLength(1);
  await pick("事件类型", "写信与发送");
  await pick("触发事件", "发送前检查");
  expect(document.querySelectorAll("textarea")).toHaveLength(0);
  expect(document.body.textContent).not.toContain("交给智能体");
  await pick("事件类型", "收件与整理");
  expect(document.querySelector('input[aria-label="主题"]')).toHaveProperty(
    "value",
    "跟进",
  );
});
it("收件规则保存后的 ID 直接传入自动化，重新编辑能还原排除项", async () => {
  await act(async () =>
    root.render(
      <RuleEditorModal
        seed={{ sender: "client@example.com", accountId: "one" }}
      />,
    ),
  );
  await pick("匹配方式", "满足任一");
  await click("添加排除条件");
  await pick("处理方式", "自动归档");
  await fill("广告", 1);
  await click("保存并关联自动化");
  expect(app.workspace.setOverlay).toHaveBeenCalledWith({
    type: "settings",
    tab: "automation",
    automationSeed: { ruleId: "saved" },
  });
  const draft = app.workspace.upsertRule.mock.calls[0][0];
  expect(draft.matchMode).toBe("AND");
  expect(draft.conditions?.[1]).toMatchObject({ negate: true, mode: "OR" });
  expect(splitRule(draft.conditions!, "AND")).toMatchObject({
    matchMode: "OR",
    exclude: [{ value: "广告" }],
    conditions: [{ field: "sender_email", value: "client@example.com" }],
  });
});
it("旧发件人任务编辑时保留邮箱、主题及收件范围", () => {
  const item = editable({
    ...newTask("mail", "client@example.com", "one"),
    subject: "合同",
  });
  expect(item.workflow).toMatchObject({
    event: "received",
    mode: "AND",
    accounts: ["one"],
    conditions: [
      {
        field: "sender_email",
        operator: "equals",
        value: "client@example.com",
      },
      { field: "subject", value: "合同" },
    ],
  });
});
