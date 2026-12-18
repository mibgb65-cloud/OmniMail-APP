import { useEffect } from "react";
import { CodexQuota } from "../../ai/codex/CodexQuota";
import { Button } from "../../ui/button";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import {
  getSelectedEngineModel,
  resolvePreferredCliEngine,
} from "../../../state/agentTurnMerge";
import { Icon } from "../../common/Icon";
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
    <section
      className="settings-card"
      aria-labelledby="local-agent-engines-title"
    >
      <div className="settings-row">
        <div className="row" style={{ gap: 8 }}>
          <strong id="local-agent-engines-title" style={{ fontSize: 14 }}>
            {t("agentCopilot.settingsCardTitle")}
          </strong>
        </div>
        <Button
          variant="secondary"
          size="sm"
          disabled={agentStore.probing}
          onClick={() => void agentStore.refreshProbe()}
        >
          <Icon name="refresh" size={12} />
          <span>{t("agentCopilot.guideReprobeBtn")}</span>
        </Button>
      </div>

      <div style={{ display: "flex", flexDirection: "column", gap: 6 }}>
        <div className="text-xs text-muted">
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

      <div style={{ display: "flex", flexDirection: "column", gap: 7 }}>
        {agentStore.engines.map((eng) => (
          <LocalAgentEngineRow
            key={eng.id}
            engine={eng}
            isDefault={defaultCli === eng.id}
            selectedModel={getSelectedEngineModel(workspace.settings, eng.id)}
            loggingIn={agentStore.loggingInEngine === eng.id}
            loginAuthUrl={
              agentStore.loggingInEngine === eng.id
                ? agentStore.loginAuthUrl
                : ""
            }
            wbAuthMode={workspace.settings.agentCodebuddyAuthMode ?? "internal"}
            wbEndpoint={workspace.settings.agentCodebuddyEndpoint ?? ""}
            onChangeWbAuth={
              eng.id === "codebuddy"
                ? agentStore.setCodebuddyAuthConfig
                : undefined
            }
            onSelectModel={(m) => void agentStore.setEngineModel(eng.id, m)}
            onStartLogin={() => void agentStore.startLogin(eng.id)}
            onCancelLogin={() => void agentStore.cancelLogin(eng.id)}
            onSetDefault={() => void agentStore.setDefaultCliEngine(eng.id)}
          />
        ))}
      </div>

      {agentStore.engines.some(
        (eng) => eng.id === "codex" && eng.authenticated,
      ) && (
        <CodexQuota
          key={
            workspace.activeProfileId + workspace.settings.agentCredentialMode
          }
        />
      )}
      <div className="agent-kb-settings-box">
        <div className="row-between" style={{ gap: 8 }}>
          <strong style={{ fontSize: 12 }}>
            {t("agentCopilot.settingsKbTitle")}
          </strong>
          {hasKb && (
            <span className="text-xs text-muted">
              {t("agentCopilot.kbCountMeta", { count: kb.docCount })}
            </span>
          )}
        </div>
        <div className="row-between" style={{ gap: 8 }}>
          <code className="text-xs truncate">
            {hasKb ? kb.dir : t("agentCopilot.settingsKbEmpty")}
          </code>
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
        <div className="text-xs" style={{ color: "var(--brand-ai)" }}>
          {t("agentCopilot.settingsKbSafetyNote")}
        </div>
      </div>
    </section>
  );
}
