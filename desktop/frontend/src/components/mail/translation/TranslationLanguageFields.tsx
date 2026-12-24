import { useI18n } from "../../../i18n";
import {
  CustomSelect,
  type CustomSelectOption,
} from "../../common/CustomSelect";
import { Icon } from "../../common/Icon";
import {
  getLanguages,
  isLanguage,
  type SourceLanguage,
} from "./translationLanguages";
import type { TranslationOptions } from "./translationTypes";

export function TranslationLanguageFields({
  language,
  options,
  update,
}: {
  language: SourceLanguage;
  options: TranslationOptions;
  update: <K extends "source" | "target">(
    key: K,
    value: TranslationOptions[K],
  ) => void;
}) {
  const { lang, t: tr } = useI18n();
  const languageMap = getLanguages(lang);
  const targetLanguageOptions: CustomSelectOption[] = Object.entries(
    languageMap,
  ).map(([value, label]) => ({ value, label }));
  const sourceOptions: CustomSelectOption[] = [
    {
      value: "auto",
      label:
        language !== "auto"
          ? tr("translation.autoDetectDetected", {
              lang: languageMap[language],
            })
          : tr("translation.autoDetect"),
    },
    ...targetLanguageOptions,
  ];
  const sourceLabel = tr("translation.sourceLanguage");
  const targetLabel = tr("translation.targetLanguage");
  return (
    <div className="translation-language-row">
      <div className="translation-language-field">
        <span className="translation-language-label">{sourceLabel}</span>
        <CustomSelect
          compact
          fullWidth
          minMenuWidth={168}
          ariaLabel={sourceLabel}
          value={options.source}
          options={sourceOptions}
          onChange={(value) => {
            if (value === "auto" || isLanguage(value)) update("source", value);
          }}
        />
      </div>
      <Icon name="arrowRight" size={15} />
      <div className="translation-language-field">
        <span className="translation-language-label">{targetLabel}</span>
        <CustomSelect
          compact
          fullWidth
          minMenuWidth={168}
          ariaLabel={targetLabel}
          value={options.target}
          options={targetLanguageOptions}
          onChange={(value) => {
            if (isLanguage(value)) update("target", value);
          }}
        />
      </div>
    </div>
  );
}
