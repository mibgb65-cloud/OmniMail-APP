import type { t } from "../../../i18n/index.ts";
import { translationPercent } from "./translationProgress.ts";

export type BannerPhase = "pending" | "partial" | "failed" | "complete";

export function isSkippedOnlyPartial(
  done: number,
  total: number,
  failedSegments = 0,
) {
  return (
    done > 0 &&
    failedSegments > 0 &&
    total > 0 &&
    done + failedSegments >= total
  );
}

export function retryLabel(
  tr: typeof t,
  partial: boolean,
  done: number,
  total = 0,
  failedSegments = 0,
) {
  if (partial && isSkippedOnlyPartial(done, total, failedSegments)) {
    return tr("translation.retrySkipped");
  }
  return partial
    ? tr("translation.resumeAt", { next: done + 1 })
    : tr("translation.retryFailed");
}

export function progressNote(
  tr: typeof t,
  phase: BannerPhase,
  pair: string,
  done: number,
  total: number,
  error?: string,
  failedSegments = 0,
) {
  const params = {
    done,
    total,
    failed: failedSegments,
    next: done + 1,
    percent: translationPercent(done, total),
    error: error ?? "",
  };
  switch (phase) {
    case "pending":
      return total
        ? `${pair} · ${tr("translation.segmentProgress", params)}`
        : tr("translation.preparing");
    case "partial":
      if (isSkippedOnlyPartial(done, total, failedSegments)) {
        return tr(
          error ? "translation.savedSkipped" : "translation.savedSkippedPlain",
          params,
        );
      }
      return tr(
        error ? "translation.savedFailure" : "translation.savedPaused",
        params,
      );
    case "failed":
      return total ? tr("translation.firstFailed", params) : error;
    case "complete":
      return `${pair} · ${tr("translation.segmentTotal", params)}`;
  }
}
