import { Badge } from "../../ui/badge";
import { Button } from "../../ui/button";
import { useI18n } from "../../../i18n/index.ts";
import { TranslationStatusBadge } from "./TranslationStatusBadge";
import { progressNote, retryLabel } from "./bannerProgress.ts";
import { TranslationTrack } from "./TranslationTrack.tsx";
import { getLanguages } from "./translationLanguages.ts";
import { getTranslationModes } from "./translationTypes.ts";

import type { TranslationBannerViewProps } from "./translationBannerProps";
export type { TranslationBannerViewProps };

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
          <Badge variant="base" className="translation-override-pill">
            <span className="ai-override-dot" aria-hidden="true" />
            {tr("translation.overriddenBadge")}
          </Badge>
        )}
      </div>
      <div className="translation-banner-actions">
        {showOverrideTag && (
          <Button
            variant="ghost"
            size="sm"
            className="translation-override-revoke"
            onClick={props.onRevokeOverride}
          >
            {tr("translation.revokeOverrideBtn")}
          </Button>
        )}
        {value && (pending || partial || hasTranslation) && (
          <div
            className="translation-display-modes"
            role="group"
            aria-label={tr("translation.bannerModesAria")}
          >
            {modes.map(({ id, label }) => (
              <Button
                variant="plain"
                key={id}
                aria-pressed={props.mode === id}
                onClick={() => props.onSetMode(id)}
              >
                {label}
              </Button>
            ))}
          </div>
        )}
        {isSoftBlocked && (
          <Button
            variant="base"
            size="sm"
            className="translation-override-cta"
            disabled={props.disabled}
            onClick={props.onTranslateAnyway}
          >
            {tr("translation.translateAnywayBtn")}
          </Button>
        )}
        {failed && result && !isSoftBlocked && !isHardBlocked && (
          <Button
            variant="base"
            size="sm"
            className="translation-retry"
            disabled={props.disabled}
            onClick={props.onRetry}
          >
            {retryLabel(tr, partial, done, total, failedSegments)}
          </Button>
        )}
        {pending && (
          <Button variant="ghost" size="sm" onClick={props.onCancel}>
            {tr("translation.stop")}
          </Button>
        )}
        {phase === "complete" && (
          <Button
            variant="ghost"
            size="sm"
            disabled={props.disabled}
            onClick={props.onRetry}
          >
            {tr("translation.refresh")}
          </Button>
        )}
        <Button variant="ghost" size="sm" onClick={props.onOpenSettings}>
          {tr("translation.bannerSettingsShort")}
        </Button>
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
