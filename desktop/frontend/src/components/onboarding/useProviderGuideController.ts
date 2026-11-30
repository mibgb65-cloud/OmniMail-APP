import { useState } from "react";
import { findProviderCatalogItem } from "../../data/providers";
import { localizeProviderPreset, useI18n } from "../../i18n";
import {
  accountApi,
  type ConnectionTestReport,
} from "../../services/backendClient";
import { useApp } from "../../state/AppContext";
import type { ProviderGuideDraftSnapshot } from "../../state/useAccountConnectStore";
import type { ProviderId } from "../../types/account";
import { resolveConciseProviderLabel } from "../../utils/accountDisplay";
import type { AsyncActionStatus } from "../common/AsyncActionButton";
import {
  validJmapCredential,
  type JmapConnection,
} from "../common/jmap/jmapConnection";
import { resolveAccountName } from "./ProviderConnectShell";

export function useProviderGuideController(
  provider: ProviderId,
  restoreTaskId?: string,
) {
  const { workspace, connectStore } = useApp();
  const { lang } = useI18n();
  const rawMeta = findProviderCatalogItem(provider);
  const meta = localizeProviderPreset(rawMeta, lang);

  const restored = restoreTaskId
    ? connectStore.getTask(restoreTaskId)
    : undefined;
  const restoredDraft =
    restored?.draft?.kind === "provider-guide" ? restored.draft : undefined;

  const [email, setEmail] = useState(() => restoredDraft?.email ?? "");
  const [accountName, setAccountName] = useState(
    () => restoredDraft?.accountName ?? "",
  );
  const [userEditedName, setUserEditedName] = useState(
    () => restoredDraft?.userEditedName ?? false,
  );
  const [detectedMx, setDetectedMx] = useState<[string, string] | null>(
    () => restoredDraft?.detectedMx ?? null,
  );
  const [secret, setSecret] = useState(() => restoredDraft?.secret ?? "");
  const [jmap, setJmap] = useState<JmapConnection>(
    () =>
      restoredDraft?.jmap ?? {
        authMode: "token",
        sessionUrl: rawMeta.defaultJmapSessionUrl ?? "",
        username: "",
      },
  );
  const [imapHost, setImapHost] = useState(
    () => restoredDraft?.imapHost ?? rawMeta.defaultImapHost,
  );
  const [imapPort, setImapPort] = useState(
    () => restoredDraft?.imapPort ?? (rawMeta.defaultImapPort || 993),
  );
  const [smtpHost, setSmtpHost] = useState(
    () => restoredDraft?.smtpHost ?? rawMeta.defaultSmtpHost,
  );
  const [smtpPort, setSmtpPort] = useState(
    () => restoredDraft?.smtpPort ?? (rawMeta.defaultSmtpPort || 465),
  );
  const [status, setStatus] = useState<AsyncActionStatus>(() =>
    restoredDraft ? "error" : "idle",
  );
  const [stepLabel, setStepLabel] = useState("");
  const [report] = useState<ConnectionTestReport | null>(() =>
    restoredDraft ? (restored?.report ?? null) : null,
  );

  const isJmap = meta.protocol === "jmap";
  const formReady = isJmap
    ? /^[^\s@]+@[^\s@]+$/.test(email.trim()) &&
      validJmapCredential(jmap, secret)
    : email.trim().includes("@") &&
      secret.trim().length >= 4 &&
      Boolean(imapHost.trim() && smtpHost.trim());

  const bindField =
    <T>(setter: (v: T) => void) =>
    (v: T) => {
      setter(v);
      if (status === "error") setStatus("idle");
    };

  const autoResolveEmail = async (val: string) => {
    if (isJmap || !val.includes("@")) return;
    const p = await accountApi.resolveProviderByEmail(val).catch(() => null);
    if (!p?.defaultImapHost) return;
    setImapHost(p.defaultImapHost);
    setImapPort(p.defaultImapPort || 993);
    setSmtpHost(p.defaultSmtpHost);
    setSmtpPort(p.defaultSmtpPort || 465);
    if (p.detectedVia && p.id && p.id !== "imap") {
      const concise = resolveConciseProviderLabel(
        p.id as ProviderId,
        val,
        lang,
      );
      setDetectedMx([p.detectedVia, concise]);
      if (!userEditedName && !accountName.trim()) setAccountName(concise);
    } else {
      setDetectedMx(null);
    }
  };

  const handleTestAndConnect = () => {
    if (!formReady) return;
    const trimmedEmail = email.trim();
    const resolvedName = resolveAccountName(
      accountName,
      provider,
      trimmedEmail,
      lang,
    );
    const draft: ProviderGuideDraftSnapshot = {
      kind: "provider-guide",
      provider,
      email: trimmedEmail,
      accountName,
      userEditedName,
      detectedMx,
      secret,
      imapHost: imapHost.trim(),
      imapPort,
      smtpHost: smtpHost.trim(),
      smtpPort,
      jmap: isJmap ? jmap : undefined,
    };
    const req = {
      name: resolvedName,
      shortTag: resolvedName.slice(0, 10),
      email: trimmedEmail,
      provider,
      authMode: meta.authMode === "oauth" ? "app-password" : meta.authMode,
      secret,
      senderName: trimmedEmail.split("@")[0],
      imapHost: imapHost.trim(),
      imapPort,
      imapSecurity: imapPort === 143 ? "STARTTLS" : "SSL/TLS",
      smtpHost: smtpHost.trim(),
      smtpPort,
      smtpSecurity: smtpPort === 587 ? "STARTTLS" : "SSL/TLS",
      ...(isJmap
        ? {
            protocol: "jmap",
            jmapSessionUrl: jmap.sessionUrl.trim(),
            certFingerprint: jmap.certFingerprint?.trim(),
            authMode: jmap.authMode,
            username: jmap.authMode === "basic" ? jmap.username.trim() : "",
          }
        : {}),
    };
    connectStore.startCredentialConnect({
      replaceTaskId: restoreTaskId,
      draft,
      req,
      accountName: resolvedName,
    });
    setSecret("");
    workspace.setOverlay({ type: "none" });
    if (workspace.screen === "onboarding") {
      workspace.setScreen("mail");
    }
  };

  return {
    workspace,
    meta,
    email,
    accountName,
    detectedMx,
    secret,
    imapHost,
    imapPort,
    smtpHost,
    smtpPort,
    status,
    stepLabel,
    report,
    formReady,
    isJmap,
    jmap,
    setJmap,
    bindField,
    setEmail,
    setAccountName,
    setUserEditedName,
    setSecret,
    setImapHost,
    setImapPort,
    setSmtpHost,
    setSmtpPort,
    setStepLabel,
    autoResolveEmail,
    handleTestAndConnect,
  };
}
