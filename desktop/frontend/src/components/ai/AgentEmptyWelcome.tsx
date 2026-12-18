import { useI18n } from "../../i18n";
import { Icon } from "../common/Icon";
import { Button } from "../ui/button";
import flight from "../../assets/brand/agent-flight.svg";

export function AgentEmptyWelcome({
  onQuickPrompt,
}: {
  onQuickPrompt?: (prompt: string, skillId?: string) => void;
}) {
  const { t } = useI18n();
  const prompts = [
    {
      icon: "mail",
      title: t("agentCopilot.quickReadMailTitle"),
      prompt: t("agentCopilot.quickReadMailPrompt"),
      skillId: undefined,
    },
    {
      icon: "inbox",
      title: t("agentCopilot.quickTriageTitle"),
      prompt: t("agentCopilot.quickTriagePrompt"),
      skillId: "triage",
    },
    {
      icon: "calendar",
      title: t("agentCopilot.quickScheduleTitle"),
      prompt: t("agentCopilot.quickSchedulePrompt"),
      skillId: "schedule",
    },
    {
      icon: "pen",
      title: t("agentCopilot.quickReplyKbTitle"),
      prompt: t("agentCopilot.quickReplyKbPrompt"),
      skillId: "reply-with-kb",
    },
  ] as const;

  return (
    <div className="agent-welcome-wrap">
      <img
        className="agent-welcome-flight"
        src={flight}
        width={220}
        height={106}
        alt=""
        draggable={false}
      />
      <h2>{t("codexUi.task")}</h2>
      <div className="agent-welcome-prompts">
        {prompts.map(({ icon, title, prompt, skillId }) => (
          <Button
            key={icon}
            variant="plain"
            className="agent-starter-card"
            onClick={() => onQuickPrompt?.(prompt, skillId)}
          >
            <Icon name={icon} size={18} />
            <span>{title}</span>
            <Icon name="arrowRight" size={15} className="agent-starter-arrow" />
          </Button>
        ))}
      </div>
    </div>
  );
}
