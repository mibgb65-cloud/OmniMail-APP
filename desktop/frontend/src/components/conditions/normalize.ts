import { flags, operators, type Condition, type Mode } from "./fields";

export function cleanNode(c: Condition): Condition {
  if (c.mode) return { ...c, children: c.children?.map(cleanNode) };
  const op =
    (!c.operator || c.operator === "contains") &&
    !operators(c.field).includes("contains")
      ? "equals"
      : c.operator || "contains";
  const value = flags.includes(c.field)
    ? String(!["0", "false"].includes(c.value))
    : c.value;
  return {
    ...c,
    field: c.field === "from" ? "sender" : c.field,
    operator: op,
    value,
  };
}
export function validNodes(nodes: Condition[]): boolean {
  return nodes.every((c) =>
    c.mode
      ? Boolean(c.children?.length && validNodes(c.children))
      : Boolean(c.field && c.value.trim()),
  );
}
export function nodeCount(nodes: Condition[], includeGroups = false): number {
  return nodes.reduce(
    (n, c) =>
      n +
      (c.mode
        ? Number(includeGroups) + nodeCount(c.children ?? [], includeGroups)
        : 1),
    0,
  );
}
export function depth(nodes: Condition[]): number {
  return nodes.reduce(
    (n, c) => Math.max(n, c.mode ? 1 + depth(c.children ?? []) : 0),
    0,
  );
}
export function group(
  children: Condition[],
  mode: Mode,
  negate = false,
): Condition {
  return { field: "", operator: "", value: "", mode, negate, children };
}
// 收件规则沿用一棵条件树存储。排除项独立于主条件的“任一 / 全部”。
export function joinRule(
  conditions: Condition[],
  mode: Mode,
  exclude: Condition[],
) {
  if (!exclude.length) return { conditions, mode };
  const positive = conditions.length ? [group(conditions, mode)] : [];
  return {
    mode: "AND" as const,
    conditions: [...positive, group(exclude, "OR", true)],
  };
}
export function splitRule(nodes: Condition[], matchMode: Mode) {
  const all = nodes.map(cleanNode);
  const last = all.at(-1);
  const first = all.length === 2 ? all[0] : undefined;
  if (
    matchMode === "AND" &&
    all.length <= 2 &&
    last?.negate &&
    last.mode === "OR" &&
    (!first || (first.mode && !first.negate))
  ) {
    return {
      conditions: first?.children ?? [],
      matchMode: (first?.mode ?? "AND") as Mode,
      exclude: last.children ?? [],
    };
  }
  return { conditions: all, matchMode, exclude: [] as Condition[] };
}
