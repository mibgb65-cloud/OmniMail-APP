import { Button } from "../../ui/button";
import { Icon } from "../../common/Icon";
import { useI18n } from "../../../i18n";
export function SelectedSkill({
  selectedSkillId,
  onClearSkill,
}: {
  selectedSkillId?: string;
  onClearSkill: () => void;
}) {
  const { t } = useI18n();
  return (
    <>
      {selectedSkillId && (
        <div className="agent-composer-chip-row">
          <span className="agent-active-skill-chip">
            <code>
              {selectedSkillId.startsWith("codex:")
                ? "$" + selectedSkillId.slice(6)
                : "/" + selectedSkillId}
            </code>
            <Button
              variant="plain"
              aria-label={t("agentCopilot.clearSkillChipAria")}
              onClick={onClearSkill}
            >
              <Icon name="x" size={10} />
            </Button>
          </span>
        </div>
      )}
    </>
  );
}
