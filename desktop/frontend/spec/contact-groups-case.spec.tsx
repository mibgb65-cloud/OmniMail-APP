import { act } from "react";
import { createRoot } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import {
  sameGroup,
  useContactGroups,
} from "../src/components/contacts/contactViews";
import { setCurrentLanguage } from "../src/i18n";
import { editGroup, listGroupNames } from "../src/services/contactGroups";
import { withPlaceholder } from "../src/components/conditions/options";
import type { ContactItem } from "../src/types/workspace";

const contacts = [
  { id: "c1", name: "A", email: "a@example.test", groups: ["Team"] },
  { id: "c2", name: "B", email: "b@example.test", groups: ["team"] },
  { id: "c3", name: "C", email: "c@example.test", groups: ["TEAM", "Design"] },
] as ContactItem[];

vi.mock("../src/state/AppContext", () => ({
  useApp: () => ({
    workspace: {
      contacts,
      contactGroupNames: ["Team", "design"],
      blacklist: [],
    },
  }),
}));

let result: Array<{ name: string; count: number }> = [];
function Harness() {
  result = useContactGroups();
  return null;
}

beforeEach(() => {
  setCurrentLanguage("zh-CN");
  document.body.innerHTML = "<div id='mount'></div>";
});

afterEach(() => {
  document.body.innerHTML = "";
});

it("联系人分组统计与比较按大小写无关合并", async () => {
  const root = createRoot(document.getElementById("mount")!);
  await act(async () => root.render(<Harness />));
  expect(result).toEqual([
    { name: "Team", count: 3 },
    { name: "design", count: 1 },
  ]);
  expect(sameGroup("Team", "team")).toBe(true);
  expect(sameGroup("Team", "Design")).toBe(false);
  expect(sameGroup(" ΟΣ ", "ος")).toBe(true);
  expect(sameGroup("ς", "Σ")).toBe(true);
  expect(sameGroup("ẞ", "ß")).toBe(true);
  expect(sameGroup("ß", "ss")).toBe(false);
  expect(sameGroup("İ", "i")).toBe(false);
  expect(sameGroup("ı", "i")).toBe(false);
  await act(async () => root.unmount());
});

it("浏览器可调整分组拼写，保留所有成员和其他分组，拦截真正的名称冲突", async () => {
  const profile = "rename-case";
  const names = ["Team", "Design"];
  const rename = { action: "rename", source: "team", target: "TEAM" } as const;
  const result = await editGroup(profile, rename, names, contacts);
  expect(result?.names).toEqual(["TEAM", "Design"]);
  expect(result?.contacts.map((c) => c.groups)).toEqual([
    ["TEAM"],
    ["TEAM"],
    ["Design", "TEAM"],
  ]);
  await expect(
    editGroup(profile, { ...rename, target: " design " }, names, contacts),
  ).rejects.toThrow("已存在");
  await expect(
    editGroup(profile, { action: "create", target: "team" }, names, contacts),
  ).rejects.toThrow("已存在");
  expect(await listGroupNames(profile)).toEqual(["TEAM", "Design"]);
});

it("旧收件条件和自动化分组目标显示当前目录拼写，其他编号精确匹配", () => {
  const options = [{ label: "Team", value: "Team" }];
  const resolve = (field: string) =>
    withPlaceholder(options, "TEAM", "选择", "已删除", field);
  for (const field of ["contact_group", "recipient_group", "contactGroup"]) {
    expect(resolve(field)).toEqual([{ label: "Team", value: "TEAM" }]);
  }
  expect(resolve("rule")[0]?.label).toBe("已删除");
  expect(
    withPlaceholder(
      [{ label: "Σ", value: "Σ" }],
      "ς",
      "选择",
      "已删除",
      "contactGroup",
    ),
  ).toEqual([{ label: "Σ", value: "ς" }]);
  expect(options[0].value).toBe("Team");
});
