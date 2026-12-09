import type { LanguageCode } from "../../types/settings";

export function detectMeetingPlatform(
  rawUrl?: string,
  lang: LanguageCode = "zh-CN",
): string | null {
  const url = (rawUrl ?? "").trim().toLowerCase();
  if (!url) return null;
  const isEn = lang === "en-US";
  if (url.includes("feishu.cn") || url.includes("larksuite.com")) {
    return isEn ? "Feishu" : "飞书识别";
  }
  if (url.includes("meeting.tencent.com") || url.includes("voovmeeting.com")) {
    return isEn ? "Tencent" : "腾讯会议";
  }
  if (url.includes("zoom.us") || url.includes("zoom.com")) {
    return "Zoom";
  }
  if (url.includes("meet.google.com")) {
    return "Google Meet";
  }
  if (url.includes("teams.microsoft.com") || url.includes("teams.live.com")) {
    return "Teams";
  }
  if (url.includes("webex.com")) {
    return "Webex";
  }
  return null;
}

export function pickerValueFromMs(atMs: number, allDay: boolean): string {
  if (!atMs) return "";
  const d = new Date(atMs);
  const pad = (n: number) => String(n).padStart(2, "0");
  if (allDay) {
    return `${d.getUTCFullYear()}-${pad(d.getUTCMonth() + 1)}-${pad(d.getUTCDate())}`;
  }
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

export function parsePickerMs(raw: string, allDay: boolean): number {
  const trimmed = raw.trim();
  if (!trimmed) return 0;
  if (allDay) return Date.parse(trimmed.slice(0, 10)) || 0;
  return Date.parse(trimmed.replace(" ", "T")) || 0;
}
