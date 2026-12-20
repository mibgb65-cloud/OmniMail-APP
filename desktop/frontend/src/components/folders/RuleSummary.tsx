import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { folderPath, isCloudId } from "../../state/cloudFolders";
import type { InboxRule } from "../../types/workspace";
import {
  getActionTypeOptions,
  getConditionFieldOptions,
} from "../overlays/ruleEditorMeta";

export function RuleSummary({ rule }: { rule: InboxRule }) {
  const { t, lang } = useI18n();
  const { workspace, mailStore } = useApp();
  const field = getConditionFieldOptions(lang).find(
    (o) => o.value === rule.conditionField,
  )?.label;
  const action = getActionTypeOptions(lang).find(
    (o) => o.value === rule.actionType,
  )?.label;
  const folder = workspace.folders?.find(
    (f) => f.id === rule.actionTarget && f.selectable,
  );
  const target = isCloudId(rule.actionTarget)
    ? folder
      ? folderPath(folder)
      : t("folders.unavailable")
    : rule.actionType === "add_label"
      ? mailStore.labels.find((l) => l.id === rule.actionTarget)?.name
      : undefined;
  return (
    <div className="filing-summary">
      <strong>{t("settings.conditionLabel")}</strong>
      {field ? [field, rule.conditionValue].join(" ") : rule.conditionSummary}
      <br />
      <strong>{t("settings.actionLabel")}</strong>
      {action
        ? [action, target].filter(Boolean).join(" · ")
        : rule.actionSummary}
    </div>
  );
}
