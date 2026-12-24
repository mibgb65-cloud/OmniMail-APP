import { INITIAL_SETTINGS } from "../../../data/settingsDefaults";
import { useI18n } from "../../../i18n";
import type { AppSettings, TranslationProvider } from "../../../types/settings";
import { CustomSelect } from "../../common/CustomSelect";
import { resolveAiProvider } from "../../settings/ai/providerOptions";
import { translationAiReady } from "./translationChannels";

export function TranslationChannelSelect({
  settings,
  disabled,
  reader = false,
  onChange,
}: {
  settings: AppSettings;
  disabled: boolean;
  reader?: boolean;
  onChange: (provider: TranslationProvider) => void;
}) {
  const { t } = useI18n();
  const title = t("settings.transProviderTitle");
  const ai = resolveAiProvider(settings.aiProvider, t);
  const custom =
    settings.translationEndpoint !== INITIAL_SETTINGS.translationEndpoint;
  const options = [
    {
      value: "bilibili",
      label: custom
        ? t("settings.transCustomOption")
        : reader
          ? t("translation.builtInFreeEngine")
          : t("settings.transBilibiliFreeOption"),
      sublabel: custom
        ? settings.translationEndpoint
        : t("settings.transNoApiKeySub"),
    },
    {
      value: "google",
      label: t("settings.transGoogleOption"),
      sublabel: t("settings.transGoogleSub"),
    },
    {
      value: "mymemory",
      label: "MyMemory",
      sublabel: t("settings.transMemorySub"),
    },
    {
      value: "libretranslate",
      label: "LibreTranslate",
      sublabel: t("settings.transLibreSub"),
    },
    {
      value: "ai",
      label: t("settings.transAiByokOption"),
      sublabel: translationAiReady(settings)
        ? ai.label + " · " + settings.aiModel
        : t("settings.transNeedAiHint"),
    },
  ] as const;
  const notes = {
    mymemory: t("settings.transMemoryNotice"),
    google: t("settings.transGoogleSub"),
    libretranslate: t("settings.transLibreSub"),
    bilibili: custom ? settings.translationEndpoint : "",
    ai: translationAiReady(settings) ? ai.label + " · " + settings.aiModel : "",
  };
  const note = notes[settings.translationProvider];
  const select = (
    <CustomSelect
      ariaLabel={title}
      compact={reader}
      fullWidth={reader}
      disabled={disabled}
      minMenuWidth={290}
      value={settings.translationProvider}
      options={[...options]}
      onChange={(value) => {
        const choice = options.find((option) => option.value === value);
        if (choice && choice.value !== settings.translationProvider)
          onChange(choice.value);
      }}
    />
  );
  return (
    <div className={reader ? "translation-language-field" : ""}>
      <div className={reader ? "translation-language-field" : "settings-row"}>
        <span
          className={
            reader ? "translation-language-label" : "settings-field-title"
          }
        >
          {title}
        </span>
        {select}
      </div>
      {note && (
        <p className="text-xs text-muted translation-setting-note">{note}</p>
      )}
    </div>
  );
}
