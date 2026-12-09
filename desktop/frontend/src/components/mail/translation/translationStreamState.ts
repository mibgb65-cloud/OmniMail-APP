import type { TranslationMode, TranslationOptions } from "./translationTypes";
import type { TranslationProvider } from "../../../types/settings";
import {
  matchesTranslationRequest,
  type TranslationRequestKey,
  type TranslationBatch,
  type TranslationEntry,
} from "./translationProgress.ts";

export {
  matchesTranslationRequest,
  type TranslationRequestKey,
  type TranslationBatch,
  type TranslationEntry,
};

export function sameTranslationSettings(
  a: TranslationOptions,
  b: TranslationOptions,
) {
  return (
    a.source === b.source &&
    a.target === b.target &&
    a.includeSubject === b.includeSubject
  );
}

export function startTranslation(
  key: TranslationRequestKey,
  options: TranslationOptions,
  provider: TranslationProvider,
  previous?: TranslationEntry,
  preserveMode = false,
  forceRefresh = false,
): TranslationEntry {
  const sameProvider = previous?.provider === provider ? previous : undefined;
  const retry =
    !forceRefresh &&
    sameProvider?.phase === "partial" &&
    sameTranslationSettings(sameProvider.result.options, options)
      ? sameProvider
      : undefined;
  return {
    key,
    provider,
    result: {
      options,
      content: retry?.result.content ?? {
        source: options.source,
        target: options.target,
        subject: "",
        segments: {},
      },
    },
    phase: "pending",
    mode: preserveMode && sameProvider ? sameProvider.mode : options.mode,
    completedBatches: 0,
    totalBatches: 0,
    completedSegments: retry?.completedSegments ?? 0,
    totalSegments: retry?.totalSegments ?? 0,
    failedSegments: 0,
    animateNew: false,
  };
}

export function changeTranslationMode(
  entry: TranslationEntry,
  mode: TranslationMode,
): TranslationEntry {
  return {
    ...entry,
    mode,
    animateNew: false,
    result:
      mode === "original"
        ? entry.result
        : { ...entry.result, options: { ...entry.result.options, mode } },
  };
}

export function applyTranslationBatch(
  entry: TranslationEntry | undefined,
  batch: TranslationBatch,
): TranslationEntry | undefined {
  if (
    !entry ||
    entry.phase !== "pending" ||
    !matchesTranslationRequest(entry.key, batch)
  )
    return entry;
  const content = entry.result.content;
  const replace = batch.initial || batch.cached;
  if (
    (!replace || entry.animateNew) &&
    batch.completedSegments < entry.completedSegments
  )
    return entry;
  return {
    ...entry,
    completedBatches: Math.max(entry.completedBatches, batch.completedBatches),
    totalBatches: batch.totalBatches,
    completedSegments: batch.completedSegments,
    totalSegments: batch.totalSegments,
    failedSegments: batch.failedSegments ?? 0,
    cached: batch.cached,
    animateNew: !replace,
    result: {
      ...entry.result,
      content: {
        ...content,
        source: batch.source === "auto" ? content.source : batch.source,
        subject: batch.subject || (replace ? "" : content.subject),
        segments: replace
          ? batch.segments
          : { ...content.segments, ...batch.segments },
      },
    },
  };
}

export function finishTranslation(
  entry: TranslationEntry | undefined,
  snapshot: TranslationBatch,
) {
  const updated = applyTranslationBatch(entry, snapshot);
  if (!updated || updated === entry) return entry;
  // 仅最后的完整响应能写入完整缓存；收到最后一批事件不代表请求已成功结束。
  if (snapshot.completedSegments < snapshot.totalSegments)
    return {
      ...updated,
      phase:
        snapshot.completedSegments || !snapshot.failureMessage
          ? "partial"
          : "failed",
      error: snapshot.failureMessage,
    } satisfies TranslationEntry;
  return {
    ...updated,
    phase: "complete",
    failedSegments: 0,
    completedBatches: snapshot.completedBatches,
    result: {
      ...updated.result,
      content: {
        ...updated.result.content,
        subject: snapshot.subject ?? "",
        segments: snapshot.segments,
      },
    },
  } satisfies TranslationEntry;
}

export function failTranslation(
  entry: TranslationEntry | undefined,
  key: TranslationRequestKey,
  error: string,
  errorCode?: string,
  paused = false,
) {
  if (
    !entry ||
    entry.phase !== "pending" ||
    !matchesTranslationRequest(key, entry.key)
  )
    return entry;
  if (
    errorCode === "ERR_AI_SENSITIVE_BLOCKED" ||
    errorCode === "ERR_AI_SENSITIVE_SOFT_BLOCKED"
  ) {
    const empty = startTranslation(key, entry.result.options, entry.provider);
    return {
      ...empty,
      mode: "original",
      phase: "failed",
      error,
      errorCode,
    } satisfies TranslationEntry;
  }
  const hasDone = Object.keys(entry.result.content.segments).length > 0;
  return {
    ...entry,
    phase: paused || hasDone ? "partial" : "failed",
    error,
    errorCode,
  } satisfies TranslationEntry;
}

export function canReuseTranslation(
  entry: TranslationEntry | undefined,
  options: TranslationOptions,
  provider: TranslationProvider,
) {
  return (
    entry?.phase === "complete" &&
    entry.provider === provider &&
    sameTranslationSettings(entry.result.options, options)
  );
}
