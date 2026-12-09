import { useI18n } from "../../i18n";
import { DEFAULT_AGENT_SKILLS } from "../../services/agentMockData";
import type { AgentSkillMeta } from "../../types/agent";

export function AgentSkillBar({
  skills,
  promptInput,
  selectedSkillId,
  disabled,
  onSelectSkill,
}: {
  skills: AgentSkillMeta[];
  promptInput: string;
  selectedSkillId?: string;
  disabled?: boolean;
  onSelectSkill: (skill: AgentSkillMeta) => void;
}) {
  const { t } = useI18n();
  const list = skills.length ? skills : DEFAULT_AGENT_SKILLS;
  const trimmed = promptInput.trimStart();
  const slashOpen = trimmed.startsWith("/") && !trimmed.includes(" ");
  const keyword = slashOpen ? trimmed.slice(1).toLowerCase() : "";
  const filtered = slashOpen
    ? list.filter(
        (s) =>
          s.id.toLowerCase().includes(keyword) ||
          s.slash.toLowerCase().includes(keyword) ||
          s.title.toLowerCase().includes(keyword),
      )
    : [];

  const pillLabel = (skill: AgentSkillMeta) => {
    if (skill.id === "triage") return t("agentCopilot.skillTriagePill");
    if (skill.id === "reply-with-kb") return t("agentCopilot.skillReplyKbPill");
    if (skill.id === "schedule") return t("agentCopilot.skillSchedulePill");
    if (skill.id === "batch-draft")
      return t("agentCopilot.skillBatchDraftPill");
    return skill.slash;
  };

  const localizedMeta = (skill: AgentSkillMeta) => {
    if (skill.id === "triage")
      return {
        title: t("agentCopilot.skillTriageTitle"),
        desc: t("agentCopilot.skillTriageDesc"),
      };
    if (skill.id === "reply-with-kb")
      return {
        title: t("agentCopilot.skillReplyKbTitle"),
        desc: t("agentCopilot.skillReplyKbDesc"),
      };
    if (skill.id === "schedule")
      return {
        title: t("agentCopilot.skillScheduleTitle"),
        desc: t("agentCopilot.skillScheduleDesc"),
      };
    if (skill.id === "batch-draft")
      return {
        title: t("agentCopilot.skillBatchDraftTitle"),
        desc: t("agentCopilot.skillBatchDraftDesc"),
      };
    return { title: skill.title, desc: skill.description };
  };

  return (
    <div className="agent-skill-bar">
      {slashOpen && filtered.length > 0 && (
        <div
          className="agent-slash-menu"
          role="listbox"
          aria-label={t("agentCopilot.slashMenuTitle")}
        >
          <div className="text-xs text-muted" style={{ padding: "2px 8px" }}>
            {t("agentCopilot.slashMenuTitle")}
          </div>
          {filtered.map((skill) => {
            const meta = localizedMeta(skill);
            return (
              <button
                key={skill.id}
                type="button"
                role="option"
                aria-selected={false}
                className="agent-slash-item"
                onClick={() => onSelectSkill(skill)}
              >
                <div className="row" style={{ gap: 6 }}>
                  <strong style={{ fontSize: 11 }}>{skill.slash}</strong>
                  <span style={{ fontSize: 11 }}>{meta.title}</span>
                </div>
                <span className="text-muted" style={{ fontSize: 10 }}>
                  {meta.desc}
                </span>
              </button>
            );
          })}
        </div>
      )}

      <div className="agent-skill-strip">
        {list.map((skill) => (
          <button
            key={skill.id}
            type="button"
            disabled={disabled}
            data-active={selectedSkillId === skill.id}
            className="agent-skill-pill"
            onClick={() => onSelectSkill(skill)}
          >
            {pillLabel(skill)}
          </button>
        ))}
      </div>
    </div>
  );
}
