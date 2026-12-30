import { OmniEngine } from "../../ai/omni/OmniSetup";
import { useEffect } from "react";
import { CodexQuota } from "../../ai/codex/CodexQuota";
import { Button } from "../../ui/button";
import { SwitchRow } from "../SwitchRow";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import {
  getSelectedEngineModel,
  resolvePreferredCliEngine,
} from "../../../state/agentTurnMerge";
import { LocalAgentEngineRow } from "./LocalAgentEngineRow";

export function LocalAgentEnginesCard() {
  const { workspace, agentStore } = useApp();
  const { t } = useI18n();
  const { started, refreshProbe } = agentStore;
  useEffect(() => {
    if (started) return;
    let cancelled = false;
    void Promise.resolve().then(() => {
      if (!cancelled) return refreshProbe();
    });
    return () => {
      cancelled = true;
    };
  }, [started, refreshProbe]);
  const credMode = workspace.settings.agentCredentialMode || "reuse_local";
  const defaultCli = resolvePreferredCliEngine(
    workspace.settings,
    agentStore.engines,
  );
  const kb = agentStore.kbScan;
  const hasKb = Boolean(kb.dir.trim());

  return (
    <>
      <OmniEngine />
      <section
        className="settings-card"
        aria-labelledby="local-agent-engines-title"
      >
        <div className="settings-row settings-section-head">
          <h3 id="local-agent-engines-title" className="settings-section-title">
            {t("agentCopilot.settingsCardTitle")}
          </h3>
          <Button
            variant="secondary"
            size="sm"
            disabled={agentStore.probing}
            onClick={() => void agentStore.refreshProbe()}
          >
            <span>{t("agentCopilot.guideReprobeBtn")}</span>
          </Button>
        </div>

        <div className="settings-field">
          <div className="settings-field-title">
            {t("agentCopilot.settingsCredLabel")}
          </div>
          <div
            className="agent-cred-radio-grid"
            role="radiogroup"
            aria-label={t("agentCopilot.settingsCredLabel")}
          >
            {(["reuse_local", "isolated"] as const).map((mode) => {
              const checked = credMode === mode;
              return (
                <Button
                  variant="plain"
                  key={mode}
                  role="radio"
                  aria-checked={checked}
                  className="agent-cred-radio-card"
                  onClick={() => void agentStore.setCredentialMode(mode)}
                >
                  <div className="row" style={{ gap: 7 }}>
                    <span className="agent-radio-dot" aria-hidden="true" />
                    <strong style={{ fontSize: 12 }}>
                      {t(
                        mode === "reuse_local"
                          ? "agentCopilot.settingsCredReuseTitle"
                          : "agentCopilot.settingsCredIsolatedTitle",
                      )}
                    </strong>
                  </div>
                  <span
                    className="text-xs text-muted"
                    style={{ paddingLeft: 20 }}
                  >
                    {t(
                      mode === "reuse_local"
                        ? "agentCopilot.settingsCredReuseDesc"
                        : "agentCopilot.settingsCredIsolatedDesc",
                    )}
                  </span>
                </Button>
              );
            })}
          </div>
        </div>

        <SwitchRow
          heading={t("omni.advancedPermissions")}
          desc={t("omni.advancedPermissionsDesc")}
          checked={Boolean(workspace.settings.omniAdvancedPermissions)}
          disabled={agentStore.maintaining}
          onChange={(enabled) =>
            void agentStore.setOmniAdvancedPermissions(enabled)
          }
        />

        <div style={{ display: "flex", flexDirection: "column", gap: 7 }}>
          {agentStore.engines.map((eng) =>
            eng.id === "omni" ? null : (
              <LocalAgentEngineRow
                key={eng.id}
                engine={eng}
                isDefault={defaultCli === eng.id}
                selectedModel={getSelectedEngineModel(
                  workspace.settings,
                  eng.id,
                )}
                loggingIn={agentStore.loggingInEngine === eng.id}
                loginAuthUrl={
                  agentStore.loggingInEngine === eng.id
                    ? agentStore.loginAuthUrl
                    : ""
                }
                wbAuthMode={
                  workspace.settings.agentCodebuddyAuthMode ?? "internal"
                }
                wbEndpoint={workspace.settings.agentCodebuddyEndpoint ?? ""}
                onChangeWbAuth={
                  eng.id === "codebuddy"
                    ? agentStore.setCodebuddyAuthConfig
                    : undefined
                }
                onSelectModel={(m) =>
                  eng.id !== "omni" && void agentStore.setEngineModel(eng.id, m)
                }
                onStartLogin={() =>
                  eng.id !== "omni" && void agentStore.startLogin(eng.id)
                }
                onCancelLogin={() =>
                  eng.id !== "omni" && void agentStore.cancelLogin(eng.id)
                }
                onSetDefault={() => void agentStore.setDefaultCliEngine(eng.id)}
              />
            ),
          )}
        </div>

        {agentStore.engines.some(
          (eng) =>
            eng.id === "codex" &&
            eng.authenticated &&
            eng.authMode !== "api_key" &&
            eng.authMode !== "api_gateway",
        ) && (
          <CodexQuota
            key={
              workspace.activeProfileId + workspace.settings.agentCredentialMode
            }
          />
        )}
      </section>
      <section className="settings-card agent-kb-settings-box">
        <div className="row-between settings-section-head">
          <h3 className="settings-section-title">
            {t("agentCopilot.settingsKbTitle")}
          </h3>
          {hasKb && (
            <span className="text-xs text-muted">
              {t("agentCopilot.kbCountMeta", { count: kb.docCount })}
            </span>
          )}
        </div>
        <div className="row-between" style={{ gap: 8 }}>
          <span className="text-xs truncate" title={kb.dir}>
            {hasKb ? kb.dir : t("agentCopilot.settingsKbEmpty")}
          </span>
          <div className="row" style={{ gap: 6, flexShrink: 0 }}>
            <Button
              variant="secondary"
              size="sm"
              onClick={() => void agentStore.pickKnowledgeDir()}
            >
              {t("agentCopilot.settingsKbPickBtn")}
            </Button>
            {hasKb && (
              <Button
                variant="ghost"
                size="sm"
                onClick={() => void agentStore.clearKnowledgeDir()}
              >
                {t("agentCopilot.settingsKbClearBtn")}
              </Button>
            )}
          </div>
        </div>
        <div className="text-xs text-muted">
          {t("agentCopilot.settingsKbSafetyNote")}
        </div>
      </section>
    </>
  );
}
