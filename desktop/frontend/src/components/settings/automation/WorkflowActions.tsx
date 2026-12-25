import { Label } from "../../ui/label";
import { useI18n } from "../../../i18n";
import { CustomSelect } from "../../common/CustomSelect";
import { Button } from "../../ui/button";
import { Input } from "../../ui/input";
import { Switch } from "../../ui/switch";
import { useOptions, withPlaceholder } from "../../conditions/options";
import {
  actionLabel,
  actionTypes,
  type EditWorkflow,
  type Action,
  type ActionName,
} from "./workflow";
export function WorkflowActions({ w, change }: EditWorkflow) {
  const { t } = useI18n();
  const check = w.event === "before_send";
  const agent = w.actions?.some((a) => a.type === "agent");
  const local = w.actions?.filter((a) => a.type !== "agent") ?? [];
  const choices = actionTypes(w);
  function set(items: Action[], withAgent = agent) {
    change({
      actions: withAgent ? [{ type: "agent" }, ...items] : items,
      semantic: withAgent ? w.semantic : undefined,
    });
  }
  function move(i: number) {
    const items = [...local];
    items.splice(i - 1, 0, ...items.splice(i, 1));
    set(items);
  }
  return (
    <div className="automation-section">
      <div className="settings-row">
        <span className="settings-field-title">
          {t(check ? "workflow.checkTitle" : "workflow.actions")}
        </span>
        {!check && (
          <Label className="settings-actions">
            <span>{t("workflowActions.agent")}</span>
            <Switch
              aria-label={t("workflowActions.agent")}
              checked={Boolean(agent)}
              disabled={!agent && local.length >= 12}
              onCheckedChange={(enabled) =>
                set(
                  !enabled && !local.length ? [{ type: "notify" }] : local,
                  enabled,
                )
              }
            />
          </Label>
        )}
      </div>
      {agent && local.length > 0 && (
        <span className="text-xs text-muted">{t("workflow.actionNote")}</span>
      )}
      {local.map((action, i) => {
        const update = (item: Action) =>
          set(local.map((a, index) => (i === index ? item : a)));
        return (
          <div className="automation-action-line" key={i}>
            <CustomSelect
              fullWidth
              ariaLabel={t("folders.action")}
              value={action.type}
              options={choices.map((value) => ({
                value,
                label: actionLabel(value),
              }))}
              onChange={(type) => {
                if (action.type !== type)
                  update({
                    type,
                    days: type === "remind" ? 1 : undefined,
                    target: check ? action.target : undefined,
                  });
              }}
            />
            <ActionTarget
              action={action}
              accounts={w.accounts ?? []}
              update={update}
              check={check}
            />
            {!check && (
              <div className="settings-actions">
                {i > 0 && (
                  <Button variant="ghost" size="sm" onClick={() => move(i)}>
                    {t("workflow.moveUp")}
                  </Button>
                )}
                <Button
                  variant="ghost"
                  size="sm"
                  disabled={!agent && local.length === 1}
                  onClick={() => set(local.filter((_, j) => j !== i))}
                >
                  {t("workflow.removeAction")}
                </Button>
              </div>
            )}
          </div>
        );
      })}
      {!check && (w.actions?.length ?? 0) < 12 && (
        <div>
          <Button
            size="sm"
            variant="ghost"
            onClick={() => set([...local, { type: "notify" }])}
          >
            {t("workflow.addAction")}
          </Button>
        </div>
      )}
    </div>
  );
}
function ActionTarget({
  action,
  accounts,
  update,
  check,
}: {
  action: Action;
  accounts: string[];
  update: (a: Action) => void;
  check: boolean;
}) {
  const { t } = useI18n();
  const options = useOptions();
  const type = action.type as ActionName;
  const value = action.target ?? "";
  const set = (target: string) => update({ ...action, target });
  const list = options(type.endsWith("_label") ? "label" : type, accounts);
  const hint = t(
    check
      ? "workflow.checkHint"
      : type === "todo"
        ? "workflow.todoHint"
        : "workflow.notifyHint",
  );
  const days = t(type === "todo" ? "workflow.todoDay" : "workflow.remindDay");
  return (
    <div className="automation-action-target">
      {list && (
        <CustomSelect
          ariaLabel={actionLabel(type)}
          fullWidth
          searchLabel={
            list.length > 6 ? t("conditionUi.searchValue") : undefined
          }
          value={value}
          options={withPlaceholder(
            list,
            value,
            t("conditionUi.choose"),
            t("conditionUi.missing"),
          )}
          onChange={set}
        />
      )}
      {(check || type === "notify" || type === "todo") && (
        <Input
          aria-label={hint}
          placeholder={hint}
          value={value}
          maxLength={512}
          onChange={(e) => set(e.target.value)}
        />
      )}
      {(type === "todo" || type === "remind") && (
        <Label className="automation-days">
          <span>{days}</span>
          <Input
            type="number"
            min={type === "remind" ? 1 : 0}
            max={365}
            value={action.days ?? 0}
            onChange={(e) =>
              update({ ...action, days: Number(e.target.value) })
            }
          />
        </Label>
      )}
    </div>
  );
}
