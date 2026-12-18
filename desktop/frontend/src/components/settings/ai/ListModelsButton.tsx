import { useI18n } from "../../../i18n";
import { AsyncActionButton } from "../../common/AsyncActionButton";
import type { AiProviderForm } from "./useAiProviderForm";

export function ListModelsButton({
  form,
  preset,
}: {
  form: AiProviderForm;
  preset: boolean;
}) {
  const { t } = useI18n();
  const label = preset
    ? t("settings.aiFetchModelsPreset")
    : t("settings.aiFetchModelsCustom");
  return (
    <AsyncActionButton
      variant={preset ? "primary" : "secondary"}
      status={form.busy === "fetch" ? "loading" : "idle"}
      disabled={Boolean(form.busy) || !form.canFetch}
      idleIcon="refresh"
      idleLabel={label}
      loadingLabel={t("settings.aiFetchingModels")}
      onClick={() => void form.run("fetch")}
    />
  );
}
