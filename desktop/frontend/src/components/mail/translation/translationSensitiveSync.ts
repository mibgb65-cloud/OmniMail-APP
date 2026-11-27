import type { SensitiveBlockInfo } from "../../../state/sensitiveGuardState.ts";
import type { TranslationEntry } from "./translationStreamState.ts";

export function revokeSoftTranslationEntry(
  entry: TranslationEntry | undefined,
  reason: string,
): TranslationEntry | undefined {
  if (!entry) return undefined;
  return {
    ...entry,
    mode: "original",
    phase: "failed",
    completedBatches: 0,
    totalBatches: 0,
    completedSegments: 0,
    totalSegments: 0,
    animateNew: false,
    cached: false,
    error: reason,
    errorCode: "ERR_AI_SENSITIVE_SOFT_BLOCKED",
    result: {
      ...entry.result,
      content: {
        ...entry.result.content,
        subject: "",
        segments: {},
      },
    },
  };
}

export function deriveEffectiveTranslationEntry(
  entry: TranslationEntry | undefined,
  block: SensitiveBlockInfo | undefined,
  isOverridden: boolean,
  softReason: string,
): TranslationEntry | undefined {
  if (!entry) return undefined;
  if (
    block?.tier === "soft" &&
    !isOverridden &&
    (entry.completedBatches > 0 || entry.mode !== "original")
  ) {
    return revokeSoftTranslationEntry(entry, softReason);
  }
  if (
    isOverridden &&
    entry.errorCode === "ERR_AI_SENSITIVE_SOFT_BLOCKED" &&
    entry.completedBatches === 0
  ) {
    return undefined;
  }
  return entry;
}
