import { Label } from "../../ui/label";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { CustomSelect } from "../../common/CustomSelect";
import { Input } from "../../ui/input";
import { SettingDescription } from "../SettingDescription";
import { useOptions, withPlaceholder } from "../../conditions/options";
import type { Task } from "./tasks";
import {
  categories,
  category,
  events,
  eventName,
  targets,
  counted,
  intervals,
  type Category,
} from "./events";
import { type EditWorkflow } from "./workflow";
import { scopedActions } from "./AccountScope";
import { DurationField } from "./DurationField";

export function EventFields({
  w,
  change,
  choices,
  select,
}: { choices: Task[]; select: (event: string) => void } & EditWorkflow) {
  const { t } = useI18n();
  const { workspace, mcpStore } = useApp();
  const options = useOptions();
  const event = w.event;
  const group = category(event);
  const target = targets[event];
  const clients = (mcpStore?.keys ?? []).filter(
    (k) =>
      k.transport === "mcp" &&
      k.scopes.includes("run_automation") &&
      !k.revokedAt,
  );
  const items =
    target === "sourceTask"
      ? choices.map((c) => ({ value: c.id, label: c.name }))
      : target === "client"
        ? clients.map((c) => ({ value: c.id, label: c.name }))
        : (options(target, w.accounts ?? []) ?? []);
  const notes: Record<string, string> = {
    schedule: t("automation.timeHint"),
    rule_hit: t("workflow.ruleHint"),
    manual: t("workflow.manualHint"),
    external: t("workflow.clientHint"),
    library_changed: t("workflow.fileHint"),
  };
  const value = w.target ?? "";
  const missing =
    target === "rule" &&
    value &&
    !workspace.rules.some((r) => r.id === value && r.enabled);
  return (
    <>
      <div className="settings-row">
        <SettingDescription heading={t("workflow.event")} desc={notes[event]} />
        <div className="automation-event-pair">
          <CustomSelect
            fullWidth
            value={group}
            ariaLabel={t("workflow.group")}
            options={categories.map((value) => ({
              value,
              label: t(`workflow.${value}`),
            }))}
            onChange={(next) => {
              if (group !== next) select(events[next as Category][0]);
            }}
          />
          <CustomSelect
            fullWidth
            value={event}
            ariaLabel={t("workflow.event")}
            options={events[group].map((value) => ({
              value,
              label: eventName(value),
            }))}
            searchLabel={t("workflow.searchEvent")}
            searchOptions={categories.flatMap((key) =>
              events[key].map((value) => ({
                value,
                label: eventName(value),
                sublabel: t(`workflow.${key}`),
              })),
            )}
            minMenuWidth={280}
            onChange={select}
          />
        </div>
      </div>
      {target && (
        <div className="settings-row">
          <SettingDescription
            heading={t(`conditionUi.${target}`)}
            desc={missing ? t("workflow.rulePaused") : undefined}
          />
          <CustomSelect
            value={value}
            ariaLabel={t(`conditionUi.${target}`)}
            options={withPlaceholder(
              items,
              value,
              t("conditionUi.choose"),
              t("conditionUi.missing"),
              target,
            )}
            searchLabel={
              items.length > 6 ? t("conditionUi.searchValue") : undefined
            }
            onChange={(id) => {
              if (target !== "rule") return change({ target: id });
              const scope = workspace.rules.find(
                (r) => r.id === id,
              )?.accountScope;
              const accounts = scope && scope !== "all" ? [scope] : [];
              change({
                target: id,
                accounts,
                actions: scopedActions(w, accounts),
              });
            }}
          />
        </div>
      )}
      {event === "similar_file" && (
        <div className="settings-row">
          <span className="settings-field-title">{t("workflow.similar")}</span>
          <CustomSelect
            value={value || "name"}
            ariaLabel={t("workflow.similar")}
            options={[
              { value: "name", label: t("workflow.sameName") },
              { value: "type", label: t("workflow.sameType") },
            ]}
            onChange={(target) => change({ target })}
          />
        </div>
      )}
      {intervals.includes(event) && (
        <DurationField
          key={event}
          label={t(
            ["meeting_before", "todo_due"].includes(event)
              ? "workflow.before"
              : ["thread_burst", "repeated_sender"].includes(event)
                ? "workflow.within"
                : "workflow.after",
          )}
          minutes={w.minutes}
          workdays={w.workdays}
          allowWorkdays={["await_me", "await_reply", "still_unread"].includes(
            event,
          )}
          set={(minutes, workdays) => change({ minutes, workdays })}
        />
      )}
      {counted.includes(event) && (
        <Label className="settings-row">
          <span className="settings-field-title">
            {t(
              event === "sync_error" ? "workflow.failCount" : "workflow.count",
            )}
          </span>
          <Input
            type="number"
            min={1}
            max={["threshold", "sync_error"].includes(event) ? 10000 : 64}
            value={w.count || ""}
            onChange={(e) => change({ count: Number(e.target.value) })}
          />
        </Label>
      )}
    </>
  );
}
