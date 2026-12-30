import { Button } from "../../ui/button";
import { useState } from "react";
import { useI18n } from "../../../i18n";
import type { AgentEngineStatus, LocalCliEngineId } from "../../../types/agent";
import type { CodebuddyAuthMode } from "../../../types/settings";
import {
  AgentCancelLoginButton,
  AgentLoginUrlFallback,
} from "../../ai/AgentLoginPendingActions";
import { AgentModelPicker } from "../../ai/AgentModelPicker";
import { WorkBuddyAuthFields } from "../../ai/WorkBuddyAuthFields";

export function LocalAgentEngineRow({
  engine,
  isDefault,
  selectedModel,
  loggingIn,
  loginAuthUrl = "",
  wbAuthMode = "internal",
  wbEndpoint = "",
  onChangeWbAuth,
  onSelectModel,
  onStartLogin,
  onCancelLogin,
  onSetDefault,
}: {
  engine: AgentEngineStatus;
  isDefault: boolean;
  selectedModel: string;
  loggingIn: boolean;
  loginAuthUrl?: string;
  wbAuthMode?: CodebuddyAuthMode;
  wbEndpoint?: string;
  onChangeWbAuth?: (
    mode: CodebuddyAuthMode,
    endpoint?: string,
  ) => Promise<boolean> | void;
  onSelectModel: (model: string) => void;
  onStartLogin: () => void;
  onCancelLogin?: () => void;
  onSetDefault: () => void;
}) {
  const { t } = useI18n();
  const [draftEndpoint, setDraftEndpoint] = useState(wbEndpoint);
  const [prevEp, setPrevEp] = useState(wbEndpoint);
  if (prevEp !== wbEndpoint) {
    setPrevEp(wbEndpoint);
    setDraftEndpoint(wbEndpoint);
  }

  const isWorkBuddy = engine.id === "codebuddy";
  const badgeKey = !engine.installed
    ? engine.desktopDetected
      ? "agentCopilot.settingsConnectorPendingBadge"
      : "agentCopilot.settingsNotInstalledBadge"
    : engine.authenticated
      ? "agentCopilot.settingsReadyBadge"
      : "agentCopilot.settingsLoginRequiredBadge";
  const readyKey =
    engine.id === "codex" &&
    (engine.authMode === "api_key" || engine.authMode === "api_gateway")
      ? "agentCopilot.settingsApiKeyReadyBadge"
      : badgeKey;
  const detailLine = [t(readyKey), engine.version].filter(Boolean).join(" · ");

  const canLoginBtn =
    (engine.installed && (!engine.authenticated || isWorkBuddy)) ||
    (!engine.installed && engine.canAutoInstall);

  const loginLabelKey = !engine.installed
    ? loggingIn
      ? "agentCopilot.guideAutoInstallingBtn"
      : "agentCopilot.guideAutoInstallBtn"
    : loggingIn
      ? "agentCopilot.guideLoggingInBtn"
      : engine.authenticated
        ? "agentCopilot.guideReloginBtn"
        : "agentCopilot.guideLoginBtn";

  const handleLoginClick = async () => {
    if (
      isWorkBuddy &&
      wbAuthMode === "selfhosted" &&
      onChangeWbAuth &&
      draftEndpoint.trim() !== wbEndpoint.trim()
    ) {
      const ok = await onChangeWbAuth("selfhosted", draftEndpoint.trim());
      if (ok === false) return;
    }
    onStartLogin();
  };

  return (
    <div
      className="agent-engine-setting-row"
      data-active={isDefault}
      style={{ flexDirection: "column", alignItems: "stretch", gap: 8 }}
    >
      <div
        className="row-between"
        style={{ gap: 10, width: "100%", flexWrap: "wrap" }}
      >
        <div style={{ minWidth: 0, flex: "1 1 150px" }}>
          <strong className="settings-field-title">{engine.name}</strong>
          <div
            className="text-xs text-muted"
            style={{ marginTop: 3 }}
            title={[engine.protocolLabel, engine.statusSummary]
              .filter(Boolean)
              .join(" · ")}
          >
            {detailLine}
          </div>
        </div>

        <div
          className="row"
          style={{
            gap: 6,
            maxWidth: "100%",
            flexWrap: "wrap",
            justifyContent: "flex-end",
          }}
        >
          {engine.installed && (
            <AgentModelPicker
              compact
              value={selectedModel}
              defaultModel={engine.defaultModel}
              models={engine.models}
              ariaLabel={`${engine.name} · ${t("agentCopilot.modelPickerAria")}`}
              onChange={onSelectModel}
            />
          )}
          {canLoginBtn && (
            <Button
              variant="secondary"
              size="sm"
              disabled={loggingIn}
              onClick={() => void handleLoginClick()}
            >
              {t(loginLabelKey)}
            </Button>
          )}
          <AgentCancelLoginButton
            loggingIn={loggingIn}
            onCancel={onCancelLogin}
          />
          {isDefault ? (
            <span className="agent-active-pill">
              {t("agentCopilot.settingsEngineActiveBadge")}
            </span>
          ) : (
            <Button variant="secondary" size="sm" onClick={onSetDefault}>
              {t("agentCopilot.settingsSetDefaultBtn")}
            </Button>
          )}
        </div>
      </div>

      {isWorkBuddy &&
        (engine.installed || engine.canAutoInstall) &&
        onChangeWbAuth && (
          <div
            style={{
              paddingTop: 6,
              borderTop: "1px dashed var(--border-default)",
            }}
          >
            <WorkBuddyAuthFields
              authMode={wbAuthMode}
              endpoint={wbEndpoint}
              compact={true}
              disabled={loggingIn}
              onChange={(m, ep) => void onChangeWbAuth(m, ep)}
              onDraftChange={setDraftEndpoint}
            />
          </div>
        )}
      <AgentLoginUrlFallback loggingIn={loggingIn} authUrl={loginAuthUrl} />
    </div>
  );
}

export type { LocalCliEngineId };
