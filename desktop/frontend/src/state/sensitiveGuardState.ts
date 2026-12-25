import type { LanguageCode } from "../types/settings.ts";

export type SensitiveBlockTier = "soft" | "hard";

export interface SensitiveBlockInfo {
  tier: SensitiveBlockTier;
  reason: string;
}

export interface SensitiveGuardSnapshot {
  sensitiveBlocks: Record<string, SensitiveBlockInfo>;
  overriddenSensitiveIds: ReadonlySet<string>;
}

export interface GuardCheckMail {
  id: string;
  folder: string;
  securityWarning?: { level: string };
}

const LEGACY_REASON_ZH_MAP: Record<string, string> = {
  当前邮件已被手动标记为禁止AI读取: "当前邮件已被手动标记为禁止 AI 读取",
  邮件正文可能包含疑似验证码内容: "邮件正文可能包含验证码",
  "邮件位于垃圾邮件箱，已按隐私策略禁止外发":
    "垃圾邮件已按隐私设置禁止发送给 AI",
  "邮件位于回收站，已按隐私策略禁止外发": "回收站邮件已按隐私设置禁止发送给 AI",
  本地安全检查判定为高危钓鱼风险邮件: "本地安全检查发现较高钓鱼风险",
  "检测到 PEM 私钥文本块，严禁外发": "检测到私钥内容，已阻止发送给 AI",
  "主题命中一次性验证码/动态口令特征": "邮件主题可能包含一次性验证码或动态口令",
  正文检测到验证码标签及邻近独立验证码数字: "邮件正文可能包含验证码",
  主题命中账号密码重置通知特征: "邮件主题可能涉及密码重置",
  正文检测到密码重置指引与验证链接特征:
    "邮件正文可能包含密码重置指引或验证链接",
};

const SENSITIVE_REASON_EN_MAP: Record<string, string> = {
  "垃圾邮件已按隐私设置禁止发送给 AI":
    "Spam emails are blocked from being sent to AI by your privacy settings.",
  "回收站邮件已按隐私设置禁止发送给 AI":
    "Trash emails are blocked from being sent to AI by your privacy settings.",
  本地安全检查发现较高钓鱼风险:
    "Local security checks detected a high phishing risk.",
  "检测到私钥内容，已阻止发送给 AI":
    "Private key content was detected and blocked from being sent to AI.",
  邮件主题可能包含一次性验证码或动态口令:
    "Subject may contain a one-time verification code or passcode.",
  邮件正文可能包含验证码: "Body may contain a verification code.",
  邮件主题可能涉及密码重置: "Subject may relate to a password reset.",
  邮件正文可能包含密码重置指引或验证链接:
    "Body may contain password reset instructions or verification links.",
  "当前邮件已被手动标记为禁止 AI 读取":
    "This email was manually marked as blocked from AI access.",
};

export function localizeSensitiveReason(
  reason: string,
  lang: LanguageCode,
): string {
  const trimmed = reason.trim();
  if (!trimmed) return trimmed;
  const canonical = LEGACY_REASON_ZH_MAP[trimmed] ?? trimmed;
  if (lang !== "en-US") return canonical;
  return SENSITIVE_REASON_EN_MAP[canonical] ?? trimmed;
}

export function createSensitiveGuardState(): SensitiveGuardSnapshot {
  return {
    sensitiveBlocks: {},
    overriddenSensitiveIds: new Set<string>(),
  };
}

export function recordSensitiveBlockInState(
  state: SensitiveGuardSnapshot,
  mailId: string,
  tier: SensitiveBlockTier,
  reason: string,
): SensitiveGuardSnapshot {
  if (!mailId) return state;
  const existing = state.sensitiveBlocks[mailId];
  // 已确认硬拦截的邮件不允许被降级为软拦截。
  if (existing?.tier === "hard" && tier === "soft") {
    return state;
  }
  const nextReason = reason.trim() || existing?.reason || "";
  const nextBlocks: Record<string, SensitiveBlockInfo> = {
    ...state.sensitiveBlocks,
    [mailId]: { tier, reason: nextReason },
  };
  let nextOverrides = state.overriddenSensitiveIds;
  if (tier === "hard" && state.overriddenSensitiveIds.has(mailId)) {
    const updated = new Set(state.overriddenSensitiveIds);
    updated.delete(mailId);
    nextOverrides = updated;
  }
  return {
    sensitiveBlocks: nextBlocks,
    overriddenSensitiveIds: nextOverrides,
  };
}

export function allowSensitiveOnceInState(
  state: SensitiveGuardSnapshot,
  mailId: string,
): SensitiveGuardSnapshot {
  if (!mailId || state.sensitiveBlocks[mailId]?.tier === "hard") {
    return state;
  }
  if (state.overriddenSensitiveIds.has(mailId)) return state;
  const next = new Set(state.overriddenSensitiveIds);
  next.add(mailId);
  return {
    sensitiveBlocks: state.sensitiveBlocks,
    overriddenSensitiveIds: next,
  };
}

export function revokeSensitiveOverrideInState(
  state: SensitiveGuardSnapshot,
  mailId: string,
): SensitiveGuardSnapshot {
  if (!mailId || !state.overriddenSensitiveIds.has(mailId)) return state;
  const next = new Set(state.overriddenSensitiveIds);
  next.delete(mailId);
  return {
    sensitiveBlocks: state.sensitiveBlocks,
    overriddenSensitiveIds: next,
  };
}

export function resolveMailSensitiveBlock(
  mail: GuardCheckMail | null | undefined,
  sensitiveBlocks: Record<string, SensitiveBlockInfo>,
  lang: LanguageCode = "zh-CN",
): SensitiveBlockInfo | null {
  if (!mail) return null;
  if (mail.folder === "spam") {
    return {
      tier: "hard",
      reason: localizeSensitiveReason(
        "垃圾邮件已按隐私设置禁止发送给 AI",
        lang,
      ),
    };
  }
  if (mail.folder === "trash") {
    return {
      tier: "hard",
      reason: localizeSensitiveReason(
        "回收站邮件已按隐私设置禁止发送给 AI",
        lang,
      ),
    };
  }
  if (mail.securityWarning?.level === "danger") {
    return {
      tier: "hard",
      reason: localizeSensitiveReason("本地安全检查发现较高钓鱼风险", lang),
    };
  }
  const recorded = sensitiveBlocks[mail.id];
  if (!recorded) return null;
  return {
    tier: recorded.tier,
    reason: localizeSensitiveReason(recorded.reason, lang),
  };
}

export function isMailBlockedForAi(
  mail: GuardCheckMail | null | undefined,
  state: SensitiveGuardSnapshot,
): boolean {
  if (!mail) return false;
  const block = resolveMailSensitiveBlock(mail, state.sensitiveBlocks);
  if (!block) return false;
  if (block.tier === "hard") return true;
  return !state.overriddenSensitiveIds.has(mail.id);
}
