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
      <div className="row-between" style={{ gap: 8 }}>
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
              </button>
            );
          })}
        </div>
      </div>

      <div style={{ display: "flex", flexDirection: "column", gap: 7 }}>
        {agentStore.engines.map((eng) => {
          const isDefault = activeEngine === eng.id;
          const badgeKey = !eng.installed
            ? "agentCopilot.settingsNotInstalledBadge"
            : eng.authenticated
              ? "agentCopilot.settingsReadyBadge"
              : "agentCopilot.settingsLoginRequiredBadge";
          const detailLine = [eng.version, t(badgeKey), eng.statusSummary]
            .filter(Boolean)
            .join(" · ");
          return (
            <div
              key={eng.id}
              className="agent-engine-setting-row"
              data-active={isDefault}
            >
              <div style={{ minWidth: 0, flex: 1 }}>
                <div className="row" style={{ gap: 6, flexWrap: "wrap" }}>
                  <strong style={{ fontSize: 12.5 }}>{eng.name}</strong>
                  <span className="agent-proto-tag" data-engine={eng.id}>
                    {eng.protocolLabel}
                  </span>
                </div>
                <div
                  className="text-xs text-muted truncate"
                  style={{ marginTop: 3 }}
                >
                  {detailLine}
                </div>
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
                  <span className="agent-active-pill">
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
        <div className="text-xs" style={{ color: "var(--brand-ai)" }}>
          {t("agentCopilot.settingsKbSafetyNote")}
        </div>
      </div>

      <div className="text-xs text-muted">
        {t("agentCopilot.settingsByokFootnote")}
      </div>
    </section>
  );
}
