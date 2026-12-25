import type { Member } from "../../../services/enterpriseDirectory";
import { listDepartments } from "./recipients";

export interface Department {
  name: string;
  path: string;
  count: number;
  children: Map<string, Department>;
}

export function departmentTree(members: Member[]) {
  const roots = new Map<string, Department>();
  for (const member of members) {
    const counted = new Set<string>();
    for (const department of listDepartments(member)) {
      let branch = roots;
      let path = "";
      for (const name of department.split(" / ").filter(Boolean)) {
        path = path ? path + " / " + name : name;
        let node = branch.get(name);
        if (!node) {
          node = { name, path, count: 0, children: new Map() };
          branch.set(name, node);
        }
        if (!counted.has(path)) node.count++;
        counted.add(path);
        branch = node.children;
      }
    }
  }
  return roots;
}

export function hasDepartment(tree: Map<string, Department>, path: string) {
  for (const part of path.split(" / ")) {
    const node = tree.get(part);
    if (!node) return false;
    tree = node.children;
  }
  return true;
}

export function matchingMembers(
  members: Member[],
  department: string,
  query: string,
) {
  const words = query.toLowerCase().trim().split(/\s+/).filter(Boolean);
  return members.filter((person) => {
    if (
      department &&
      !listDepartments(person).some(
        (path) => path === department || path.startsWith(department + " / "),
      )
    )
      return false;
    if (!words.length) return true;
    const text = [
      person.name,
      person.pinyin,
      person.email,
      person.department,
      person.title,
      person.phone,
      person.mobile,
      ...("groups" in person && Array.isArray(person.groups)
        ? person.groups
        : []),
      ...(person.aliases ?? []),
    ]
      .join(" ")
      .toLowerCase();
    return words.every((word) => text.includes(word));
  });
}
