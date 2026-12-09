import type { SaveOtpConfigRequest } from "../../bindings/omnimail/services/models";
import type { AppSettings as BackendSettings } from "../../bindings/omnimail/internal/config/models";
import * as OtpService from "../../bindings/omnimail/services/otpservice";
import type { MailOtp } from "../types/mail";
import {
  parseNotificationMailIntent,
  type NotificationMailIntent,
} from "../state/notificationMailIntent";
import type { OtpSettings } from "../types/settings";

function otpSettings(raw: BackendSettings): OtpSettings {
  return {
    otpExtractEnabled: raw.otpExtractEnabled,
    otpEngine: raw.otpEngine === "local" ? "local" : "clairic",
    otpCloudflareAccountId: raw.otpCloudflareAccountId,
    otpCloudflareEndpoint: raw.otpCloudflareEndpoint,
    otpCloudflareTokenMasked: raw.otpCloudflareTokenMasked,
    otpShowCodeInSystemToast: raw.otpShowCodeInSystemToast,
    otpAutoCopyToClipboard: raw.otpAutoCopyToClipboard,
    otpMarkReadOnCopy: raw.otpMarkReadOnCopy,
  };
}

export const otpApi = {
  save: async (request: SaveOtpConfigRequest) =>
    otpSettings(await OtpService.SaveOtpConfig(request)),
  clear: async () => otpSettings(await OtpService.ClearOtpToken()),
  test: OtpService.TestOtpConnection,
  copy: OtpService.CopyOtpCode,
};

export type MailOtpDetected = NotificationMailIntent & {
  otp: MailOtp;
  autoCopied: boolean;
};

export function parseMailOtp(raw: unknown): MailOtp | undefined {
  if (!raw || typeof raw !== "object") return;
  const o = raw as Partial<MailOtp>;
  if (
    typeof o.code !== "string" ||
    !/^(?:[a-z]{1,2}-\d{4,8}|[a-z0-9]{4,8})$/i.test(o.code) ||
    !/\d/.test(o.code) ||
    typeof o.issuer !== "string" ||
    typeof o.confidence !== "number" ||
    !Number.isFinite(o.confidence) ||
    o.confidence < 0 ||
    o.confidence > 1 ||
    (o.source !== "local" && o.source !== "clairic") ||
    !Number.isSafeInteger(o.expiresAtUnixMs) ||
    !Number.isSafeInteger(o.extractedAtMs)
  )
    return;
  return o as MailOtp;
}

export function parseMailOtpEvent(raw: unknown): MailOtpDetected | undefined {
  if (!raw || typeof raw !== "object") return;
  const data = raw as Partial<MailOtpDetected>;
  const target = parseNotificationMailIntent(raw);
  const otp = parseMailOtp(data.otp);
  if (target && otp)
    return { ...target, otp, autoCopied: data.autoCopied === true };
}
