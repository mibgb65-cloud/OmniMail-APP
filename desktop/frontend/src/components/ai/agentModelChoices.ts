import type { TemplateParams, TranslationKey } from "../../i18n";
import type { AgentModelOption } from "../../types/agent";

type Translate = (key: TranslationKey, params?: TemplateParams) => string;

export interface AgentModelChoice {
  value: string;
  label: string;
  sublabel?: string;
  badge?: string;
  isCustom?: boolean;
}

export function resolveAgentModelTriggerMeta(
  value: string,
  defaultModel: string,
  models: AgentModelOption[],
  t: Translate,
): { label: string; title: string } {
  const trimmedVal = value.trim();
  const activeKey = trimmedVal || defaultModel.trim();
  const matchedActive = models.find((m) => m.id === activeKey);
  const label = trimmedVal
    ? matchedActive?.label || trimmedVal
    : defaultModel
      ? matchedActive?.label || defaultModel
      : t("agentCopilot.modelAutoShort");
  const title = trimmedVal
    ? `${t("agentCopilot.modelPickerAria")}: ${trimmedVal}`
    : defaultModel
      ? `${t("agentCopilot.modelFollowDefault")} · ${defaultModel}`
      : t("agentCopilot.modelFollowDefault");
  return { label, title };
}

export function buildAgentModelChoices(
  value: string,
  defaultModel: string,
  models: AgentModelOption[],
  search: string,
  t: Translate,
): AgentModelChoice[] {
  const trimmedVal = value.trim();
  const seen = new Set<string>();
  const duplicates = new Set<string>();
  for (const model of models) {
    const label = (model.label || model.id).toLowerCase();
    if (seen.has(label)) duplicates.add(label);
    seen.add(label);
  }
  const base: AgentModelChoice[] = [
    {
      value: "",
      label: t("agentCopilot.modelFollowDefault"),
      sublabel:
        models.find((model) => model.id === defaultModel)?.label ||
        defaultModel ||
        undefined,
    },
  ];
  if (trimmedVal && !models.some((m) => m.id === trimmedVal)) {
    base.push({ value: trimmedVal, label: trimmedVal });
  }
  for (const m of models) {
    const label = m.label || m.id;
    const isDef = m.isDefault || Boolean(defaultModel && m.id === defaultModel);
    base.push({
      value: m.id,
      label,
      sublabel: duplicates.has(label.toLowerCase()) ? m.id : undefined,
      badge: isDef ? t("agentCopilot.modelDefaultBadge") : undefined,
    });
  }
  const rawTrim = search.trim();
  const q = rawTrim.toLowerCase();
  const filtered = q
    ? base.filter((c) =>
        [c.label, c.sublabel, c.value || defaultModel].some((f) =>
          f?.toLowerCase().includes(q),
        ),
      )
    : base;
  const exact = filtered.findIndex(
    (choice) => choice.value.toLowerCase() === q,
  );
  if (exact > 0) filtered.unshift(...filtered.splice(exact, 1));
  const validCustom =
    rawTrim.length > 0 &&
    rawTrim.length <= 128 &&
    !rawTrim.startsWith("-") &&
    exact < 0;
  return validCustom
    ? [
        ...filtered,
        {
          value: rawTrim,
          label: t("agentCopilot.modelUseCustom", { model: rawTrim }),
          isCustom: true,
        },
      ]
    : filtered;
}
