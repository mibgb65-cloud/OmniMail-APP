import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { Icon } from "../../common/Icon";

export function LocalAgentEnginesCard() {
  const { workspace, agentStore } = useApp();
  const { t } = useI18n();
  const credMode = workspace.settings.agentCredentialMode || "reuse_local";
  const activeEngine = workspace.settings.agentActiveEngine || "omni";
  const kb = agentStore.kbScan;
  const hasKb = Boolean(kb.dir.trim());

  return (
    <section
      className="settings-card"
      aria-labelledby="local-agent-engines-title"
    >
      <div className="row" style={{ justifyContent: "space-between", gap: 8 }}>
        <div className="row" style={{ gap: 8 }}>
          <strong id="local-agent-engines-title" style={{ fontSize: 14 }}>
            {t("agentCopilot.settingsCardTitle")}
          </strong>
          <span className="pill pill-ai">
            {t("agentCopilot.settingsCardBadge")}
          </span>
        </div>
        <button
          type="button"
          className="btn btn-secondary btn-sm"
          disabled={agentStore.probing}
          onClick={() => void agentStore.refreshProbe()}
        >
          <Icon name="refresh" size={12} />
          <span>{t("agentCopilot.guideReprobeBtn")}</span>
        </button>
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
              <button
                key={mode}
                type="button"
                role="radio"
                aria-checked={checked}
                className="agent-cred-radio-card"
                onClick={() => void agentStore.setCredentialMode(mode)}
              >
                <strong style={{ fontSize: 12 }}>
                  {t(
                    mode === "reuse_local"
                      ? "agentCopilot.settingsCredReuseTitle"
                      : "agentCopilot.settingsCredIsolatedTitle",
                  )}
                </strong>
                <span className="text-xs text-muted">
                  {t(
                    mode === "reuse_local"
                      ? "agentCopilot.settingsCredReuseDesc"
                      : "agentCopilot.settingsCredIsolatedDesc",
                  )}
                </span>
              </button>
            );
          })}
        </div>
      </div>

      <div style={{ display: "flex", flexDirection: "column", gap: 6 }}>
        {agentStore.engines.map((eng) => {
          const isDefault = activeEngine === eng.id;
          const badgeKey = !eng.installed
            ? "agentCopilot.settingsNotInstalledBadge"
            : eng.authenticated
              ? "agentCopilot.settingsReadyBadge"
              : "agentCopilot.settingsLoginRequiredBadge";
          return (
            <div
              key={eng.id}
              className="agent-trace-row"
              style={{ padding: "8px 10px" }}
            >
              <div style={{ minWidth: 0, flex: 1 }}>
                <div className="row" style={{ gap: 6, flexWrap: "wrap" }}>
                  <strong style={{ fontSize: 12 }}>{eng.name}</strong>
                  <span className="pill pill-neutral">{eng.protocolLabel}</span>
                  {eng.version && (
                    <span className="text-xs text-muted">{eng.version}</span>
                  )}
                  <span
                    className={`pill ${eng.authenticated ? "pill-ai" : "pill-neutral"}`}
                  >
                    {t(badgeKey)}
                  </span>
                </div>
                {eng.statusSummary && (
                  <div className="text-xs text-muted truncate">
                    {eng.statusSummary}
                  </div>
                )}
              </div>
              <div className="row" style={{ gap: 6, flexShrink: 0 }}>
                {eng.installed && !eng.authenticated && (
                  <button
                    type="button"
                    className="btn btn-secondary btn-sm"
                    disabled={agentStore.loggingInEngine === eng.id}
                    onClick={() => void agentStore.startLogin(eng.id)}
                  >
                    {t("agentCopilot.guideLoginBtn")}
                  </button>
                )}
                {isDefault ? (
                  <span className="pill pill-ai">
                    {t("agentCopilot.settingsEngineActiveBadge")}
                  </span>
                ) : (
                  <button
                    type="button"
                    className="btn btn-secondary btn-sm"
                    onClick={() => void agentStore.setActiveEngine(eng.id)}
                  >
                    {t("agentCopilot.settingsSetDefaultBtn")}
                  </button>
                )}
              </div>
            </div>
          );
        })}
      </div>

      <div className="ai-card" style={{ gap: 6 }}>
        <div className="ai-card-head">
          <span>{t("agentCopilot.settingsKbTitle")}</span>
          {hasKb && (
            <span className="text-xs text-muted">
              {t("agentCopilot.kbCountMeta", { count: kb.docCount })}
            </span>
          )}
        </div>
        <div
          className="row"
          style={{ justifyContent: "space-between", gap: 8 }}
        >
          <span className="text-xs truncate">
            {hasKb ? kb.dir : t("agentCopilot.settingsKbEmpty")}
          </span>
          <div className="row" style={{ gap: 6, flexShrink: 0 }}>
            <button
              type="button"
              className="btn btn-secondary btn-sm"
              onClick={() => void agentStore.pickKnowledgeDir()}
            >
              {t("agentCopilot.settingsKbPickBtn")}
            </button>
            {hasKb && (
              <button
                type="button"
                className="btn btn-ghost btn-sm"
                onClick={() => void agentStore.clearKnowledgeDir()}
              >
                {t("agentCopilot.settingsKbClearBtn")}
              </button>
            )}
          </div>
        </div>
        <div className="text-xs text-muted">
          {t("agentCopilot.settingsKbSafetyNote")}
        </div>
      </div>

      <div className="text-xs text-muted">
        {t("agentCopilot.settingsByokFootnote")}
      </div>
    </section>
  );
}
