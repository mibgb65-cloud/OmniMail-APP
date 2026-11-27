import type { t } from "../../../i18n/index.ts";
import { translationPercent } from "./translationProgress.ts";

export type BannerPhase = "pending" | "partial" | "failed" | "complete";
export function retryLabel(tr: typeof t, partial: boolean, done: number) {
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
) {
  const params = {
    done,
    total,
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
