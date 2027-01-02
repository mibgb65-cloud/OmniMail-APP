import { useEffect, useRef, useState } from "react";
import { useI18n } from "../../../i18n";
import { aiApi, parseBackendError } from "../../../services/backendClient";
import type { AppSettings } from "../../../types/settings";
import type { AiProviderOption } from "./providerOptions";

import { useProviderKeyMask } from "./useProviderKeyMask";

type Action = "fetch" | "test" | "save" | "clear";
type Feedback = { error: boolean; message: string; saved?: boolean };

export function useAiProviderForm(
  provider: AiProviderOption,
  settings: AppSettings,
  applySettings: (patch: Partial<AppSettings>, profileId?: string) => void,
  profileId = "",
) {
  const { t } = useI18n();
  const preset = provider.mode === "preset";
  const saved = settings.aiProvider === provider.value ? settings : null;
  const [draftBase, setDraftBase] = useState<string | null>(null);
  const [draftModel, setDraftModel] = useState<string | null>(null);
  const [apiKey, setApiKey] = useState("");
  const [models, setModels] = useState<string[] | null>(null);
  const [busy, setBusy] = useState<Action | null>(null);
  const [feedback, setFeedback] = useState<Feedback>();
  const current = useRef(false);

  const baseUrl = preset
    ? provider.defaultBaseUrl
    : (draftBase ?? saved?.aiBaseUrl ?? provider.defaultBaseUrl);
  const savedModel =
    !preset || saved?.aiApiKeyMasked ? (saved?.aiModel ?? "") : "";
  const model = draftModel ?? savedModel;
  const { keyMask, refreshMask } = useProviderKeyMask(
    provider.value,
    baseUrl,
    (preset || baseUrl === saved?.aiBaseUrl ? saved?.aiApiKeyMasked : "") || "",
  );

  useEffect(() => {
    current.current = true;
    return () => {
      current.current = false;
    };
  }, []);

  function resetDiscovery() {
    setModels(null);
    setFeedback(undefined);
  }

  function changeBase(next: string) {
    setDraftBase(next);
    setApiKey("");
    resetDiscovery();
  }

  function changeKey(next: string) {
    setApiKey(next);
    resetDiscovery();
  }

  function changeModel(next: string) {
    setDraftModel(next);
    setFeedback(undefined);
  }

  const request = {
    provider: provider.value,
    baseUrl: preset ? "" : baseUrl.trim(),
    model: model.trim(),
    apiKey: apiKey.trim() || undefined,
  };
  const canFetch =
    (provider.mode !== "custom" || Boolean(request.baseUrl)) &&
    (!preset || Boolean(request.apiKey || keyMask));
  const dirty =
    !saved ||
    Boolean(request.apiKey) ||
    request.model !== savedModel ||
    (!preset &&
      request.baseUrl !== (saved.aiBaseUrl ?? provider.defaultBaseUrl));
  const canSaveOrTest =
    canFetch &&
    Boolean(request.model) &&
    (provider.manualModel ||
      !request.apiKey ||
      Boolean(models?.includes(request.model)));

  async function run(action: Action, enable = false) {
    const originProfileId = profileId;
    setBusy(action);
    setFeedback(undefined);
    try {
      switch (action) {
        case "fetch": {
          const list = await aiApi.fetchModels({
            provider: request.provider,
            baseUrl: request.baseUrl,
            apiKey: request.apiKey,
          });
          if (!current.current) return;
          setModels(list);
          if (
            !list.includes(request.model) &&
            (!provider.manualModel || !request.model)
          ) {
            const recommended = provider.recommended;
            setDraftModel(
              recommended && list.includes(recommended)
                ? recommended
                : (list[0] ?? ""),
            );
          }
          break;
        }
        case "test": {
          const result = await aiApi.testConnection(request);
          if (current.current)
            setFeedback({
              error: !result.ok,
              message: result.ok
                ? t("settings.transConnOkLatency", { ms: result.latencyMs })
                : result.message,
            });
          break;
        }
        case "save":
        case "clear": {
          const next =
            action === "save"
              ? await aiApi.saveProviderConfig(
                  enable ? { ...request, enable } : request,
                )
              : await aiApi.clearApiKey(request.provider, request.baseUrl);
          if (!current.current) return;
          // 只同步由此表单管理的字段，不覆盖正在编辑的其他设置。
          const { aiProvider, aiModel, aiBaseUrl, aiApiKeyMasked } = next;
          applySettings(
            {
              aiProvider,
              agentOmniModel: next.agentOmniModel ?? "",
              aiModel,
              aiBaseUrl,
              aiApiKeyMasked,
              ...(enable ? { aiEnabled: next.aiEnabled } : {}),
            },
            originProfileId || undefined,
          );
          setApiKey("");
          if (action === "save") setDraftBase(null);
          if (action === "save" || preset) setDraftModel(null);
          refreshMask();
          if (action === "clear") resetDiscovery();
          setFeedback({
            error: false,
            saved: action === "save",
            message: t(
              action === "save"
                ? "settings.aiConfigSavedMsg"
                : "settings.aiKeyClearedMsg",
            ),
          });
          return action === "save";
        }
      }
    } catch (err) {
      if (!current.current) return;
      setFeedback({ error: true, message: parseBackendError(err).message });
    } finally {
      if (current.current) setBusy(null);
    }
  }

  return {
    baseUrl,
    model,
    apiKey,
    keyMask,
    models,
    busy,
    feedback,
    canFetch,
    canSaveOrTest,
    dirty,
    changeBase,
    changeKey,
    changeModel,
    run,
  };
}

export type AiProviderForm = ReturnType<typeof useAiProviderForm>;
