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
  const base: AgentModelChoice[] = [
    {
      value: "",
      label: t("agentCopilot.modelFollowDefault"),
      sublabel: defaultModel || undefined,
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
      sublabel: label !== m.id ? m.id : undefined,
      badge: isDef ? t("agentCopilot.modelDefaultBadge") : undefined,
    });
  }
  const rawTrim = search.trim();
  const q = rawTrim.toLowerCase();
  const filtered = q
    ? base.filter((c) =>
        [c.label, c.sublabel, c.value].some((f) =>
          f?.toLowerCase().includes(q),
        ),
      )
    : base;
  const validCustom =
    rawTrim.length > 0 &&
    rawTrim.length <= 128 &&
    !rawTrim.startsWith("-") &&
    !base.some((c) => c.value.toLowerCase() === q);
  return validCustom
    ? [
        ...filtered,
        {
          value: rawTrim,
          label: t("agentCopilot.modelUseCustom", { model: rawTrim }),
          sublabel: rawTrim,
          isCustom: true,
        },
      ]
    : filtered;
}
