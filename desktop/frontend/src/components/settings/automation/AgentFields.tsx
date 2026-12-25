import { useI18n } from "../../../i18n";
import { Checkbox } from "../../common/Checkbox";
import { Label } from "../../ui/label";
import { Textarea } from "../../ui/textarea";
import { Input } from "../../ui/input";
import { EngineField } from "./EngineField";
import { allowSemantic, isMail } from "./events";
import type { EditWorkflow } from "./workflow";
import type { Task } from "./tasks";

export function AgentFields({
  w,
  change,
  task,
  patch,
}: { task: Task; patch: (fields: Partial<Task>) => void } & EditWorkflow) {
  const { t } = useI18n();
  const semantic = w.semantic !== undefined;
  const omni = task.engine === "omni";
  return (
    <div className="automation-section">
      <EngineField
        task={task}
        patch={(fields) => {
          if (fields.engine !== "omni") {
            patch({ ...fields, workflow: { ...w, semantic: undefined } });
          } else patch(fields);
        }}
      />
      {omni && allowSemantic(w) && (
        <>
          <Checkbox
            checked={semantic}
            ariaLabel={t("workflow.semantic")}
            onChange={(on) => {
              change({ semantic: on ? "" : undefined });
            }}
          >
            {t("workflow.semantic")}
          </Checkbox>
          {semantic && (
            <>
              <Input
                aria-label={t("workflow.semantic")}
                maxLength={500}
                value={w.semantic ?? ""}
                onChange={(e) => change({ semantic: e.target.value })}
                placeholder={t("workflow.semanticHint")}
              />
              <span className="text-xs text-muted">
                {t("workflow.semanticNote")}
              </span>
            </>
          )}
        </>
      )}
      <Label className="settings-field">
        <span className="settings-field-title">{t("automation.prompt")}</span>
        <Textarea
          className="input"
          rows={4}
          value={task.prompt}
          maxLength={12000}
          onChange={(e) => patch({ prompt: e.target.value })}
          placeholder={t(
            isMail(w) ? "automation.promptMail" : "automation.promptScheduled",
          )}
        />
      </Label>
      <span className="text-xs text-muted">
        {t(omni ? "omni.autoScope" : "automation.context")}
      </span>
    </div>
  );
}
