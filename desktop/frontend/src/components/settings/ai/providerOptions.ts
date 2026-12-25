import { t as globalT, type TranslationKey } from "../../../i18n";

export type ProviderGroup = "local" | "domestic" | "global";

export interface AiProviderOption {
  value: string;
  label: string;
  group: ProviderGroup;
  mode: "preset" | "custom" | "ollama";
  defaultBaseUrl: string;
  recommended?: string;
  manualModel: boolean;
}

// 官方地址统一由后端锁定。部分平台要求填写部署 ID，无法仅靠模型列表选择。
function cloud(
  group: "domestic" | "global",
  value: string,
  label: string,
  recommended?: string,
): AiProviderOption {
  return {
    value,
    label,
    group,
    mode: "preset",
    defaultBaseUrl: "",
    recommended,
    manualModel: ["qwen", "kimi", "zhipu", "doubao", "siliconflow"].includes(
      value,
    ),
  };
}

function local(value: string, label: string, port?: number): AiProviderOption {
  return {
    value,
    label,
    group: "local",
    mode: value === "ollama" ? "ollama" : "custom",
    defaultBaseUrl: port ? `http://127.0.0.1:${port}/v1` : "",
    manualModel: true,
  };
}

export function getAiProviders(
  translate: (key: TranslationKey) => string = globalT,
): AiProviderOption[] {
  return [
    cloud("global", "openai", "OpenAI", "gpt-4.1-mini"),
    cloud("global", "claude", "Anthropic Claude"),
    cloud("global", "gemini", "Google Gemini", "gemini-2.5-flash"),
    cloud("global", "xai", "xAI Grok"),
    cloud("global", "mistral", "Mistral AI"),
    cloud("global", "openrouter", "OpenRouter"),
    cloud("domestic", "deepseek", "DeepSeek", "deepseek-chat"),
    cloud("domestic", "qwen", translate("onboarding.qwen")),
    cloud("domestic", "kimi", "Kimi"),
    cloud("domestic", "zhipu", translate("onboarding.zhipu")),
    cloud("domestic", "doubao", translate("onboarding.doubao")),
    cloud("domestic", "siliconflow", translate("onboarding.siliconflow")),
    local("ollama", translate("settings.aiProviderOllamaLabel"), 11434),
    local("lmstudio", "LM Studio", 1234),
    local("magpie", "Magpie", 3425),
    local("ccswitch", "CC Switch", 15721),
    local("kettu", "Kettu"),
    local("custom", translate("settings.aiProviderCustomLabel")),
  ];
}

export function resolveAiProvider(
  id: string,
  translate: (key: TranslationKey) => string = globalT,
): AiProviderOption {
  const list = getAiProviders(translate);
  return list.find((provider) => provider.value === id) ?? list[0];
}

export function providerHint(provider: AiProviderOption): TranslationKey {
  if (provider.value === "kettu") return "onboarding.kettuHint";
  if (provider.value === "lmstudio") return "onboarding.lmStudioHint";
  if (provider.mode === "ollama") return "settings.aiFooterOllamaHint";
  if (provider.mode === "custom") return "settings.aiFooterCustomHint";
  return provider.manualModel
    ? "onboarding.cloudModelHint"
    : "settings.aiFooterPresetHint";
}
