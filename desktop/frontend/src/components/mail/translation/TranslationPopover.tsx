import { TranslationChannelSelect } from "./TranslationChannelSelect";
import { useTranslationSettings } from "./useTranslationSettings";
import { Button } from "../../ui/button";
import { useId, useRef, useState, type RefObject } from "react";
import { createPortal } from "react-dom";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { Checkbox } from "../../common/Checkbox";
import { FadeScroll } from "../../common/scroll-fade/FadeScroll";
import { useTranslation } from "./TranslationContext";
import { TranslationLanguageFields } from "./TranslationLanguageFields";
import {
  getTranslationModes,
  type TranslationOptions,
} from "./translationTypes";
import { useTranslationAnchor } from "./useTranslationAnchor";

export function TranslationPopover({
  id,
  anchor,
  onClose,
}: {
  id: string;
  anchor: RefObject<HTMLDivElement | null>;
  onClose: (restoreFocus?: boolean) => void;
}) {
  const { t: tr } = useI18n();
  const t = useTranslation();
  const { workspace } = useApp();
  const { save, saving, error } = useTranslationSettings();
  const panel = useRef<HTMLDivElement>(null);
  const heading = useId();
  const [options, setOptions] = useState<TranslationOptions>(
    () => t.result?.options ?? { source: "auto", ...t.preferences },
  );
  const canTranslate =
    !saving &&
    !error &&
    !t.disabled &&
    options.source !== options.target &&
    !t.pending;

  useTranslationAnchor(panel, anchor, onClose);

  const update = <K extends keyof TranslationOptions>(
    key: K,
    value: TranslationOptions[K],
  ) => setOptions((prev) => ({ ...prev, [key]: value }));

  const modes = getTranslationModes(tr);
  const optionsTitle = tr("translation.optionsTitle");

  return createPortal(
    <div
      id={id}
      role="dialog"
      aria-labelledby={heading}
      className="translation-popover"
      ref={panel}
    >
      <FadeScroll className="translation-options" label={optionsTitle}>
        <strong id={heading}>{optionsTitle}</strong>
        <TranslationChannelSelect
          reader
          settings={workspace.settings}
          disabled={
            saving || t.pending || !workspace.settings.translationEnabled
          }
          onChange={(translationProvider) => void save({ translationProvider })}
        />
        {error && (
          <p role="alert" className="settings-form-error">
            {error}
          </p>
        )}
        <TranslationLanguageFields
          language={t.language}
          options={options}
          update={update}
        />
        <fieldset className="translation-mode-options">
          <legend>{tr("translation.displayMode")}</legend>
          {modes.map(({ id: mode, option }) => (
            <Button
              variant="secondary"
              key={mode}
              disabled={mode === "original" && !t.result}
              aria-pressed={
                t.result && t.mode === "original"
                  ? mode === "original"
                  : options.mode === mode
              }
              onClick={() => {
                if (mode === "original") {
                  t.setMode(mode);
                  onClose(true);
                } else {
                  update("mode", mode);
                  const existing = t.result?.options;
                  if (
                    existing?.source === options.source &&
                    existing.target === options.target &&
                    existing.includeSubject === options.includeSubject
                  )
                    t.setMode(mode);
                }
              }}
            >
              {option}
            </Button>
          ))}
        </fieldset>
        <Checkbox
          checked={options.includeSubject}
          size="sm"
          ariaLabel={tr("translation.translateSubject")}
          onChange={(checked) => update("includeSubject", checked)}
        >
          {tr("translation.translateSubject")}
        </Checkbox>
        <p className="text-xs text-muted">
          {t.disabled
            ? t.disabledReason || tr("translation.openMailFirstHint")
            : options.source === options.target
              ? tr("translation.pickDiffTargetHint")
              : tr("translation.privacyHint")}
        </p>
        <footer className="row-between">
          <Button
            variant="ghost"
            size="sm"
            disabled={saving}
            onClick={() => {
              onClose();
              workspace.setOverlay({ type: "settings", tab: "translation" });
            }}
          >
            {tr("translation.translationSettings")}
          </Button>
          <Button
            size="sm"
            disabled={!canTranslate}
            onClick={() => {
              const { target, mode, includeSubject } = options;
              t.savePreferences({ target, mode, includeSubject });
              void t.translate(options);
              onClose(true);
            }}
          >
            {t.pending
              ? tr("translation.translating")
              : tr("translation.startTranslate")}
          </Button>
        </footer>
      </FadeScroll>
    </div>,
    document.body,
  );
}
