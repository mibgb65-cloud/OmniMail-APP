import { useI18n } from "../../../i18n/index.ts";
import { TranslationStatusBadge } from "./TranslationStatusBadge";
import { progressNote, retryLabel } from "./bannerProgress.ts";
import { TranslationTrack } from "./TranslationTrack.tsx";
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
  completedSegments: number;
  totalSegments: number;
  failedSegments?: number;
  cached: boolean;
  onCancel: () => void;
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
  const { result, pending, partial, hasTranslation, failed, error, errorCode } =
    props;
  const {
    completedSegments: done,
    totalSegments: total,
    failedSegments = 0,
  } = props;
  if (!result && !error && !pending) return null;

  const isSoftBlocked =
    !pending &&
    !hasTranslation &&
    errorCode === "ERR_AI_SENSITIVE_SOFT_BLOCKED";
  const isHardBlocked = !pending && errorCode === "ERR_AI_SENSITIVE_BLOCKED";
  const showOverrideTag =
    props.isSensitiveOverridden && hasTranslation && !pending && !isHardBlocked;

  const languageMap = getLanguages(lang);
  const modes = getTranslationModes(tr);
  const value = result?.content;
  const detectedSource =
    value && value.source !== "auto" ? value.source : props.language;
  const source =
    detectedSource === "auto"
      ? tr("translation.autoDetect")
      : languageMap[detectedSource];
  const phase = pending
    ? "pending"
    : partial
      ? "partial"
      : failed
        ? "failed"
        : "complete";
  const pair = `${source} → ${value ? languageMap[value.target] : ""}`;
  const note = isSoftBlocked
    ? error
      ? tr("translation.softBlockedWithReason", { reason: error })
      : tr("translation.softBlockedDefaultNote")
    : isHardBlocked
      ? error || tr("translation.hardBlockedDefaultNote")
      : progressNote(tr, phase, pair, done, total, error, failedSegments);
  const toneClass = isSoftBlocked
    ? " is-sensitive-soft"
    : isHardBlocked
      ? " is-sensitive-hard"
      : "";

  return (
    <div
      className={`translation-banner${toneClass}`}
      data-phase={toneClass ? undefined : phase}
      data-sensitive-banner={
        isSoftBlocked ? "soft" : isHardBlocked ? "hard" : undefined
      }
    >
      <div className="translation-banner-status" role="status">
        <TranslationStatusBadge
          phase={phase}
          soft={isSoftBlocked}
          hard={isHardBlocked}
        />
        <span>{note}</span>
        {pending && <small>{tr("translation.streaming")}</small>}
        {phase === "complete" && (
          <small
            className="translation-local"
            title={tr("translation.localHint")}
          >
            {tr("translation.localBadge")}
          </small>
        )}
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
            onClick={props.onRevokeOverride}
          >
            {tr("translation.revokeOverrideBtn")}
          </button>
        )}
        {value && (pending || partial || hasTranslation) && (
          <div
            className="translation-display-modes"
            role="group"
            aria-label={tr("translation.bannerModesAria")}
          >
            {modes.map(({ id, label }) => (
              <button
                type="button"
                key={id}
                aria-pressed={props.mode === id}
                onClick={() => props.onSetMode(id)}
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
            disabled={props.disabled}
            onClick={props.onTranslateAnyway}
          >
            {tr("translation.translateAnywayBtn")}
          </button>
        )}
        {failed && result && !isSoftBlocked && !isHardBlocked && (
          <button
            type="button"
            className="btn translation-retry btn-sm"
            disabled={props.disabled}
            onClick={props.onRetry}
          >
            {retryLabel(tr, partial, done, total, failedSegments)}
          </button>
        )}
        {pending && (
          <button className="btn btn-ghost btn-sm" onClick={props.onCancel}>
            {tr("translation.stop")}
          </button>
        )}
        {phase === "complete" && (
          <button
            className="btn btn-ghost btn-sm"
            disabled={props.disabled}
            onClick={props.onRetry}
          >
            {tr("translation.refresh")}
          </button>
        )}
        <button
          type="button"
          className="btn btn-ghost btn-sm"
          onClick={props.onOpenSettings}
        >
          {tr("translation.bannerSettingsShort")}
        </button>
      </div>
      {!toneClass && (
        <TranslationTrack
          phase={phase}
          done={done}
          total={total}
          cached={props.cached}
        />
      )}
    </div>
  );
}
