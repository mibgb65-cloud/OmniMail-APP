import { useI18n } from "../../i18n";

export function AgentThinkingIndicator() {
  const { t } = useI18n();
  return (
    <span className="agent-thinking-label" role="status" aria-live="polite">
      {t("agentCopilot.reasoningRunning")}
    </span>
  );
}
