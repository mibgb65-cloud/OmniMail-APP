import { Button } from "../ui/button";
import { useI18n } from "../../i18n";
import type {
  AgentPermissionDecision,
  AgentToolPermissionRequest,
} from "../../types/agent";
import { Icon } from "../common/Icon";

export function AgentPermissionCard({
  request,
  onResolve,
}: {
  request: AgentToolPermissionRequest;
  onResolve: (requestId: string, decision: AgentPermissionDecision) => void;
}) {
  const { t } = useI18n();
  const isElevated = request.riskLevel === "elevated";

  return (
    <div
      className="agent-perm-card"
      data-risk={isElevated ? "elevated" : "normal"}
      role="region"
      aria-label={t("agentCopilot.permCardTitle")}
    >
      <div className="agent-perm-head">
        <span className="row" style={{ gap: 6, minWidth: 0 }}>
          <Icon name={isElevated ? "shieldWarning" : "lock"} size={13} />
          <span className="truncate">{t("agentCopilot.permCardTitle")}</span>
        </span>
        <span className="agent-perm-risk-pill" data-risk={request.riskLevel}>
          {t(
            isElevated
              ? "agentCopilot.permCardRiskElevated"
              : "agentCopilot.permCardRiskNormal",
          )}
        </span>
      </div>

      <div className="agent-perm-summary">{request.summary}</div>
      {request.detail && (
        <pre className="agent-perm-detail">{request.detail}</pre>
      )}
      <div className="agent-perm-hint">{t("agentCopilot.permCardHint")}</div>

      <div className="agent-perm-actions">
        <Button
          size="sm"
          onClick={() => onResolve(request.requestId, "allow_once")}
        >
          {t("agentCopilot.permAllowOnceBtn")}
        </Button>
        {!request.perCommand && (
          <Button
            variant="secondary"
            size="sm"
            onClick={() => onResolve(request.requestId, "allow_session")}
          >
            {t("agentCopilot.permAllowSessionBtn")}
          </Button>
        )}
        <Button
          variant="ghost"
          size="sm"
          onClick={() => onResolve(request.requestId, "deny")}
        >
          {t("agentCopilot.permDenyBtn")}
        </Button>
      </div>
    </div>
  );
}
