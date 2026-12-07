import { useI18n } from "../../i18n";
import type { AgentEngineStatus } from "../../types/agent";
import type { AgentCredentialMode } from "../../types/settings";
import { Icon } from "../common/Icon";

export function AgentSetupGuideCard({
  status,
  credentialMode,
  loggingIn,
  probing,
  onStartLogin,
  onSwitchReuse,
  onReprobe,
}: {
  status?: AgentEngineStatus;
  credentialMode: AgentCredentialMode;
  loggingIn: boolean;
  probing: boolean;
  onStartLogin: () => void;
  onSwitchReuse: () => void;
  onReprobe: () => void;
}) {
  const { t } = useI18n();
  const name = status?.name || "CLI";
  const installed = Boolean(status?.installed);
  const canAutoInstall = !installed && Boolean(status?.canAutoInstall);
  const canActionLogin = installed || canAutoInstall;

  const descKey = installed
    ? "agentCopilot.guideLoginRequiredDesc"
    : canAutoInstall
      ? "agentCopilot.guideAutoInstallDesc"
      : "agentCopilot.guideNotInstalledDesc";

  const loginBtnKey = canAutoInstall
    ? loggingIn
      ? "agentCopilot.guideAutoInstallingBtn"
      : "agentCopilot.guideAutoInstallBtn"
    : loggingIn
      ? "agentCopilot.guideLoggingInBtn"
      : "agentCopilot.guideLoginBtn";

  return (
    <div className="ai-card ai-card-tinted" style={{ margin: "10px 12px" }}>
      <div className="ai-card-head">
        <span className="row" style={{ gap: 6 }}>
          <Icon name={installed ? "lock" : "terminal"} size={14} />
          <span>
            {installed
              ? t("agentCopilot.guideLoginRequiredTitle", { name })
              : t("agentCopilot.guideNotInstalledTitle", { name })}
          </span>
        </span>
      </div>
      <p className="ai-card-text">{t(descKey)}</p>
      {status?.errorMessage && (
        <div className="text-xs text-muted">{status.errorMessage}</div>
      )}
      <div className="row" style={{ gap: 6, flexWrap: "wrap", marginTop: 4 }}>
        {canActionLogin && (
          <button
            type="button"
            className="btn btn-primary btn-sm"
            disabled={loggingIn}
            onClick={onStartLogin}
          >
            {t(loginBtnKey)}
          </button>
        )}
        {installed && credentialMode === "isolated" && (
          <button
            type="button"
            className="btn btn-secondary btn-sm"
            onClick={onSwitchReuse}
          >
            {t("agentCopilot.guideSwitchReuseBtn")}
          </button>
        )}
        <button
          type="button"
          className="btn btn-secondary btn-sm"
          disabled={probing}
          onClick={onReprobe}
        >
          {t("agentCopilot.guideReprobeBtn")}
        </button>
      </div>
    </div>
  );
}
