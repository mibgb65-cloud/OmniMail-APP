import { useI18n } from "../../../i18n";
import { Button } from "../../ui/button";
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
    <div className="settings-row">
      <span className="settings-field-title">{t("omni.engine")}</span>
      <div
        className="settings-choice"
        role="group"
        aria-label={t("omni.engine")}
      >
        {["codex", "omni"].map((engine) => (
          <Button
            key={engine}
            className="settings-choice-item"
            variant="plain"
            aria-pressed={(task.engine || "codex") === engine}
            onClick={() => patch({ engine })}
          >
            {engine === "omni" ? "Omni AI" : "Codex"}
          </Button>
        ))}
      </div>
    </div>
  );
}
