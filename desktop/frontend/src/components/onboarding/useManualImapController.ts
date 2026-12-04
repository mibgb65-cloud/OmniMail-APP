import { useState } from "react";
import { useI18n } from "../../i18n";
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
import type { ManualImapDraftSnapshot } from "../../state/useAccountConnectStore";
import type { ProviderId } from "../../types/account";
import { resolveConciseProviderLabel } from "../../utils/accountDisplay";
import type { AsyncActionStatus } from "../common/AsyncActionButton";
import type { ManualImapFormState } from "./ManualImapFields";
import { resolveAccountName } from "./ProviderConnectShell";

const DEFAULT_MANUAL_FORM: ManualImapFormState = {
  displayName: "",
  email: "",
  password: "",
  imapHost: "",
  imapPort: "993",
  smtpHost: "",
  smtpPort: "465",
  security: "SSL/TLS",
};

export function useManualImapController(
  restoreTaskId?: string,
  initialProxy?: AccountProxy,
) {
  const { workspace, connectStore } = useApp();
  const { lang } = useI18n();

  const restored = restoreTaskId
    ? connectStore.getTask(restoreTaskId)
    : undefined;
  const restoredDraft =
    restored?.draft?.kind === "manual-imap" ? restored.draft : undefined;

  const [form, setForm] = useState<ManualImapFormState>(() =>
    restoredDraft ? { ...restoredDraft.form } : DEFAULT_MANUAL_FORM,
  );
  const [proxy, setProxy] = useState(
    () => initialProxy ?? restoredDraft?.proxy ?? inheritedProxy,
  );
  const [detectedProvider, setDetectedProvider] = useState<ProviderId>(
    () => restoredDraft?.detectedProvider ?? "imap",
  );
  const [detectedMx, setDetectedMx] = useState<[string, string] | null>(
    () => restoredDraft?.detectedMx ?? null,
  );
  const [userEditedName, setUserEditedName] = useState(
    () => restoredDraft?.userEditedName ?? false,
  );
  const [pinCert, setPinCert] = useState(() => restoredDraft?.pinCert ?? false);
  const [detectedCert] = useState(() => restoredDraft?.detectedCert ?? "");
  const [status, setStatus] = useState<AsyncActionStatus>(() =>
    restoredDraft ? "error" : "idle",
  );
  const [stepLabel, setStepLabel] = useState("");
  const [report] = useState<ConnectionTestReport | null>(() =>
    restoredDraft ? (restored?.report ?? null) : null,
  );

  const autoPrefill = async (val: string) => {
    if (!val.includes("@") || !validProxyDraft(proxy)) return;
    const p = await accountApi
      .resolveProviderByEmail(val, proxy)
      .catch(() => null);
    if (!p) return;
    if (p.protocol === "jmap") {
      // 用户主动选择 IMAP 时，不将域名识别到的 JMAP 预设带入提交请求。
      setDetectedProvider("imap");
      setDetectedMx(null);
      return;
    }
    const matchedId = (p.id || "imap") as ProviderId;
    const concise = resolveConciseProviderLabel(matchedId, val, lang);
    setDetectedProvider(matchedId);
    setDetectedMx(
      p.detectedVia && matchedId !== "imap" ? [p.detectedVia, concise] : null,
    );
    setForm((prev) => ({
      ...prev,
      displayName:
        !userEditedName && !prev.displayName.trim() && matchedId !== "imap"
          ? concise
          : prev.displayName,
      imapHost: p.defaultImapHost || prev.imapHost,
      smtpHost: p.defaultSmtpHost || prev.smtpHost,
      imapPort: String(p.defaultImapPort || 993),
      smtpPort: String(p.defaultSmtpPort || 465),
    }));
  };

  const handleSave = () => {
    if (!validProxyDraft(proxy)) return;
    const email = form.email.trim();
    const name = resolveAccountName(
      form.displayName,
      detectedProvider,
      email,
      lang,
    );
    const imapPort = Number(form.imapPort) || 993;
    const smtpPort = Number(form.smtpPort) || 465;
    const draft: ManualImapDraftSnapshot = {
      kind: "manual-imap",
      form: { ...form, email },
      detectedProvider,
      detectedMx,
      userEditedName,
      pinCert,
      detectedCert,
      proxy,
    };
    const req = {
      proxy,
      name,
      shortTag: name.slice(0, 10),
      email,
      provider: detectedProvider,
      authMode: detectedProvider === "imap" ? "imap" : "app-password",
      secret: form.password,
      senderName: email.split("@")[0],
      imapHost: form.imapHost.trim(),
      imapPort,
      imapSecurity: form.security,
      smtpHost: form.smtpHost.trim(),
      smtpPort,
      smtpSecurity: smtpPort === 587 ? "STARTTLS" : form.security,
      certFingerprint: pinCert && detectedCert ? detectedCert : undefined,
    };
    connectStore.startCredentialConnect({
      replaceTaskId: restoreTaskId,
      draft,
      req,
      accountName: name,
    });
    setForm((p) => ({ ...p, password: "" }));
    workspace.setOverlay({ type: "none" });
    if (workspace.screen === "onboarding") {
      workspace.setScreen("mail");
    }
  };

  return {
    proxy,
    setProxy,
    form,
    setForm,
    detectedProvider,
    detectedMx,
    setUserEditedName,
    pinCert,
    setPinCert,
    detectedCert,
    status,
    setStatus,
    stepLabel,
    setStepLabel,
    report,
    autoPrefill,
    handleSave,
  };
}
