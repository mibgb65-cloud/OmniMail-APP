import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { Button } from "../../ui/button";
import { QuickAccounts } from "./QuickAccounts";
import { SettingDescription } from "../SettingDescription";
import type { McpSettingsSection } from "../settingsTopics";
import { PluginResult } from "./PluginResult";
import { QuickScopes } from "./QuickScopes";
import { QuickConnectHelp } from "./QuickConnectHelp";
import { useQuickConnect } from "./useQuickConnect";
import "./quick-connect.css";
export function QuickConnect({
  onNavigate,
}: {
  onNavigate: (id: McpSettingsSection) => void;
}) {
  const { t } = useI18n();
  const { mcpStore } = useApp();
  const { status } = mcpStore;
  const {
    target,
    setTarget,
    input,
    groups,
    onAll,
    setIds,
    onScope,
    setAllowOtp,
    restoreDefaults,
    missing,
    busy,
    error,
    setError,
    pending,
    result,
    accounts,
    clients,
    selected,
    unavailable,
    install,
    reset,
    locked,
    action,
  } = useQuickConnect();
  return (
    <>
      <section className="settings-card quick-connect">
        <h3 className="settings-section-title">
          {t("settings.mcpTargetHeading")}
        </h3>
        {result ? (
          <PluginResult result={result} onDone={reset} />
        ) : (
          <>
            <div className="settings-row">
              <SettingDescription heading={t("mcp.clientLabel")} />
              <div
                className="settings-choice"
                role="group"
                aria-label={t("mcp.clientLabel")}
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
            <QuickAccounts
              accounts={accounts}
              selected={selected}
              allAccounts={input.allAccounts}
              locked={locked}
              onSelect={setIds}
              onAll={onAll}
            />
            <QuickScopes
              groups={groups}
              input={input}
              onScope={onScope}
              onOtp={setAllowOtp}
              onRestore={restoreDefaults}
              locked={locked}
            />
            <div className="settings-row">
              <span className="text-xs text-muted">
                {status.paused
                  ? t("codexUi.paused")
                  : unavailable
                    ? t("mcp.serviceUnavailable")
                    : missing
                      ? t(missing)
                      : input.sendPolicy === "approval"
                        ? t("codexUi.approve")
                        : t("codexUi.secure")}
              </span>
              <div className="settings-actions">
                {unavailable && (
                  <Button
                    variant="secondary"
                    size="sm"
                    onClick={() => onNavigate("service")}
                  >
                    {t("mcp.manageService")}
                  </Button>
                )}
                {pending && !busy && (
                  <Button
                    variant="secondary"
                    size="sm"
                    onClick={() => {
                      mcpStore.setKeyModalMode({
                        open: true,
                        created: pending,
                      });
                      reset();
                    }}
                  >
                    {t("codexUi.manual")}
                  </Button>
                )}
                {!unavailable && (
                  <Button
                    size="sm"
                    disabled={!!missing || busy}
                    onClick={() => void install()}
                  >
                    {busy
                      ? t("codexUi.installing")
                      : !status.enabled
                        ? t("codexUi.enable")
                        : pending && target === pending.client.preset
                          ? t("codexUi.retry")
                          : action}
                  </Button>
                )}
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
      {!result && (
        <QuickConnectHelp onNavigate={unavailable ? undefined : onNavigate} />
      )}
    </>
  );
}
