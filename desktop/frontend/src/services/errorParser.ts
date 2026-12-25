import {
  getCurrentLanguage,
  translateWithLang,
  type TranslationKey,
} from "../i18n/index.ts";
import { localizeSensitiveReason } from "../state/sensitiveGuardState.ts";
import type { LanguageCode } from "../types/settings.ts";

export interface ParsedBackendError {
  code: string;
  message: string;
}

const ERROR_CODE_KEYS: Record<string, TranslationKey> = {
  ERR_PIN_REQUIRED: "errors.ERR_PIN_REQUIRED",
  ERR_PIN_INVALID: "errors.ERR_PIN_INVALID",
  ERR_AUTH_EXPIRED: "errors.ERR_AUTH_EXPIRED",
  ERR_IDENTITY_LOCKED: "errors.ERR_IDENTITY_LOCKED",
  ERR_UNDO_WINDOW_EXPIRED: "errors.ERR_UNDO_WINDOW_EXPIRED",
  ERR_AI_DISABLED: "errors.ERR_AI_DISABLED",
  ERR_AI_CONSENT_REQUIRED: "errors.ERR_AI_CONSENT_REQUIRED",
  ERR_AI_SENSITIVE_BLOCKED: "errors.ERR_AI_SENSITIVE_BLOCKED",
  ERR_AI_SENSITIVE_SOFT_BLOCKED: "errors.ERR_AI_SENSITIVE_SOFT_BLOCKED",
  ERR_TRANSLATION_FAILED: "errors.ERR_TRANSLATION_FAILED",
  ERR_NETWORK_OFFLINE: "errors.ERR_NETWORK_OFFLINE",
  ERR_DISK_FULL: "errors.ERR_DISK_FULL",
  ERR_INVALID_INPUT: "errors.ERR_INVALID_INPUT",
  ERR_NOT_FOUND: "errors.ERR_NOT_FOUND",
  ERR_CONN_FAILED: "errors.ERR_CONN_FAILED",
  ERR_PROXY_UNREACHABLE: "networkProxy.testFailed",
  ERR_OAUTH_MAILBOX_REQUIRED: "networkProxy.accountOAuthAddressError",
  ERR_JMAP_DISCOVERY_FAILED: "errors.ERR_JMAP_DISCOVERY_FAILED",
  ERR_JMAP_CAPABILITY_MISSING: "errors.ERR_JMAP_CAPABILITY_MISSING",
  ERR_JMAP_STATE_EXPIRED: "errors.ERR_JMAP_STATE_EXPIRED",
  ERR_CERT_UNTRUSTED: "errors.ERR_CERT_UNTRUSTED",
  ERR_DIRECTORY_EA_ACCOUNT: "errors.ERR_DIRECTORY_EA_ACCOUNT",
  ERR_DIRECTORY_EA_AUTH: "errors.ERR_DIRECTORY_EA_AUTH",
  ERR_DIRECTORY_EA_SERVICE: "errors.ERR_DIRECTORY_EA_SERVICE",
  ERR_INTERNAL: "errors.ERR_INTERNAL",
  ERR_MUSE_NOT_LOGGED_IN: "errors.ERR_MUSE_NOT_LOGGED_IN",
  ERR_MUSE_AUTH_EXPIRED: "errors.ERR_MUSE_AUTH_EXPIRED",
  ERR_MUSE_NOT_ENABLED: "errors.ERR_MUSE_NOT_ENABLED",
  ERR_MUSE_IDENTITY_CHANGED: "errors.ERR_MUSE_IDENTITY_CHANGED",
  ERR_MUSE_GATEWAY_TIMEOUT: "errors.ERR_MUSE_GATEWAY_TIMEOUT",
  ERR_MUSE_GATEWAY_FAILED: "errors.ERR_MUSE_GATEWAY_FAILED",
  ERR_MUSE_UNSUPPORTED: "errors.ERR_MUSE_UNSUPPORTED",
  ERR_MUSE_CANCELLED: "errors.ERR_MUSE_CANCELLED",
  ERR_WB_AUTH_REQUIRED: "errors.ERR_WB_AUTH_REQUIRED",
  ERR_WB_AUTH_TIMEOUT: "errors.ERR_WB_AUTH_TIMEOUT",
  ERR_WB_NOT_BOUND: "errors.ERR_WB_NOT_BOUND",
  ERR_WB_SUSPENDED: "errors.ERR_WB_SUSPENDED",
  ERR_WB_QUOTA_EXCEEDED: "errors.ERR_WB_QUOTA_EXCEEDED",
  ERR_WB_RATE_LIMITED: "errors.ERR_WB_RATE_LIMITED",
  ERR_WB_ATTACHMENT_TOO_LARGE: "errors.ERR_WB_ATTACHMENT_TOO_LARGE",
  ERR_WB_GATEWAY_FAILED: "errors.ERR_WB_GATEWAY_FAILED",
  ERR_WB_CANCELLED: "errors.ERR_WB_CANCELLED",
  ERR_MCP_DISABLED: "errors.ERR_MCP_DISABLED",
  ERR_MCP_PAUSED: "errors.ERR_MCP_PAUSED",
  ERR_MCP_UNAUTHORIZED: "errors.ERR_MCP_UNAUTHORIZED",
  ERR_MCP_FORBIDDEN: "errors.ERR_MCP_FORBIDDEN",
  ERR_MCP_PROFILE_LOCKED: "errors.ERR_MCP_PROFILE_LOCKED",
  ERR_MCP_PROFILE_INACTIVE: "errors.ERR_MCP_PROFILE_INACTIVE",
  ERR_MCP_SENSITIVE_BLOCKED: "errors.ERR_MCP_SENSITIVE_BLOCKED",
  ERR_MCP_RATE_LIMITED: "errors.ERR_MCP_RATE_LIMITED",
  ERR_MCP_PORT_IN_USE: "errors.ERR_MCP_PORT_IN_USE",
  ERR_MCP_APPROVAL_EXPIRED: "errors.ERR_MCP_APPROVAL_EXPIRED",
  ERR_MCP_ATTACHMENT_BLOCKED: "errors.ERR_MCP_ATTACHMENT_BLOCKED",
};

const UNTAGGED_EN_MAP: Record<string, string> = {
  "模型未返回邮件摘要，请重试":
    "Model returned an empty summary — please retry",
  "请在 OmniMail 桌面应用中配置 AI 服务":
    "Configure AI services in the OmniMail desktop app",
  "请在 OmniMail 桌面应用中翻译邮件":
    "Please translate emails in the OmniMail desktop app",
  "翻译结果无效，请重试": "Invalid translation response — please retry",
};

export function parseBackendError(
  err: unknown,
  lang: LanguageCode = getCurrentLanguage(),
): ParsedBackendError {
  const fallback = translateWithLang(lang, "errors.unknownServiceError");
  const raw =
    err instanceof Error
      ? err.message
      : typeof err === "string"
        ? err
        : fallback;
  const trimmed = raw.trim();
  if (!trimmed) return { code: "", message: fallback };

  const match = /^(?:\[(ERR_[A-Z0-9_]+)\]|(ERR_[A-Z0-9_]+):)\s*(.*)$/.exec(
    trimmed,
  );
  if (match) {
    const code = match[1] ?? match[2] ?? "";
    const detail = match[3]?.trim() ?? "";
    const mappedKey = ERROR_CODE_KEYS[code];
    // 敏感邮件软/硬拦截保留后端本地命中原因，避免被泛化错误文案覆盖。
    if (
      (code === "ERR_AI_SENSITIVE_SOFT_BLOCKED" ||
        code === "ERR_AI_SENSITIVE_BLOCKED") &&
      detail
    ) {
      return { code, message: localizeSensitiveReason(detail, lang) };
    }
    if (mappedKey && (lang === "en-US" || !detail)) {
      const baseMsg = translateWithLang(lang, mappedKey);
      const stageMatch = /^\[([a-z0-9_]+)\]/i.exec(detail);
      const hrMatch = /\b0x[0-9A-Fa-f]{8}\b/.exec(detail);
      const httpMatch = /\bHTTP\s+(\d{3})\b/i.exec(detail);
      const extras: string[] = [];
      if (hrMatch) extras.push(`HRESULT ${hrMatch[0]}`);
      if (httpMatch) extras.push(`HTTP ${httpMatch[1]}`);
      const stagePrefix = stageMatch ? `[${stageMatch[1]}] ` : "";
      const suffix = extras.length > 0 ? ` (${extras.join(", ")})` : "";
      return {
        code,
        message: `${stagePrefix}${baseMsg}${suffix}`,
      };
    }
    return { code, message: detail || trimmed };
  }

  if (lang === "en-US" && UNTAGGED_EN_MAP[trimmed]) {
    return { code: "", message: UNTAGGED_EN_MAP[trimmed] };
  }
  return { code: "", message: trimmed };
}
