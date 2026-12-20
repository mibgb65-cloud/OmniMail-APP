import { act } from "react";
import { createRoot } from "react-dom/client";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import {
  sameGroup,
  useContactGroups,
} from "../src/components/contacts/contactViews";
import { setCurrentLanguage } from "../src/i18n";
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
  await act(async () => root.unmount());
});
