import { useApp } from "../../../state/AppContext";
import { useI18n } from "../../../i18n";
import { Button } from "../../ui/button";
import type { Task } from "./tasks";

export function RuleLinks({
  tasks,
  ruleId,
}: {
  tasks?: Task[];
  ruleId: string;
}) {
  const { workspace } = useApp();
  const { t } = useI18n();
  const linked = tasks?.filter(
    (task) =>
      task.workflow?.event === "rule_hit" && task.workflow.target === ruleId,
  );
  if (!linked?.length) return null;
  return (
    <div className="settings-actions" style={{ flexWrap: "wrap" }}>
      <span className="text-xs text-muted">
        {t("workflow.ruleCount", { count: linked.length })}
      </span>
      {linked.map((task) => (
        <Button
          key={task.id}
          size="sm"
          variant="ghost"
          style={{ maxWidth: "100%" }}
          onClick={() =>
            workspace.setOverlay({
              type: "settings",
              tab: "automation",
              automationSeed: {
                linked: { task, profileId: workspace.activeProfileId },
              },
            })
          }
        >
          <span className="truncate">{task.name}</span>
          {!task.enabled && " · " + t("automation.paused")}
        </Button>
      ))}
    </div>
  );
}
