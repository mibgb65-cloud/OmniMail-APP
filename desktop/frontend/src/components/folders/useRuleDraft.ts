import {
  cleanNode,
  validNodes,
  splitRule,
  joinRule,
  depth,
  nodeCount,
} from "../conditions/normalize";
import { summary } from "../conditions/summary";
import { useState } from "react";
import { useI18n } from "../../i18n";
import { canUseFolders } from "../../state/cloudFolders";
import { useApp } from "../../state/AppContext";
import type { OverlayModal } from "../../types/ui";
import { buildInboxRuleDraft } from "../overlays/ruleEditorMeta";
import { leaf, type Condition } from "../conditions/fields";

export type EditorProps = Omit<
  Extract<OverlayModal, { type: "rule-editor" }>,
  "type"
>;
export function useRuleDraft({ ruleId, seed }: EditorProps) {
  const { t, lang } = useI18n();
  const { workspace, mailStore } = useApp();
  const existing = workspace.rules.find((r) => r.id === ruleId);
  const folder = workspace.folders?.find((f) => f.id === seed?.folderId);
  const canMove =
    seed &&
    workspace.accounts.some((a) => a.id === seed.accountId && canUseFolders(a));
  const initialName = seed?.sender
    ? t("folders.ruleName", { sender: seed.sender })
    : folder
      ? t("folders.byFolder", { name: folder.path })
      : "";
  const [fields, setFields] = useState(() => {
    const condition = existing
      ? cleanNode({
          field: existing.conditionField,
          operator: existing.conditionOperator,
          value: existing.conditionValue,
        })
      : {
          ...leaf(seed?.sender ? "sender_email" : "sender"),
          value: seed?.sender ?? "",
        };
    const action = {
      type: existing?.actionType ?? (canMove ? "move" : "record"),
      target: existing?.actionTarget ?? seed?.folderId ?? "",
    };
    return {
      name: existing?.name ?? initialName,
      accountScope: existing?.accountScope ?? seed?.accountId ?? "all",
      ...splitRule(
        existing?.conditions?.length ? existing.conditions : [condition],
        existing?.matchMode === "OR" ? "OR" : "AND",
      ),
      actions: existing?.actions?.length ? existing.actions : [action],
      stopMatching: existing?.stopMatching ?? true,
    };
  });
  function update(change: Partial<typeof fields>) {
    setFields((prev) => {
      const next = { ...prev, ...change };
      if (change.accountScope && change.accountScope !== prev.accountScope)
        next.actions = prev.actions.map((a) =>
          a.type === "move" ? { ...a, target: "" } : a,
        );
      return next;
    });
  }
  function warningFor(nodes: Condition[]): string {
    for (const c of nodes) {
      if (c.children) {
        const nested = warningFor(c.children);
        if (nested) return nested;
      }
      if (!c.value || !["equals", "not_equals"].includes(c.operator)) continue;
      if (
        c.field === "sender_email" &&
        !/^[^@\s]+@[^@\s]+$/.test(c.value.trim())
      )
        return t("folders.invalidAddress");
      if (c.field === "sender_domain" && !/^@?[^@\s/]+$/.test(c.value.trim()))
        return t("folders.invalidDomain");
    }
    return "";
  }
  const tree = joinRule(fields.conditions, fields.matchMode, fields.exclude);
  const warning =
    depth(tree.conditions) > 4 || nodeCount(tree.conditions, true) > 64
      ? t("conditionUi.tooMany")
      : warningFor(tree.conditions);
  const valid = Boolean(
    !warning &&
    tree.conditions.length &&
    validNodes(tree.conditions) &&
    fields.actions.length &&
    fields.actions.every((a) => {
      if (a.type === "move")
        return workspace.folders?.some(
          (f) =>
            f.id === a.target &&
            f.accountId === fields.accountScope &&
            f.present &&
            f.selectable,
        );
      if (a.type === "add_label")
        return mailStore.labels.some((l) => l.id === a.target);
      return true;
    }),
  );
  const first = tree.conditions[0] ?? leaf();
  const action = fields.actions[0];
  const draft = buildInboxRuleDraft(
    existing,
    {
      ...fields,
      conditionField: first.field,
      conditionValue: first.value,
      actionType: action.type,
      actionTarget: action.target,
    },
    lang,
  );
  draft.matchMode = tree.mode;
  draft.conditionOperator = first.operator;
  draft.conditions = tree.conditions;
  draft.conditionSummary = summary(tree.conditions, tree.mode);
  draft.actions = fields.actions;
  return { fields, existing, update, valid, warning, draft };
}
