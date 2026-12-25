import {
  getCurrentLanguage,
  translateWithLang,
  type TranslationKey,
} from "../../i18n";
import type { LanguageCode } from "../../types/settings";
import type { InboxRule } from "../../types/workspace";

const CONDITION_FIELD_KEYS: Array<readonly [string, TranslationKey]> = [
  ["sender_email", "folders.email"],
  ["sender_domain", "folders.domain"],
  ["sender", "overlays.ruleCondSender"],
  ["subject", "overlays.ruleCondSubject"],
  ["body", "overlays.ruleCondBody"],
  ["attachment_ext", "overlays.ruleCondAttExt"],
];

const ACTION_TYPE_KEYS: Array<readonly [string, TranslationKey]> = [
  ["record", "workflow.ruleRecord"],
  ["move", "folders.move"],
  ["archive", "overlays.ruleActArchive"],
  ["add_label", "overlays.ruleActAddLabel"],
  ["star", "overlays.ruleActStar"],
  ["mark_read", "overlays.ruleActMarkRead"],
  ["delete", "overlays.ruleActDelete"],
];

export function getConditionFieldOptions(
  lang: LanguageCode = getCurrentLanguage(),
) {
  return CONDITION_FIELD_KEYS.map(([value, key]) => ({
    value,
    label: translateWithLang(lang, key),
  }));
}

export function getActionTypeOptions(
  lang: LanguageCode = getCurrentLanguage(),
) {
  return ACTION_TYPE_KEYS.map(([value, key]) => ({
    value,
    label: translateWithLang(lang, key),
  }));
}

export function buildInboxRuleDraft(
  existing: InboxRule | undefined,
  fields: {
    name: string;
    accountScope: string;
    conditionField: string;
    conditionValue: string;
    actionType: string;
    actionTarget: string;
    stopMatching: boolean;
  },
  lang: LanguageCode = getCurrentLanguage(),
): InboxRule {
  const condOptions = getConditionFieldOptions(lang);
  const actOptions = getActionTypeOptions(lang);
  const fLabel =
    condOptions.find((f) => f.value === fields.conditionField)?.label ??
    fields.conditionField;
  const aLabel =
    actOptions.find((a) => a.value === fields.actionType)?.label ??
    fields.actionType;
  const val = fields.conditionValue.trim();
  const condSummary =
    lang === "en-US" ? `${fLabel} “${val}”` : `${fLabel}「${val}」`;
  const operator =
    fields.conditionField === existing?.conditionField
      ? existing.conditionOperator
      : "contains";
  const condition = { field: fields.conditionField, operator, value: val };
  const action = {
    type: fields.actionType,
    target: fields.actionTarget.trim(),
  };
  return {
    priority: existing?.priority,
    conditions: [condition, ...(existing?.conditions?.slice(1) ?? [])],
    actions: [action, ...(existing?.actions?.slice(1) ?? [])],
    id: existing?.id ?? "",
    name:
      fields.name.trim() ||
      translateWithLang(lang, "overlays.ruleUnnamedFallback"),
    enabled: existing?.enabled ?? true,
    matchMode: existing?.matchMode ?? "AND",
    accountScope: fields.accountScope,
    conditionSummary: condSummary,
    actionSummary: `${aLabel}${fields.actionTarget ? ` (${fields.actionTarget})` : ""}`,
    conditionField: fields.conditionField,
    conditionOperator: operator,
    conditionValue: val,
    actionType: fields.actionType,
    actionTarget: fields.actionTarget.trim(),
    stopMatching: fields.stopMatching,
    hitsLast7Days: existing?.hitsLast7Days ?? 0,
  };
}
