import type {
  aiSensitiveGuard as zhAiSensitiveGuard,
  sensitiveGuardErrors as zhSensitiveGuardErrors,
  translationSensitiveGuard as zhTranslationSensitiveGuard,
} from "../zh/sensitiveGuard.ts";

export const aiSensitiveGuard = {
  softBlockTitle: "AI analysis paused",
  softBlockDefaultReason:
    "This message may contain a verification code or password reset link.",
  softBlockRedactionNote:
    "Nothing has been sent to AI. If you continue, OmniMail will hide verification codes, phone numbers and card numbers on this device first.",
  softBlockAllowBtn: "Hide sensitive details and analyze",
  softBlockFooter:
    "Applies only to this message in this session. You can revoke access at any time.",
  hardBlockTitle: "AI analysis unavailable",
  hardBlockDefaultReason:
    "AI access is restricted to protect sensitive information.",
  hardBlockLockedHint: "The message won’t be sent to AI.",
  overrideActiveLabel: "AI access allowed with sensitive details hidden",
  overrideRevokeBtn: "Revoke access",
} satisfies typeof zhAiSensitiveGuard;

export const translationSensitiveGuard = {
  privacyGuardBadge: "Privacy Guard",
  hardBlockedBadge: "Translation unavailable",
  softBlockedDefaultNote:
    "Automatic translation paused because this message may contain a code or sign-in details.",
  softBlockedWithReason: "Automatic translation paused. {reason}",
  hardBlockedDefaultNote:
    "This message can’t be sent for translation because it may contain sensitive information.",
  translateAnywayBtn: "Hide sensitive details and translate",
  overriddenBadge: "Sensitive details hidden",
  revokeOverrideBtn: "Revoke access",
} satisfies typeof zhTranslationSensitiveGuard;

export const sensitiveGuardErrors = {
  ERR_AI_SENSITIVE_SOFT_BLOCKED:
    "This message may include a code or password reset link. Hide sensitive details to continue.",
} satisfies typeof zhSensitiveGuardErrors;
