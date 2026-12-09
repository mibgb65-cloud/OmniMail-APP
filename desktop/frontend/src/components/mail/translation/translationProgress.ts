import { isLanguage } from "./translationLanguages.ts";
import type {
  MailTranslation,
  TranslationMode,
  TranslationResult,
} from "./translationTypes";
import type { TranslationProvider } from "../../../types/settings";

export interface TranslationRequestKey {
  profileId: string;
  mailId: string;
  requestId: string;
}

interface Progress {
  completedBatches: number;
  totalBatches: number;
  completedSegments: number;
  totalSegments: number;
  failedSegments?: number;
  cached?: boolean;
}

export type TranslationBatch = Progress &
  TranslationRequestKey &
  Pick<MailTranslation, "source" | "segments"> & {
    subject?: string;
    failureMessage?: string;
    initial?: boolean;
  };

export interface TranslationEntry extends Progress {
  key: TranslationRequestKey;
  provider: TranslationProvider;
  result: TranslationResult;
  mode: TranslationMode;
  phase: "pending" | "complete" | "partial" | "failed";
  animateNew?: boolean;
  error?: string;
  errorCode?: string;
}

export function matchesTranslationRequest(
  key: TranslationRequestKey,
  candidate: unknown,
): boolean {
  return (
    typeof candidate === "object" &&
    candidate !== null &&
    "profileId" in candidate &&
    candidate.profileId === key.profileId &&
    "mailId" in candidate &&
    candidate.mailId === key.mailId &&
    "requestId" in candidate &&
    candidate.requestId === key.requestId
  );
}

function count(value: unknown, min: number, max: number): value is number {
  return (
    typeof value === "number" &&
    Number.isInteger(value) &&
    value >= min &&
    value <= max
  );
}

export function readBatch(
  key: TranslationRequestKey,
  payload: unknown,
): TranslationBatch | undefined {
  if (!matchesTranslationRequest(key, payload)) return;
  const d = payload as Record<string, unknown>;
  if (
    !count(d.totalSegments, 1, 800) ||
    !count(d.completedSegments, 0, d.totalSegments) ||
    !count(d.totalBatches, 1, d.totalSegments) ||
    !count(d.completedBatches, 0, d.totalBatches) ||
    !d.segments ||
    typeof d.segments !== "object" ||
    Array.isArray(d.segments)
  )
    return;
  const failedSegments = d.failedSegments === undefined ? 0 : d.failedSegments;
  if (!count(failedSegments, 0, d.totalSegments - d.completedSegments)) return;
  const segments = Object.entries(d.segments);
  if (
    segments.length > d.completedSegments ||
    !segments.every(
      ([k, v]) =>
        k.length > 0 &&
        k.length <= 120000 &&
        typeof v === "string" &&
        v.length > 0 &&
        v.length <= 200000,
    )
  )
    return;
  return {
    ...key,
    segments: Object.fromEntries(segments),
    source: isLanguage(d.source) ? d.source : "auto",
    subject: typeof d.subject === "string" ? d.subject : undefined,
    failureMessage:
      typeof d.failureMessage === "string" ? d.failureMessage : undefined,
    completedSegments: d.completedSegments,
    totalSegments: d.totalSegments,
    failedSegments,
    completedBatches: d.completedBatches,
    totalBatches: d.totalBatches,
    cached: d.cached === true,
    initial: d.initial === true,
  };
}

export function translationPercent(done: number, total: number) {
  return total ? Math.round((100 * done) / total) : 0;
}
