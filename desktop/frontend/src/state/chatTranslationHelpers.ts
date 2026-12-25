import { Events } from "@wailsio/runtime";
import {
  CancelAiRequest,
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
  signal: AbortSignal;
  onBatch: (segments: Record<string, string | undefined>) => void;
}) {
  // TranslateMail 自行命中完整缓存或续翻缺失段落，避免重复读取与解析邮件。
  params.signal.throwIfAborted();
  const requestId = crypto.randomUUID();
  const cancel = () => void CancelAiRequest(requestId).catch(() => undefined);
  params.signal.addEventListener("abort", cancel, { once: true });
  const off = Events.On("omnimail:mail:translation-batch", (ev) => {
    const data = ev.data as
      { requestId?: string; segments?: Record<string, string> } | undefined;
    if (data?.requestId === requestId && data.segments) {
      if (params.signal.aborted) cancel();
      else params.onBatch(data.segments);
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
    return finalRes;
  } finally {
    params.signal.removeEventListener("abort", cancel);
    off();
  }
}
