import { summary } from "../conditions/summary";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { folderPath, isCloudId } from "../../state/cloudFolders";
import type { InboxRule } from "../../types/workspace";
import { getActionTypeOptions } from "../overlays/ruleEditorMeta";
import { cleanNode } from "../conditions/normalize";
import { type Condition } from "../conditions/fields";
import { useOptions } from "../conditions/options";

export function RuleSummary({ rule }: { rule: InboxRule }) {
  const { t, lang } = useI18n();
  const { workspace, mailStore } = useApp();
  const choices = useOptions();
  const types = getActionTypeOptions(lang);
  function describe(item: Condition): Condition {
    const c = cleanNode(item);
    if (c.mode) return { ...c, children: c.children?.map(describe) };
    const option = choices(c.field)?.find((o) => o.value === c.value);
    return option ? { ...c, value: option.label } : c;
  }
  const actions = rule.actions?.length
    ? rule.actions
    : [{ type: rule.actionType, target: rule.actionTarget }];
  const lines = actions.map((a) => {
    const action = types.find((o) => o.value === a.type)?.label;
    const folder = workspace.folders?.find(
      (f) => f.id === a.target && f.selectable,
    );
    const target = isCloudId(a.target)
      ? folder
        ? folderPath(folder)
        : t("folders.unavailable")
      : a.type === "add_label"
        ? mailStore?.labels.find((l) => l.id === a.target)?.name
        : undefined;
    return action
      ? [action, target].filter(Boolean).join(" · ")
      : rule.actionSummary;
  });
  return (
    <div className="filing-summary">
      <strong>{t("settings.conditionLabel")}</strong>
      {rule.conditions?.length
        ? summary(rule.conditions.map(describe), rule.matchMode)
        : rule.conditionSummary}
      <br />
      <strong>{t("settings.actionLabel")}</strong>
      {lines.join(" → ")}
    </div>
  );
}
