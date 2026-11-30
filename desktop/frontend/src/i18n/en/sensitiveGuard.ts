import type {
  aiSensitiveGuard as zhAiSensitiveGuard,
  sensitiveGuardErrors as zhSensitiveGuardErrors,
  translationSensitiveGuard as zhTranslationSensitiveGuard,
} from "../zh/sensitiveGuard.ts";

export const aiSensitiveGuard = {
  softBlockTitle: "Sensitive email paused",
  softBlockBadge: "Soft guard · Overrideable",
  guardEvidenceLabel: "Local trigger reason",
  softBlockDefaultReason:
    "Matched a verification code, one-time passcode, or password reset pattern.",
  softBlockRedactionNote:
    "Nothing has been sent yet. Before sending, verification codes, phone numbers, and card numbers are redacted locally to [REDACTED_CODE].",
  softBlockAllowBtn: "Redact & allow AI for this email",
  softBlockFooter:
    "Applies only to this email in this session · Revoke anytime",
  hardBlockTitle: "High-risk / private-key email blocked",
  hardBlockBadge: "Hard block",
  hardBlockDefaultReason:
    "High-risk phishing, PEM private keys, Spam/Trash folders, and blocked messages are strictly isolated.",
  hardBlockDesc:
    "To prevent key leaks or phishing manipulation, this email is permanently isolated locally and never sent to any AI model.",
  hardBlockLockedHint: "Permanently locked · Cannot be overridden",
  overrideActiveLabel: "Allowed with local redaction · Codes masked",
  overrideRevokeBtn: "Revoke",
} satisfies typeof zhAiSensitiveGuard;

export const translationSensitiveGuard = {
  privacyGuardBadge: "Privacy Guard",
  hardBlockedBadge: "Hard Block",
  softBlockedDefaultNote:
    "Possible verification code or login credential detected (auto-sending skipped). Translate once with local redaction if needed.",
  softBlockedWithReason:
    "{reason} (auto-sending skipped). Translate once with local redaction if needed.",
  hardBlockedDefaultNote:
    "High-risk, private-key, or restricted email is permanently locked from translation.",
  translateAnywayBtn: "Translate anyway",
  overriddenBadge: "Redacted override",
  revokeOverrideBtn: "Revoke override",
} satisfies typeof zhTranslationSensitiveGuard;

export const sensitiveGuardErrors = {
  ERR_AI_SENSITIVE_SOFT_BLOCKED:
    "Possible verification code or password reset email — paused by default; allow once with local redaction to proceed.",
} satisfies typeof zhSensitiveGuardErrors;
