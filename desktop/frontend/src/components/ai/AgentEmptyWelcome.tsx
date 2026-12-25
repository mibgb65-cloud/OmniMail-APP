import { useApp } from "../../state/AppContext";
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
  const { agentStore } = useApp();
  const omni = agentStore?.activeEngine === "omni";
  const prompts = [
    {
      icon: "mail",
      title: t(omni ? "omni.read" : "agentCopilot.quickReadMailTitle"),
      prompt: t(omni ? "omni.readPrompt" : "agentCopilot.quickReadMailPrompt"),
      skillId: undefined,
    },
    {
      icon: "inbox",
      title: t(omni ? "omni.triage" : "agentCopilot.quickTriageTitle"),
      prompt: t(omni ? "omni.triagePrompt" : "agentCopilot.quickTriagePrompt"),
      skillId: "triage",
    },
    {
      icon: "calendar",
      title: t(omni ? "omni.schedule" : "agentCopilot.quickScheduleTitle"),
      prompt: t(
        omni ? "omni.schedulePrompt" : "agentCopilot.quickSchedulePrompt",
      ),
      skillId: "schedule",
    },
    {
      icon: "pen",
      title: t(omni ? "omni.library" : "agentCopilot.quickReplyKbTitle"),
      prompt: t(
        omni ? "omni.libraryPrompt" : "agentCopilot.quickReplyKbPrompt",
      ),
      skillId: "reply-with-library",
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
