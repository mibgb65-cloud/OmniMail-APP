import type { AppSettings } from "../../../types/settings";
import { resolveAiProvider } from "../../settings/ai/providerOptions";

export function translationAiReady(settings: AppSettings) {
  if (!settings.aiEnabled || !settings.aiModel.trim()) return false;
  const provider = resolveAiProvider(settings.aiProvider);
  if (provider.value !== settings.aiProvider) return false;
  if (provider.mode === "preset") return Boolean(settings.aiApiKeyMasked);
  return provider.mode === "ollama" || Boolean(settings.aiBaseUrl?.trim());
}

export function translationScope(profileId: string, settings: AppSettings) {
  const provider = settings.translationProvider;
  return JSON.stringify([
    profileId,
    settings.language,
    settings.translationEnabled,
    provider,
    provider === "bilibili" && settings.translationEndpoint,
    provider === "libretranslate" && settings.translationLibreEndpoint,
    provider === "ai" && [
      settings.aiProvider,
      settings.aiBaseUrl,
      settings.aiModel,
      translationAiReady(settings),
    ],
  ]);
}
