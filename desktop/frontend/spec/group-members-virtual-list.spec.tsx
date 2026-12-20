import { act } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { GroupMembers } from "../src/components/contacts/groups/GroupMembers";
import { INITIAL_SETTINGS } from "../src/data/settingsDefaults";
import { setCurrentLanguage } from "../src/i18n";
import type { ContactItem } from "../src/types/workspace";

const contacts: ContactItem[] = Array.from({ length: 1000 }, (_, i) => ({
  id: `member-${i}`,
  name: `联系人 ${String(i).padStart(4, "0")}`,
  email: `person${i}@example.test`,
  alternateEmails: [],
  avatarText: "联",
  avatarTone: "blue",
  company: "Example",
  title: "Engineer",
  sourceAccountId: "acc-1",
  sourceTag: "工作",
  groups: [],
  vip: false,
  blocked: false,
  mailCount: 1,
  lastContactAt: i,
  lastContactText: "暂无往来",
}));

vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({
    workspace: {
      activeProfileId: "personal",
      settings: INITIAL_SETTINGS,
      contacts,
      contactGroupNames: ["核心项目组", "设计评审"],
    },
  }),
}));

function setInputValue(input: HTMLInputElement, value: string) {
  const setter = Object.getOwnPropertyDescriptor(
    HTMLInputElement.prototype,
    "value",
  )?.set;
  setter?.call(input, value);
  input.dispatchEvent(new Event("input", { bubbles: true }));
}

let root: Root;
const originalRO = globalThis.ResizeObserver;

beforeEach(() => {
  Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
  setCurrentLanguage("zh-CN");
  globalThis.ResizeObserver = class {
    observe() {}
    unobserve() {}
    disconnect() {}
  } as unknown as typeof ResizeObserver;
  document.body.innerHTML = "<div id='mount'></div>";
  root = createRoot(document.getElementById("mount")!);
});

afterEach(async () => {
  await act(async () => root.unmount());
  globalThis.ResizeObserver = originalRO;
});

it("分组成员大列表窗口化支持搜索、跨窗口选择与全选", async () => {
  await act(async () => {
    root.render(
      <GroupMembers
        group="核心项目组"
        destinations={["设计评审"]}
        busy={false}
        apply={vi.fn().mockResolvedValue(false)}
        importCards={vi.fn().mockResolvedValue(false)}
      />,
    );
  });
  const addBtn = Array.from(document.querySelectorAll("button")).find((b) =>
    b.textContent?.includes("添加成员"),
  )!;
  await act(async () => addBtn.click());

  const list = () =>
    document.querySelector<HTMLDivElement>(".group-member-list")!;
  const rows = () =>
    Array.from(
      list().querySelectorAll('[role="checkbox"]'),
    ) as HTMLButtonElement[];
  expect(rows().length).toBeGreaterThan(0);
  expect(rows().length).toBeLessThan(60);
  expect(document.body.textContent).toContain("已选 0 人");

  const search = document.querySelector<HTMLInputElement>(
    'input[aria-label="搜索姓名或邮箱"]',
  )!;
  await act(async () => setInputValue(search, "person999@example.test"));
  expect(rows()).toHaveLength(1);
  expect(list().textContent).toContain("联系人 0999");
  await act(async () => rows()[0]!.click());
  expect(document.body.textContent).toContain("已选 1 人");

  await act(async () => setInputValue(search, ""));
  expect(rows().length).toBeLessThan(60);
  await act(async () => {
    list().scrollTop = 40000;
    list().dispatchEvent(new Event("scroll", { bubbles: true }));
  });
  const bottomRows = rows();
  expect(bottomRows.length).toBeLessThan(60);
  const targetRow = bottomRows.find((row) =>
    row.getAttribute("aria-label")?.includes("person998@example.test"),
  )!;
  expect(targetRow).toBeTruthy();
  await act(async () => targetRow.click());
  expect(document.body.textContent).toContain("已选 2 人");

  const selectAll = document.querySelector<HTMLButtonElement>(
    'button[role="checkbox"][aria-label="全选"]',
  )!;
  await act(async () => selectAll.click());
  expect(document.body.textContent).toContain("已选 1000 人");
  expect(
    rows().every((row) => row.getAttribute("aria-checked") === "true"),
  ).toBe(true);
});
