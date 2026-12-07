import {
  validJmapCredential,
  type JmapConnection,
} from "../common/jmap/jmapConnection";
import type { ProviderGuideDraftSnapshot } from "../../state/accountConnectTasks";
import type { AuthMode } from "../../types/account";

export function isProviderGuideFormReady(
  isJmap: boolean,
  email: string,
  secret: string,
  imapHost: string,
  smtpHost: string,
  jmap: JmapConnection,
): boolean {
  return isJmap
    ? /^[^\s@]+@[^\s@]+$/.test(email.trim()) &&
        validJmapCredential(jmap, secret)
    : email.trim().includes("@") &&
        secret.trim().length >= 4 &&
        Boolean(imapHost.trim() && smtpHost.trim());
}

export function providerConnectEndpoints(draft: ProviderGuideDraftSnapshot) {
  const { jmap, imapHost, imapPort, smtpHost, smtpPort } = draft;
  return {
    imapHost,
    imapPort,
    imapSecurity: imapPort === 143 ? "STARTTLS" : "SSL/TLS",
    smtpHost,
    smtpPort,
    smtpSecurity: smtpPort === 587 ? "STARTTLS" : "SSL/TLS",
    ...(jmap
      ? {
          protocol: "jmap",
          jmapSessionUrl: jmap.sessionUrl.trim(),
          certFingerprint: jmap.certFingerprint?.trim(),
          authMode: jmap.authMode,
          username: jmap.authMode === "basic" ? jmap.username.trim() : "",
        }
      : {}),
  };
}

export function buildProviderConnectRequest(
  draft: ProviderGuideDraftSnapshot,
  resolvedName: string,
  metaAuthMode: AuthMode,
) {
  return {
    proxy: draft.proxy,
    name: resolvedName,
    shortTag: resolvedName.slice(0, 10),
    email: draft.email,
    provider: draft.provider,
    authMode: metaAuthMode === "oauth" ? "app-password" : metaAuthMode,
    secret: draft.secret,
    senderName: draft.email.split("@")[0],
    ...providerConnectEndpoints(draft),
  };
}
