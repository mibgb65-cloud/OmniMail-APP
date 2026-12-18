import type { MailItem } from "../../types/mail";

type AvatarTone = MailItem["avatarTone"];

const tones: AvatarTone[] = [
  "blue",
  "emerald",
  "indigo",
  "amber",
  "rose",
  "slate",
];

// 同一个邮箱在阅读器和对话中使用同一颜色，地址缺失时按姓名取色。
export function identityTone(email: string, fallback: AvatarTone, name = "") {
  const key = (email?.trim() || name.trim()).toLowerCase();
  if (!key) return fallback;
  let hash = 0;
  for (const char of key)
    hash = (Math.imul(hash, 31) + char.charCodeAt(0)) >>> 0;
  return tones[hash % tones.length];
}

export function identityText(name: string, fallback: string, small = false) {
  const display = (name?.trim() || fallback?.trim() || "?").split("@")[0];
  const han = display.match(/\p{Script=Han}+/u)?.[0];
  if (han) {
    const chars = Array.from(han);
    if (small) return chars[0];
    return chars.length <= 3
      ? chars.slice(-2).join("")
      : chars.slice(0, 2).join("");
  }
  const words = display.match(/[\p{L}\p{N}]+/gu) ?? [];
  const first = Array.from(words[0] ?? fallback ?? "?")[0] ?? "?";
  if (small) return first.toUpperCase();
  const last =
    words.length > 1
      ? Array.from(words[words.length - 1])[0]
      : Array.from(words[0] ?? "")[1];
  return Array.from((first + (last ?? "")).toUpperCase())
    .slice(0, 2)
    .join("");
}
