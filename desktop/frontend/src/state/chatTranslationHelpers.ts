import { Events } from "@wailsio/runtime";
import {
  GetCachedMailTranslation,
  TranslateMail,
} from "../../bindings/omnimail/services/aiservice";
import type { TranslationProvider } from "../types/settings";

export function isForeignLanguageParagraphs(
  paragraphs: string[],
  uiLang: string,
): boolean {
  const sample = paragraphs.join(" ").trim();
  if (!sample) return false;
  const hasCjk = /[\u4e00-\u9fff]/.test(sample);
  const latinLetters = (sample.match(/[A-Za-z]/g) ?? []).length;
  return uiLang.startsWith("zh") ? !hasCjk && latinLetters >= 12 : hasCjk;
}

export function buildDemoTranslationMap(
  paragraphs: string[],
  target: string,
): Record<string, string> {
  const out: Record<string, string> = {};
  for (const p of paragraphs) {
    const key = p.trim();
    if (!key) continue;
    out[key] = target.startsWith("zh")
      ? `【译文】${key}`
      : `[Translated] ${key}`;
  }
  return out;
}

export async function fetchDesktopBubbleTranslation(params: {
  profileId: string;
  mailId: string;
  provider: TranslationProvider;
  target: string;
  onBatch: (segments: Record<string, string | undefined>) => void;
}): Promise<Record<string, string | undefined>> {
  const cached = await GetCachedMailTranslation({
    profileId: params.profileId,
    mailId: params.mailId,
    provider: params.provider,
    target: params.target,
    includeSubject: false,
  }).catch(() => null);

  if (cached?.found && cached.segments) {
    return cached.segments;
  }

  const requestId = crypto.randomUUID();
  const off = Events.On("omnimail:mail:translation-batch", (ev) => {
    const data = ev.data as
      { requestId?: string; segments?: Record<string, string> } | undefined;
    if (data?.requestId === requestId && data.segments) {
      params.onBatch(data.segments);
    }
  });

  try {
    const finalRes = await TranslateMail({
      profileId: params.profileId,
      mailId: params.mailId,
      requestId,
      provider: params.provider,
      source: "auto",
      target: params.target,
      includeSubject: false,
      consentConfirmed: true,
    });
    return finalRes.segments ?? {};
  } finally {
    off();
  }
}
