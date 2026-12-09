import { useState } from "react";
import { useI18n } from "../../i18n";
import type { AgentEngineStatus } from "../../types/agent";
import type {
  AgentCredentialMode,
  CodebuddyAuthMode,
} from "../../types/settings";
import { Icon } from "../common/Icon";
import {
  AgentCancelLoginButton,
  AgentLoginUrlFallback,
} from "./AgentLoginPendingActions";
import { WorkBuddyAuthFields } from "./WorkBuddyAuthFields";

export function AgentSetupGuideCard({
  status,
  credentialMode,
  loggingIn,
  loginAuthUrl = "",
  probing,
  wbAuthMode = "internal",
  wbEndpoint = "",
  onChangeWbAuth,
  onStartLogin,
  onCancelLogin,
  onSwitchReuse,
  onReprobe,
}: {
  status?: AgentEngineStatus;
  credentialMode: AgentCredentialMode;
  loggingIn: boolean;
  loginAuthUrl?: string;
  probing: boolean;
  wbAuthMode?: CodebuddyAuthMode;
  wbEndpoint?: string;
  onChangeWbAuth?: (
    mode: CodebuddyAuthMode,
    endpoint?: string,
  ) => Promise<boolean> | void;
  onStartLogin: () => void;
  onCancelLogin?: () => void;
  onSwitchReuse: () => void;
  onReprobe: () => void;
}) {
  const { t } = useI18n();
  const [draftEndpoint, setDraftEndpoint] = useState(wbEndpoint);
  const [prevEp, setPrevEp] = useState(wbEndpoint);
  if (prevEp !== wbEndpoint) {
    setPrevEp(wbEndpoint);
    setDraftEndpoint(wbEndpoint);
  }

  const name = status?.name || "CLI";
  const isWorkBuddy = status?.id === "codebuddy";
  const installed = Boolean(status?.installed);
  const canAutoInstall = !installed && Boolean(status?.canAutoInstall);
  const desktopDetected = !installed && Boolean(status?.desktopDetected);
  const canActionLogin = installed || canAutoInstall;

  const titleText = installed
    ? t("agentCopilot.guideLoginRequiredTitle", { name })
    : desktopDetected
      ? t("agentCopilot.guideDesktopDetectedTitle")
      : t("agentCopilot.guideNotInstalledTitle", { name });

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
    <div className="ai-card ai-card-tinted" style={{ margin: "10px 12px" }}>
      <div className="ai-card-head">
        <span className="row" style={{ gap: 6 }}>
          <Icon
            name={installed || desktopDetected ? "lock" : "terminal"}
            size={14}
          />
          <span>{titleText}</span>
        </span>
      </div>
      <p className="ai-card-text">{t(descKey)}</p>
      {isWorkBuddy && canActionLogin && onChangeWbAuth && (
        <div style={{ margin: "6px 0 4px" }}>
          <WorkBuddyAuthFields
            authMode={wbAuthMode}
            endpoint={wbEndpoint}
            disabled={loggingIn}
            onChange={(m, ep) => void onChangeWbAuth(m, ep)}
            onDraftChange={setDraftEndpoint}
          />
        </div>
      )}
      {status?.errorMessage && (
        <div className="text-xs text-muted">{status.errorMessage}</div>
      )}
      <div className="row" style={{ gap: 6, flexWrap: "wrap", marginTop: 4 }}>
        {canActionLogin && (
          <button
            type="button"
            className="btn btn-primary btn-sm"
            disabled={loggingIn}
            onClick={() => void handleLoginClick()}
          >
            {t(loginBtnKey)}
          </button>
        )}
        <AgentCancelLoginButton
          loggingIn={loggingIn}
          onCancel={onCancelLogin}
        />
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
      <AgentLoginUrlFallback loggingIn={loggingIn} authUrl={loginAuthUrl} />
    </div>
  );
}
