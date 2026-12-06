import { useI18n } from "../../i18n";
import { Icon, type IconName } from "../common/Icon";

export function AgentEmptyWelcome({
  onQuickPrompt,
}: {
  onQuickPrompt?: (prompt: string, skillId?: string) => void;
}) {
  const { t } = useI18n();
  const cards: Array<{
    icon: IconName;
    title: string;
    desc: string;
    prompt: string;
    skillId?: string;
  }> = [
    {
      icon: "mail",
      title: t("agentCopilot.quickReadMailTitle"),
      desc: t("agentCopilot.quickReadMailDesc"),
      prompt: t("agentCopilot.quickReadMailPrompt"),
    },
    {
      icon: "inbox",
      title: t("agentCopilot.quickTriageTitle"),
      desc: t("agentCopilot.quickTriageDesc"),
      prompt: t("agentCopilot.quickTriagePrompt"),
      skillId: "triage",
    },
    {
      icon: "calendar",
      title: t("agentCopilot.quickScheduleTitle"),
      desc: t("agentCopilot.quickScheduleDesc"),
      prompt: t("agentCopilot.quickSchedulePrompt"),
      skillId: "schedule",
    },
    {
      icon: "folder",
      title: t("agentCopilot.quickReplyKbTitle"),
      desc: t("agentCopilot.quickReplyKbDesc"),
      prompt: t("agentCopilot.quickReplyKbPrompt"),
      skillId: "reply-with-kb",
    },
  ];

  return (
    <div className="agent-welcome-wrap">
      <div className="agent-welcome-hero">
        <div className="agent-welcome-icon" aria-hidden="true">
          <Icon name="sparkle" size={18} />
        </div>
        <div>
          <strong>{t("agentCopilot.emptySessionTitle")}</strong>
          <p>{t("agentCopilot.emptySessionDesc")}</p>
        </div>
      </div>

      <div className="agent-welcome-grid">
        {cards.map((card) => (
          <button
            key={card.title}
            type="button"
            className="agent-starter-card"
            onClick={() => onQuickPrompt?.(card.prompt, card.skillId)}
          >
            <div className="agent-starter-head">
              <Icon name={card.icon} size={13} />
              <strong className="truncate">{card.title}</strong>
            </div>
            <span>{card.desc}</span>
          </button>
        ))}
      </div>
    </div>
  );
}
