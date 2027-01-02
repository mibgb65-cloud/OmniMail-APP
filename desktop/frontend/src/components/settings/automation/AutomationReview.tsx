import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { useOptions } from "../../conditions/options";
import { summary } from "../../conditions/summary";
import type { Condition } from "../../conditions/fields";
import { SettingDescription } from "../SettingDescription";
import { actionLabel, editable } from "./workflow";
import { targets } from "./events";
import { taskSummary, type Task } from "./tasks";
import { ViewLabel } from "./ViewLabel";

export function AutomationReview({
  task,
  choices,
  original,
  stale,
}: {
  task: Task;
  choices: Task[];
  original?: Task;
  stale: boolean;
}) {
  const { t } = useI18n();
  const options = useOptions();
  const { mcpStore } = useApp();
  function label(field: string, id?: string) {
    if (!id) return "";
    if (field === "sourceTask")
      return choices.find((item) => item.id === id)?.name ?? id;
    if (field === "client")
      return mcpStore?.keys.find((k) => k.id === id)?.name ?? id;
    return options(field)?.find((o) => String(o.value) === id)?.label ?? id;
  }
  function describe(node: Condition): Condition {
    if (node.mode) return { ...node, children: node.children?.map(describe) };
    return { ...node, value: label(node.field, node.value) };
  }
  function rows(source: Task) {
    const item = editable(source);
    const w = item.workflow;
    const actions = (w.actions ?? []).map((op) => {
      const field =
        op.type === "move"
          ? "folder"
          : ["add_label", "remove_label"].includes(op.type)
            ? "label"
            : "";
      return [
        actionLabel(op.type),
        field ? label(field, op.target) : op.target,
        op.days && op.days + " " + t("workflow.days"),
      ]
        .filter(Boolean)
        .join(" · ");
    });
    return [
      [t("automation.name"), item.name],
      [
        t("workflow.event"),
        [
          taskSummary(item),
          w.event === "similar_file"
            ? t(w.target === "type" ? "workflow.sameType" : "workflow.sameName")
            : label(targets[w.event], w.target),
          w.minutes && w.minutes + " " + t("workflow.minutes"),
          w.workdays && w.workdays + " " + t("workflow.workdays"),
          w.count && t("workflow.count") + " " + w.count,
        ]
          .filter(Boolean)
          .join(" · "),
      ],
      [
        t("workflow.scope"),
        w.accounts?.map((id) => label("account", id)).join(", ") ||
          t("workflow.all"),
      ],
      [
        t("workflow.filters"),
        summary(w.conditions?.map(describe) ?? [], w.mode),
      ],
      [t("conditionUi.unless"), summary(w.exclude?.map(describe) ?? [], "OR")],
      [t("workflow.semantic"), w.semantic],
      [
        t("workflow.more"),
        [
          w.skipAutomatic && t("workflow.skipAuto"),
          w.oncePerMail && t("workflow.once"),
          w.filterMail && t("workflow.filterMail"),
          w.delay &&
            t("workflow.delay") + " " + w.delay + " " + t("workflow.minutes"),
          w.batch &&
            t("workflow.batch") + " " + w.batch + " " + t("workflow.minutes"),
        ]
          .filter(Boolean)
          .join(" · "),
      ],
      [t("workflow.actions"), actions.join(" → ")],
      [
        t("omni.engine"),
        w.actions?.some((a) => a.type === "agent")
          ? [
              item.engine || "codex",
              item.options?.provider,
              item.options?.model || t("automation.current"),
              item.options?.effort,
              t(
                item.options?.access === "read"
                  ? "automation.autoRead"
                  : item.options?.access === "write"
                    ? "automation.autoWrite"
                    : "automation.legacyAccess",
              ),
            ]
              .filter(Boolean)
              .join(" · ")
          : "",
      ],
      [t("automation.prompt"), item.prompt],
    ] as const;
  }
  if (!task.edit)
    return (
      <div className="settings-row">
        <SettingDescription
          heading={t("automation.source", { name: task.proposedBy })}
          desc={t("automation.reviewNote")}
        />
      </div>
    );
  if (stale || !original)
    return (
      <div className="settings-form-error" role="alert">
        {t("automation.staleEdit")}
      </div>
    );
  const before = rows(original);
  const changes = rows(task).flatMap(([key, value], i) =>
    before[i][1] === value ? [] : [{ key, old: before[i][1], value }],
  );
  const viewChanged =
    JSON.stringify(original.workflow?.view ?? null) !==
    JSON.stringify(task.workflow?.view ?? null);
  return (
    <div className="automation-section">
      <SettingDescription
        heading={t("automation.suggestEdit", { name: task.proposedBy })}
        desc={t(
          original.enabled ? "automation.editActive" : "automation.editPaused",
          { name: original.name },
        )}
      />
      {(changes.length > 0 || viewChanged) && (
        <div className="automation-diff text-xs">
          <span />
          <strong>{t("automation.before")}</strong>
          <strong>{t("automation.after")}</strong>
          {changes.map(({ key, old, value }) => (
            <div key={key}>
              <span className="text-muted">{key}</span>
              <span>{old || "—"}</span>
              <span>{value || "—"}</span>
            </div>
          ))}
          {viewChanged && (
            <div>
              <span>{t("workflow.viewFilter")}</span>
              <span>
                {original.workflow?.view ? (
                  <ViewLabel view={original.workflow.view} />
                ) : (
                  "—"
                )}
              </span>
              <span>
                {task.workflow?.view ? (
                  <ViewLabel view={task.workflow.view} />
                ) : (
                  "—"
                )}
              </span>
            </div>
          )}
        </div>
      )}
    </div>
  );
}
