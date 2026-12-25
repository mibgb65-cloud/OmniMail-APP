import { ListModelsButton } from "./ListModelsButton";
import { Button } from "../../ui/button";
import { Input } from "../../ui/input";
import { Label } from "../../ui/label";
import { useI18n } from "../../../i18n";
import {
  CustomSelect,
  type CustomSelectOption,
} from "../../common/CustomSelect";
import { AiModelIcon } from "./AiModelIcon";
import { PasswordInput } from "../../common/PasswordInput";
import type { AiProviderOption } from "./providerOptions";
import type { AiProviderForm } from "./useAiProviderForm";

export function AiProviderFields({
  provider,
  form,
  showIcons = true,
}: {
  provider: AiProviderOption;
  form: AiProviderForm;
  showIcons?: boolean;
}) {
  const { t } = useI18n();
  const preset = provider.mode === "preset";
  const locked = Boolean(form.busy);
  const options: CustomSelectOption[] = (form.models ?? []).map((id) => ({
    value: id,
    label: id,
    icon: showIcons && <AiModelIcon provider={provider.value} model={id} />,
  }));
  const placeholder = form.keyMask
    ? t("settings.savedKeyPlaceholder")
    : preset
      ? t("settings.aiApiKeyPresetPlaceholder", { provider: provider.label })
      : t("settings.aiApiKeyCustomPlaceholder");
  const emptyModel = form.models
    ? t("settings.aiNoModelsFound")
    : form.canFetch
      ? t("settings.aiFetchModelsFirst")
      : t("settings.aiEnterKeyFirstDesc");
  const manual = t("settings.aiModelName");
  const pickLabel = provider.manualModel
    ? t("settings.aiPickFetchedModel")
    : t("settings.aiChooseModel");
  if (!options.some((option) => option.value === form.model)) {
    options.unshift({
      value: form.model,
      label: provider.manualModel ? pickLabel : form.model || emptyModel,
      icon:
        showIcons && form.model && !provider.manualModel ? (
          <AiModelIcon provider={provider.value} model={form.model} />
        ) : undefined,
    });
  }
  const picker = (
    <CustomSelect
      value={form.model}
      fullWidth
      mono={!!form.model}
      ariaLabel={pickLabel}
      searchLabel={t("settings.aiSearchModelLabel")}
      options={options}
      disabled={locked || !form.models?.length}
      onChange={form.changeModel}
    />
  );
  return (
    <>
      {!preset && (
        <div className="ai-provider-field">
          <Label htmlFor="ai-base-url">
            {t("settings.aiCustomBaseUrlLabel")}
          </Label>
          <div className="ai-provider-control">
            <Input
              id="ai-base-url"
              className="ai-provider-mono"
              value={form.baseUrl}
              maxLength={2048}
              disabled={locked}
              spellCheck={false}
              placeholder={
                provider.defaultBaseUrl || "https://api.example.com/v1"
              }
              onChange={(e) => form.changeBase(e.target.value)}
            />
            {provider.mode === "custom" && (
              <span className="text-xs text-muted">
                {t("settings.aiHttpsRequiredHint")}
              </span>
            )}
          </div>
        </div>
      )}
      <div className="ai-provider-field">
        <span>
          {t("settings.aiApiKeyLabel")}
          {!preset && (
            <span className="text-xs text-muted">
              {" "}
              {t("settings.aiOptionalPrefix")}
            </span>
          )}
        </span>
        <div className="ai-provider-control">
          <PasswordInput
            value={form.apiKey}
            onChange={form.changeKey}
            disabled={locked}
            maxLength={4096}
            ariaLabel={t("settings.aiApiKeyLabel")}
            placeholder={placeholder}
          />
          {form.keyMask && (
            <div className="row-between ai-key-actions">
              <span className="text-xs text-muted">
                {t("settings.aiSavedKey", { mask: form.keyMask })}
              </span>
              <Button
                variant="plain"
                className="ai-provider-clear"
                disabled={locked}
                onClick={() => void form.run("clear")}
              >
                {t("settings.aiClearSavedKey")}
              </Button>
            </div>
          )}
        </div>
      </div>
      <div className="ai-provider-field">
        {!provider.manualModel ? (
          <span>{t("settings.aiChooseModel")}</span>
        ) : (
          <Label htmlFor="ai-manual-model">{manual}</Label>
        )}
        <div className="ai-provider-control">
          <div className="ai-provider-input-row">
            {!provider.manualModel ? (
              picker
            ) : (
              <Input
                id="ai-manual-model"
                className="ai-provider-mono"
                value={form.model}
                maxLength={256}
                spellCheck={false}
                disabled={locked}
                placeholder={t("settings.aiManualModelPlaceholder")}
                onChange={(e) => form.changeModel(e.target.value)}
              />
            )}
            <ListModelsButton form={form} showIcon={showIcons} />
          </div>
          {!provider.manualModel &&
            form.apiKey.trim() &&
            form.model &&
            !form.models && (
              <span className="text-xs text-muted" role="status">
                {t("settings.aiRefreshKeyHint")}
              </span>
            )}
          {provider.manualModel && !!form.models?.length && picker}
          {form.models?.length === 0 && (
            <span className="text-xs text-muted">
              {t(
                !provider.manualModel
                  ? "settings.aiNoModelsReturnedDesc"
                  : "settings.aiNoModelsManualHint",
              )}
            </span>
          )}
        </div>
      </div>
    </>
  );
}
