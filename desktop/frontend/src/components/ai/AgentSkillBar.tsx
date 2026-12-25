import { useState, useEffect, useRef } from "react";
import { NativeSkills } from "./codex/NativeSkills";
import { Input } from "../ui/input";
import { Button } from "../ui/button";
import { Icon } from "../common/Icon";
import { useApp } from "../../state/AppContext";
import { useI18n } from "../../i18n";
import { DEFAULT_AGENT_SKILLS } from "../../services/agentMockData";
import { isWailsDesktop } from "../../state/storageHelpers";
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
  onSelectSkill: (s: AgentSkillMeta) => void;
}) {
  const { t } = useI18n();
  const { agentStore } = useApp();
  const root = useRef<HTMLDivElement>(null);
  const [manual, setManual] = useState(false);
  const [dismissed, setDismissed] = useState<string>();
  const [query, setQuery] = useState("");
  const trimmed = promptInput.trimStart();
  const slash =
    trimmed.startsWith("/") &&
    !trimmed.includes(" ") &&
    dismissed !== promptInput;
  const open = !disabled && (manual || slash);
  const close = () => {
    setDismissed(promptInput);
    setManual(false);
    setQuery("");
  };
  useEffect(() => {
    if (!open) return;
    const outside = (e: PointerEvent) => {
      if (!root.current?.contains(e.target as Node)) {
        setDismissed(promptInput);
        setManual(false);
        setQuery("");
      }
    };
    const key = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        e.stopImmediatePropagation();
        setDismissed(promptInput);
        setManual(false);
        setQuery("");
      }
    };
    document.addEventListener("pointerdown", outside);
    window.addEventListener("keydown", key, true);
    return () => {
      document.removeEventListener("pointerdown", outside);
      window.removeEventListener("keydown", key, true);
    };
  }, [open, promptInput]);
  const localizedMeta = (skill: AgentSkillMeta) => {
    if (agentStore?.activeEngine === "omni") {
      const key =
        skill.id === "reply-with-library"
          ? "library"
          : skill.id === "batch-draft"
            ? "batch"
            : skill.id === "triage"
              ? "triage"
              : "schedule";
      return { title: t(`omni.${key}`), desc: t(`omni.${key}Prompt`) };
    }
    if (skill.id === "triage")
      return {
        title: t("agentCopilot.skillTriageTitle"),
        desc: t("agentCopilot.skillTriageDesc"),
      };
    if (skill.id === "reply-with-library")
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

  const filter = (manual ? query : trimmed.slice(1))
    .toLowerCase()
    .replace(/^\/?reply-with-kb$/, "reply-with-library");
  const native = agentStore.activeEngine === "codex" && isWailsDesktop();
  const list = (skills.length ? skills : DEFAULT_AGENT_SKILLS).filter((skill) =>
    [skill.slash, localizedMeta(skill).title].some((q) =>
      q.toLowerCase().includes(filter),
    ),
  );
  return (
    <div ref={root} className="agent-skill-bar">
      <Button
        variant="plain"
        className="agent-skill-pill"
        aria-expanded={open}
        disabled={disabled}
        onClick={() => (open ? close() : setManual(true))}
      >
        <Icon name="zap" size={15} />
        {t("codexUi.skills")}
        <Icon name="chevronDown" size={12} />
      </Button>
      {open && (
        <div className="agent-slash-menu">
          {manual && (
            <Input
              placeholder={t("codexUi.searchSkills")}
              aria-label={t("codexUi.searchSkills")}
              value={query}
              onChange={(e) => setQuery(e.target.value)}
            />
          )}
          {!native && !list.length && (
            <span className="text-muted">{t("codexUi.noSkill")}</span>
          )}
          {list.map((skill) => {
            const meta = localizedMeta(skill);
            return (
              <Button
                variant="plain"
                key={skill.id}
                className="agent-slash-item"
                aria-pressed={selectedSkillId === skill.id}
                onClick={() => {
                  close();
                  onSelectSkill(skill);
                }}
              >
                <strong>{meta.title}</strong>
                <span>
                  {skill.slash} · {meta.desc}
                </span>
              </Button>
            );
          })}
          {native && (
            <NativeSkills
              empty={!list.length}
              filter={filter}
              selectedSkillId={selectedSkillId}
              onSelect={(skill) => {
                close();
                onSelectSkill(skill);
              }}
            />
          )}
        </div>
      )}
    </div>
  );
}
