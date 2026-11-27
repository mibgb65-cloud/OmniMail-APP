import { useI18n } from "../../../i18n/index.ts";
import { Icon } from "../../common/Icon.tsx";
import { getLanguages, type SourceLanguage } from "./translationLanguages.ts";
import {
  getTranslationModes,
  type TranslationMode,
  type TranslationResult,
} from "./translationTypes.ts";

export interface TranslationBannerViewProps {
  result?: TranslationResult;
  language: SourceLanguage;
  pending: boolean;
  partial: boolean;
  hasTranslation: boolean;
  failed: boolean;
  disabled: boolean;
  completedBatches: number;
  totalBatches: number;
  error?: string;
  errorCode?: string;
  isSensitiveOverridden: boolean;
  mode: TranslationMode;
  onSetMode: (mode: TranslationMode) => void;
  onRetry: () => void;
  onTranslateAnyway: () => void;
  onRevokeOverride: () => void;
  onOpenSettings: () => void;
}

export function TranslationBannerView(props: TranslationBannerViewProps) {
  const { lang, t: tr } = useI18n();
  const {
    result,
    language,
    pending,
    partial,
    hasTranslation,
    failed,
    disabled,
    completedBatches,
    totalBatches,
    error,
    errorCode,
    isSensitiveOverridden,
    mode,
    onSetMode,
    onRetry,
    onTranslateAnyway,
    onRevokeOverride,
    onOpenSettings,
  } = props;
  if (!result && !error && !pending) return null;

  const isSoftBlocked =
    !pending &&
    !hasTranslation &&
    errorCode === "ERR_AI_SENSITIVE_SOFT_BLOCKED";
  const isHardBlocked = !pending && errorCode === "ERR_AI_SENSITIVE_BLOCKED";
  const showOverrideTag =
    isSensitiveOverridden && hasTranslation && !pending && !isHardBlocked;

  const languageMap = getLanguages(lang);
  const modes = getTranslationModes(tr);
  const value = result?.content;
  const detectedSource =
    value && value.source !== "auto" ? value.source : language;
  const source =
    detectedSource === "auto"
      ? tr("translation.autoDetect")
      : languageMap[detectedSource];
  const progress =
    totalBatches > 0
      ? tr("translation.bannerBatchProgress", {
          done: completedBatches,
          total: totalBatches,
        })
      : "";
  const renderedLabel =
    mode === "original"
      ? tr("translation.bannerShowingOriginal")
      : mode === "translated"
        ? tr("translation.bannerInlineRendered")
        : tr("translation.bannerBilingualRendered");
  const note = isSoftBlocked
    ? error
      ? tr("translation.softBlockedWithReason", { reason: error })
      : tr("translation.softBlockedDefaultNote")
    : isHardBlocked
      ? error || tr("translation.hardBlockedDefaultNote")
      : pending
        ? tr("translation.bannerTranslating", { progress })
        : partial
          ? tr("translation.bannerPartialFailed", {
              progress,
              error: error ?? "",
            })
          : error ||
            `${source} → ${value ? languageMap[value.target] : ""} · ${renderedLabel}`;

  const toneClass = isSoftBlocked
    ? " is-sensitive-soft"
    : isHardBlocked
      ? " is-sensitive-hard"
      : "";

  return (
    <div
      className={`translation-banner${toneClass}`}
      data-sensitive-banner={
        isSoftBlocked ? "soft" : isHardBlocked ? "hard" : undefined
      }
    >
      <div className="translation-banner-status" role="status">
        {isSoftBlocked ? (
          <span className="pill translation-badge is-soft">
            <Icon name="shieldWarning" size={14} />
            {tr("translation.privacyGuardBadge")}
          </span>
        ) : isHardBlocked ? (
          <span className="pill translation-badge is-hard">
            <Icon name="lock" size={14} />
            {tr("translation.hardBlockedBadge")}
          </span>
        ) : (
          <span className="pill translation-badge">
            <Icon name="language" size={14} />
            {tr("translation.translate")}
          </span>
        )}
        <span>{note}</span>
        {showOverrideTag && (
          <span className="pill translation-override-pill">
            <span className="ai-override-dot" aria-hidden="true" />
            {tr("translation.overriddenBadge")}
          </span>
        )}
      </div>
      <div className="translation-banner-actions">
        {showOverrideTag && (
          <button
            type="button"
            className="btn btn-ghost btn-sm translation-override-revoke"
            onClick={onRevokeOverride}
          >
            {tr("translation.revokeOverrideBtn")}
          </button>
        )}
        {value && (pending || hasTranslation) && (
          <div
            className="translation-display-modes"
            role="group"
            aria-label={tr("translation.bannerModesAria")}
          >
            {modes.map(({ id, label }) => (
              <button
                type="button"
                key={id}
                aria-pressed={mode === id}
                onClick={() => onSetMode(id)}
              >
                {label}
              </button>
            ))}
          </div>
        )}
        {isSoftBlocked && (
          <button
            type="button"
            className="btn btn-sm translation-override-cta"
            disabled={disabled}
            onClick={onTranslateAnyway}
          >
            {tr("translation.translateAnywayBtn")}
          </button>
        )}
        {failed && result && !isSoftBlocked && !isHardBlocked && (
          <button
            type="button"
            className="btn btn-secondary btn-sm"
            disabled={disabled}
            onClick={onRetry}
          >
            {tr("translation.retryTranslate")}
          </button>
        )}
        <button
          type="button"
          className="btn btn-ghost btn-sm"
          onClick={onOpenSettings}
        >
          {tr("translation.bannerSettingsShort")}
        </button>
      </div>
    </div>
  );
}
