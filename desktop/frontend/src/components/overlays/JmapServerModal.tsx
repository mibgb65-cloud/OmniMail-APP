import { useState } from "react";
import { useI18n } from "../../i18n";
import {
  accountApi,
  parseBackendError,
  type ConnectionTestReport,
} from "../../services/backendClient";
import { useApp } from "../../state/AppContext";
import type { EmailAccount } from "../../types/account";
import {
  AsyncActionButton,
  type AsyncActionStatus,
} from "../common/AsyncActionButton";
import { HandshakeSteps } from "../common/HandshakeSteps";
import { ModalShell } from "../common/ModalShell";
import { JmapConnectionFields } from "../common/jmap/JmapConnectionFields";
import {
  validJmapCredential,
  type JmapConnection,
} from "../common/jmap/jmapConnection";
import {
  needsProxyAction,
  ProxyProbeActions,
} from "../onboarding/ProxyProbeActions";
import "../settings/networkProxyCard.css";

export function JmapServerModal({ account }: { account: EmailAccount }) {
  const { workspace } = useApp();
  const { t } = useI18n();
  const [connection, setConnection] = useState<JmapConnection>({
    authMode: account.authMode === "basic" ? "basic" : "token",
    username: account.username ?? "",
    sessionUrl: account.jmapSessionUrl ?? "",
    certFingerprint: account.certFingerprint ?? "",
  });
  const [secret, setSecret] = useState("");
  const [status, setStatus] = useState<AsyncActionStatus>("idle");
  const [report, setReport] = useState<ConnectionTestReport | null>(null);
  const [error, setError] = useState("");
  const close = () =>
    workspace.setOverlay({
      type: "settings",
      tab: "accounts",
      accountId: account.id,
    });
  const sessionUrl = connection.sessionUrl.trim();
  const certFingerprint = connection.certFingerprint?.trim() ?? "";
  const username =
    connection.authMode === "basic" ? connection.username.trim() : "";
  const unchanged =
    sessionUrl === (account.jmapSessionUrl ?? "") &&
    certFingerprint === (account.certFingerprint ?? "") &&
    username === (account.username ?? "") &&
    connection.authMode === account.authMode;
  const canSubmit = validJmapCredential(connection, secret, unchanged);
  const clearReport = () => {
    setError("");
    setStatus("idle");
    setReport(null);
  };

  const save = async () => {
    if (!canSubmit || status === "loading") return;
    setStatus("loading");
    setReport(null);
    setError("");
    const params = {
      id: account.id,
      authMode: connection.authMode,
      jmapSessionUrl: sessionUrl,
      username,
      secret,
      certFingerprint,
    };
    try {
      const next = await accountApi.testConnection({
        ...params,
        protocol: "jmap",
        email: account.email,
        provider: account.provider,
        name: account.name,
        shortTag: account.shortTag,
        senderName: account.senderName,
        imapHost: "",
        imapPort: 0,
        imapSecurity: "",
        smtpHost: "",
        smtpPort: 0,
        smtpSecurity: "",
      });
      setReport(next);
      if (!next.ok) {
        setStatus("error");
        return;
      }
      const updated = await accountApi.updateAccount(params);
      workspace.updateAccount(account.id, updated);
      setSecret("");
      setStatus("success");
      close();
    } catch (err) {
      setError(parseBackendError(err).message);
      setStatus("error");
    }
  };

  return (
    <ModalShell
      heading={t("jmap.edit")}
      maxWidth={600}
      onClose={() => {
        if (status !== "loading") close();
      }}
      footer={
        <AsyncActionButton
          status={status}
          disabled={!canSubmit}
          idleLabel={t("overlays.serverTestSaveIdle")}
          loadingLabel={t("common.handshakeRunningIdle")}
          successLabel={t("overlays.serverTestSaveSuccess")}
          errorLabel={t("overlays.serverTestSaveError")}
          onClick={() => void save()}
        />
      }
    >
      <fieldset className="jmap-fieldset" disabled={status === "loading"}>
        <JmapConnectionFields
          value={connection}
          secret={secret}
          editing
          fastmail={account.provider === "fastmail"}
          onChange={(next) => {
            setConnection(next);
            clearReport();
          }}
          onSecretChange={(next) => {
            setSecret(next);
            clearReport();
          }}
        />
      </fieldset>
      {error && (
        <div role="alert" className="network-proxy-feedback" data-tone="error">
          {error}
        </div>
      )}
      <HandshakeSteps
        protocol="jmap"
        running={status === "loading"}
        report={report}
      />
      {status !== "loading" && needsProxyAction(report) && (
        <ProxyProbeActions
          onConfigure={() =>
            workspace.setOverlay({
              type: "settings",
              tab: "accounts",
              accountId: account.id,
              focusProxy: true,
            })
          }
        />
      )}
    </ModalShell>
  );
}
