import { useI18n } from "../../../i18n";
import { CustomSelect } from "../../common/CustomSelect";
import { engineDisplayLabel } from "../../../state/agentTurnMerge";
import { ExecutionOptions } from "./ExecutionOptions";
import type { Task } from "./tasks";

export function EngineField({
  task,
  patch,
}: {
  task: Task;
  patch: (value: Partial<Task>) => void;
}) {
  const { t } = useI18n();
  return (
    <>
      <div className="settings-row">
        <span className="settings-field-title">{t("omni.engine")}</span>
        <CustomSelect
          ariaLabel={t("omni.engine")}
          value={task.engine || "codex"}
          options={(
            ["omni", "codex", "claude", "codebuddy", "agy"] as const
          ).map((value) => ({ value, label: engineDisplayLabel(value) }))}
          onChange={(engine) =>
            patch({
              engine,
              options: { access: task.options?.access || "read" },
            })
          }
        />
      </div>
      <ExecutionOptions key={task.engine} task={task} patch={patch} />
    </>
  );
}
