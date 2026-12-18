import { useState } from "react";
import { useI18n } from "../../i18n";
import { canUseFolders } from "../../state/cloudFolders";
import { useApp } from "../../state/AppContext";
import type { OverlayModal } from "../../types/ui";
import { buildInboxRuleDraft } from "../overlays/ruleEditorMeta";

export type EditorProps = Omit<
  Extract<OverlayModal, { type: "rule-editor" }>,
  "type"
>;
export function useRuleDraft({ ruleId, seed }: EditorProps) {
  const { t, lang } = useI18n();
  const { workspace, mailStore } = useApp();
  const existing = workspace.rules.find((r) => r.id === ruleId);
  const folder = workspace.folders?.find((f) => f.id === seed?.folderId);
  const allowMove =
    seed &&
    workspace.accounts.some((a) => a.id === seed.accountId && canUseFolders(a));
  const initialName = seed?.sender
    ? t("folders.ruleName", { sender: seed.sender })
    : folder
      ? t("folders.byFolder", { name: folder.path })
      : "";
  const [fields, setFields] = useState({
    name: existing?.name ?? initialName,
    accountScope: existing?.accountScope ?? seed?.accountId ?? "all",
    conditionField:
      existing?.conditionField ?? (seed?.sender ? "sender_email" : "sender"),
    conditionValue: existing?.conditionValue ?? seed?.sender ?? "",
    actionType: existing?.actionType ?? (allowMove ? "move" : "archive"),
    actionTarget: existing?.actionTarget ?? seed?.folderId ?? "",
    stopMatching: existing?.stopMatching ?? true,
  });
  function update(change: Partial<typeof fields>) {
    setFields((prev) => {
      const next = { ...prev, ...change };
      if (
        change.actionType ||
        (change.accountScope && prev.actionType === "move")
      ) {
        next.actionTarget =
          next.actionType === "add_label"
            ? (mailStore.labels[0]?.id ?? "")
            : "";
      }
      if (
        change.conditionField === "sender_domain" &&
        prev.conditionValue.includes("@")
      )
        next.conditionValue = prev.conditionValue.split("@").at(-1) ?? "";
      if (change.conditionField === "sender_email" && seed?.sender)
        next.conditionValue = seed.sender;
      return next;
    });
  }
  const value = fields.conditionValue.trim();
  let warning = "";
  if (
    value &&
    fields.conditionField === "sender_email" &&
    !/^[^@\s]+@[^@\s]+$/.test(value)
  )
    warning = t("folders.invalidAddress");
  if (
    value &&
    fields.conditionField === "sender_domain" &&
    !/^@?[^@\s/]+$/.test(value)
  )
    warning = t("folders.invalidDomain");
  const folderValid =
    fields.actionType !== "move" ||
    workspace.folders?.some(
      (f) =>
        f.id === fields.actionTarget &&
        f.accountId === fields.accountScope &&
        f.present &&
        f.selectable,
    );
  const valid = Boolean(
    !warning &&
    value &&
    folderValid &&
    (fields.actionType !== "add_label" || fields.actionTarget),
  );
  const draft = buildInboxRuleDraft(existing, fields, lang);
  return { fields, existing, update, valid, warning, draft };
}
