import { useState } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { mcpApi, parseBackendError } from "../../../services/backendClient";
import { isWailsDesktop } from "../../../state/storageHelpers";
import type { McpCreateKeyResult, McpScope } from "../../../types/mcp";
import { QuickScopes } from "./QuickScopes";
import { CustomSelect } from "../../common/CustomSelect";
import { SettingDescription } from "../SettingDescription";
import { Button } from "../../ui/button";
import { isEligibleMcpAccount } from "./McpKeyAccountFields";
import {
  PluginResult,
  importPlugin,
  type PluginTarget,
  type ImportedPlugin,
} from "./PluginResult";
import "./quick-connect.css";

export function QuickConnect() {
  const { t } = useI18n();
  const { workspace, mcpStore } = useApp();
  const { status } = mcpStore;
  const [target, setTarget] = useState<PluginTarget>("codex");
  const [mailbox, setMailbox] = useState("");
  const [scopes, setScopes] = useState<McpScope[]>(["read_meta"]);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [pending, setPending] = useState<McpCreateKeyResult>();
  const [result, setResult] = useState<ImportedPlugin>();
  const accounts = workspace.accounts.filter(isEligibleMcpAccount);
  const clients = [
    ["codex", "Codex"],
    ["claude_code", "Claude Code"],
    ["generic", t("codexUi.generic")],
  ] as const;
  const selected = accounts.find((acc) => acc.id === mailbox);
  const title = clients.find(([id]) => id === target)![1];
  const install = async () => {
    if (!selected || busy) return;
    setError("");
    setBusy(true);
    try {
      if (!isWailsDesktop()) {
        setError(t("codexUi.demo"));
        return;
      }
      if (!status.enabled) {
        const enabled = await mcpStore.updateServerConfig(true, status.port);
        if (!enabled.ok) {
          setError(enabled.error.message);
          return;
        }
      }
      const key =
        pending ??
        (await mcpApi.createClientKey({
          name: title,
          preset: target,
          allowedAccountIds: [selected.id],
          allAccounts: false,
          transport: "mcp",
          scopes,
          sendPolicy: scopes.includes("send_mail") ? "approval" : "disabled",
          hourlySendLimit: 10,
          allowOtpPlaintext: false,
        }));
      setPending(key);
      const connected = await importPlugin(key, target);
      setResult(connected);
      setPending(undefined);
    } catch (err) {
      setError(parseBackendError(err).message);
    } finally {
      setBusy(false);
      void mcpStore.refreshAll();
    }
  };
  const reset = () => {
    setError("");
    setPending(undefined);
    setResult(undefined);
    setMailbox("");
    setScopes(["read_meta"]);
  };
  const locked = busy || !!pending;
  const action =
    target === "codex"
      ? t("codexUi.codexInstall")
      : target === "claude_code"
        ? t("codexUi.claudeInstall")
        : t("codexUi.setup");
  return (
    <section className="settings-card quick-connect">
      <strong className="settings-section-title">{t("codexUi.fast")}</strong>
      {result ? (
        <PluginResult result={result} onDone={reset} />
      ) : (
        <>
          <div className="settings-row">
            <SettingDescription heading={t("codexUi.select")} />
            <div
              className="settings-choice"
              role="group"
              aria-label={t("codexUi.select")}
            >
              {clients.map(([id, label]) => (
                <Button
                  key={id}
                  className="settings-choice-item"
                  variant="plain"
                  aria-pressed={id === target}
                  disabled={
                    busy ||
                    (!!pending &&
                      id !== "generic" &&
                      id !== pending.client.preset)
                  }
                  onClick={() => {
                    setTarget(id);
                    setError("");
                  }}
                >
                  {label}
                </Button>
              ))}
            </div>
          </div>
          <div className="settings-row">
            <SettingDescription heading={t("codexUi.scope")} />
            <CustomSelect
              ariaLabel={t("codexUi.scope")}
              value={mailbox}
              disabled={locked}
              onChange={setMailbox}
              options={[
                { value: "", label: t("codexUi.scope") },
                ...accounts.map((acc) => ({ value: acc.id, label: acc.email })),
              ]}
            />
          </div>
          <QuickScopes scopes={scopes} setScopes={setScopes} locked={locked} />
          <div className="settings-row">
            <span className="text-xs text-muted">
              {status.paused
                ? t("codexUi.paused")
                : !accounts.length
                  ? t("mcp.accountPickerEmpty")
                  : scopes.includes("send_mail")
                    ? t("codexUi.approve")
                    : t("codexUi.secure")}
            </span>
            <div className="settings-actions">
              {pending && !busy && (
                <Button
                  variant="secondary"
                  size="sm"
                  onClick={() => {
                    mcpStore.setKeyModalMode({ open: true, created: pending });
                    reset();
                  }}
                >
                  {t("codexUi.manual")}
                </Button>
              )}
              <Button
                size="sm"
                disabled={
                  !selected || busy || status.paused || status.profileLocked
                }
                onClick={() => void install()}
              >
                {busy
                  ? t("codexUi.installing")
                  : !status.enabled
                    ? t("codexUi.enable")
                    : action}
              </Button>
            </div>
          </div>
          {error && (
            <div role="alert" className="quick-error">
              {error}
            </div>
          )}
        </>
      )}
    </section>
  );
}
