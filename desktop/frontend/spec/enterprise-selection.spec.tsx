import { expect, it } from "vitest";
import {
  departmentTree,
  matchingMembers,
} from "../src/components/contacts/enterprise/departments";
import {
  appendAddresses,
  type Selection,
} from "../src/components/contacts/enterprise/selection";
import type { Member } from "../src/services/enterpriseDirectory";

const member: Member = {
  name: "林夏",
  email: "lin@example.test",
  aliases: ["design@example.test"],
  department: "公司 / 设计 / 产品 · 公司 / 设计 / 平面",
  title: "组长",
  pinyin: "linxia lx",
  mobile: "",
  phone: "",
  fax: "",
  blocked: false,
};
const other = {
  ...member,
  aliases: [],
  email: "other@example.test",
  department: "公司 / 设计二部",
};
it("上级部门包含下级成员，跨部门任职只计一次，相似部门名分开处理", () => {
  const all = [member, other];
  const company = departmentTree(all).get("公司");
  expect(company?.count).toBe(2);
  expect(company?.children.get("设计")?.count).toBe(1);
  expect(matchingMembers(all, "公司 / 设计", "LX 组长")).toEqual([member]);
  expect(matchingMembers(all, "", "design@")).toEqual([member]);
});
it("保留原草稿和密送，跳过别名、已拦截与已移除的地址", () => {
  const selected: Selection = new Map([
    [member.email, "to"],
    [other.email, "cc"],
    ["gone@example.test", "bcc"],
    ["blocked@example.test", "to"],
  ]);
  const blocked = { ...other, email: "blocked@example.test", blocked: true };
  const draft = {
    to: ["之前 <prior@example.test>"],
    cc: [],
    bcc: ["DESIGN@example.test"],
  };
  expect(appendAddresses([member, other, blocked], selected, draft)).toEqual({
    ...draft,
    cc: ["林夏 <other@example.test>"],
  });
});
