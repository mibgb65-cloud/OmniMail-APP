import { useState } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { Icon } from "../../common/Icon";
import { AiModelIcon } from "../../settings/ai/AiModelIcon";
import { AiProviderFields } from "../../settings/ai/AiProviderFields";
import {
  getAiProviders,
  providerHint,
  resolveAiProvider,
  type AiProviderOption,
} from "../../settings/ai/providerOptions";
import { useAiProviderForm } from "../../settings/ai/useAiProviderForm";
import { Button } from "../../ui/button";
import { SetupIntro, SetupPanel } from "./SetupLayout";

interface AiStepProps {
  onBack: () => void;
  onFinish: () => void;
}

export function AiStep(props: AiStepProps) {
  const {
    workspace: { settings },
  } = useApp();
  const { t } = useI18n();
  const [id, select] = useState(
    settings.aiProvider !== "openai" || settings.aiApiKeyMasked
      ? settings.aiProvider
      : "ollama",
  );
  const provider = resolveAiProvider(id, t);
  return (
    <AiSetupForm
      {...props}
      key={provider.value}
      provider={provider}
      select={select}
    />
  );
}

function AiSetupForm({
  provider,
  select,
  onBack,
  onFinish,
}: AiStepProps & { provider: AiProviderOption; select: (id: string) => void }) {
  const { workspace } = useApp();
  const { t } = useI18n();
  const form = useAiProviderForm(
    provider,
    workspace.settings,
    workspace.applySettingsFromBackend,
    workspace.activeProfileId,
  );
  const busy = Boolean(form.busy);
  const providers = getAiProviders(t);
  const save = async () => {
    if (await form.run("save", true)) onFinish();
  };
  return (
    <>
      <SetupIntro
        title={t("onboarding.aiStep")}
        description={t("onboarding.aiHelp")}
      >
        <div
          className="segmented ob-groups"
          role="group"
          aria-label={t("settings.aiProviderSelectAria")}
        >
          {(["local", "domestic", "global"] as const).map((key) => (
            <Button
              key={key}
              variant="plain"
              disabled={busy}
              aria-pressed={key === provider.group}
              onClick={() => {
                const first = providers.find((p) => p.group === key);
                if (first && key !== provider.group) select(first.value);
              }}
            >
              {t(`onboarding.${key}`)}
            </Button>
          ))}
        </div>
        <div
          className="ob-choices"
          role="group"
          aria-label={t("settings.aiProviderLabel")}
        >
          {providers
            .filter((p) => p.group === provider.group)
            .map((p) => (
              <Button
                variant="plain"
                key={p.value}
                disabled={busy}
                aria-pressed={provider.value === p.value}
                onClick={() => select(p.value)}
              >
                <AiModelIcon provider={p.value} size={21} />
                {p.label}
              </Button>
            ))}
        </div>
      </SetupIntro>
      <SetupPanel
        step={3}
        title={
          <>
            <AiModelIcon provider={provider.value} size={24} />
            {provider.label}
          </>
        }
        onBack={onBack}
        busy={busy}
        secondary={
          <Button variant="ghost" disabled={busy} onClick={onFinish}>
            {t("onboarding.later")}
          </Button>
        }
        action={
          <Button
            disabled={busy || !form.canSaveOrTest}
            onClick={() => void save()}
          >
            {t(
              form.busy === "save"
                ? "settings.aiSaveConfigLoading"
                : "onboarding.aiEnable",
            )}
          </Button>
        }
      >
        <p className="ob-hint">{t(providerHint(provider))}</p>
        <AiProviderFields provider={provider} form={form} />
        <div className="ob-test">
          <Button
            variant="secondary"
            disabled={busy || !form.canSaveOrTest}
            onClick={() => void form.run("test")}
          >
            <Icon name="zap" size={14} />
            {t(
              form.busy === "test"
                ? "settings.aiTestConnLoading"
                : "settings.aiTestConnIdle",
            )}
          </Button>
          {form.feedback ? (
            <p
              className={`ai-provider-feedback ${form.feedback.error ? "error" : "success"}`}
              role={form.feedback.error ? "alert" : "status"}
            >
              {form.feedback.message}
            </p>
          ) : (
            <span>{t("settings.aiTestHint")}</span>
          )}
        </div>
        <p className="ob-privacy">
          <Icon name="shield" size={15} />
          {t("onboarding.aiSending")}
        </p>
      </SetupPanel>
    </>
  );
}
