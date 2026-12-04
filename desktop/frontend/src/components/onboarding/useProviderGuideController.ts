import { useState } from "react";
import { findProviderCatalogItem } from "../../data/providers";
import { localizeProviderPreset, useI18n } from "../../i18n";
import {
  accountApi,
  type ConnectionTestReport,
} from "../../services/backendClient";
import { useApp } from "../../state/AppContext";
import {
  inheritedProxy,
  validProxyDraft,
  type AccountProxy,
} from "../../services/accountProxyApi";
import type { ProviderGuideDraftSnapshot } from "../../state/useAccountConnectStore";
import type { ProviderId } from "../../types/account";
import { resolveConciseProviderLabel } from "../../utils/accountDisplay";
import type { AsyncActionStatus } from "../common/AsyncActionButton";
import type { JmapConnection } from "../common/jmap/jmapConnection";
import { resolveAccountName } from "./ProviderConnectShell";
import {
  buildProviderConnectRequest,
  isProviderGuideFormReady,
} from "./providerConnectEndpoints";

export function useProviderGuideController(
  provider: ProviderId,
  restoreTaskId?: string,
  initialProxy?: AccountProxy,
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
  const [proxy, setProxy] = useState(
    () => initialProxy ?? restoredDraft?.proxy ?? inheritedProxy,
  );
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
  const formReady = isProviderGuideFormReady(
    isJmap,
    email,
    secret,
    imapHost,
    smtpHost,
    jmap,
  );

  const bindField =
    <T>(setter: (v: T) => void) =>
    (v: T) => {
      setter(v);
      if (status === "error") setStatus("idle");
    };

  const autoResolveEmail = async (val: string) => {
    if (isJmap || !val.includes("@") || !validProxyDraft(proxy)) return;
    const p = await accountApi
      .resolveProviderByEmail(val, proxy)
      .catch(() => null);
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
    if (!formReady || !validProxyDraft(proxy)) return;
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
      proxy,
      imapHost: imapHost.trim(),
      imapPort,
      smtpHost: smtpHost.trim(),
      smtpPort,
      jmap: isJmap ? jmap : undefined,
    };
    connectStore.startCredentialConnect({
      replaceTaskId: restoreTaskId,
      draft,
      req: buildProviderConnectRequest(draft, resolvedName, meta.authMode),
      accountName: resolvedName,
    });
    setSecret("");
    workspace.setOverlay({ type: "none" });
    if (workspace.screen === "onboarding") {
      workspace.setScreen("mail");
    }
  };

  return {
    proxy,
    setProxy,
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
