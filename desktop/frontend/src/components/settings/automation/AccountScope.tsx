import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { Checkbox } from "../../common/Checkbox";
import { isEligibleMcpAccount } from "../mcp/McpKeyAccountFields";
import type { EditWorkflow, Workflow } from "./workflow";

export function scopedActions(w: Workflow, accounts: string[]) {
  if (accounts.length === 1 && accounts[0] === w.accounts?.[0])
    return w.actions;
  return w.actions?.map((action) =>
    action.type === "move" &&
    action.target &&
    !["inbox", "archive"].includes(action.target)
      ? { type: "move" }
      : action,
  );
}

export function AccountScope({ w, change }: EditWorkflow) {
  const { t } = useI18n();
  const { workspace } = useApp();
  const accounts = workspace.accounts.filter(
    (a) =>
      (w.event !== "external" || isEligibleMcpAccount(a)) &&
      a.provider !== "local-archive" &&
      a.provider !== "workbuddy",
  );
  const selected = w.accounts ?? [];
  if (!accounts.length && !selected.length) return null;
  const scope =
    w.event === "rule_hit" &&
    workspace.rules.find((rule) => rule.id === w.target)?.accountScope;
  const fixed =
    scope && scope !== "all" && workspace.accounts.find((a) => a.id === scope);
  function update(accounts: string[]) {
    change({ accounts, actions: scopedActions(w, accounts) });
  }
  return (
    <div className="settings-row automation-scope">
      <span className="settings-field-title">{t("workflow.scope")}</span>
      <div className="automation-accounts">
        {fixed && (!selected.length || selected.includes(fixed.id)) ? (
          <span className="automation-account" title={fixed.email}>
            <span className="truncate">{fixed.email}</span>
          </span>
        ) : fixed ? (
          <Checkbox
            checked={false}
            ariaLabel={fixed.email}
            onChange={() => update([fixed.id])}
          >
            {fixed.email}
          </Checkbox>
        ) : (
          <>
            <Checkbox
              ariaLabel={t("workflow.all")}
              checked={!selected.length}
              onChange={() => update([])}
            >
              {t("workflow.all")}
            </Checkbox>
            {accounts.map((a) => (
              <Checkbox
                key={a.id}
                ariaLabel={a.email}
                checked={selected.includes(a.id)}
                disabled={selected.length === 1 && selected[0] === a.id}
                onChange={(on) =>
                  update(
                    on
                      ? [...selected, a.id]
                      : selected.filter((id) => id !== a.id),
                  )
                }
              >
                <span className="automation-account" title={a.email}>
                  <span className="truncate">{a.email}</span>
                </span>
              </Checkbox>
            ))}
            {selected
              .filter((id) => !accounts.some((a) => a.id === id))
              .map((id) => (
                <Checkbox
                  key={id}
                  checked
                  ariaLabel={t("automation.removed")}
                  onChange={() =>
                    update(selected.filter((item) => item !== id))
                  }
                >
                  {t("automation.removed")}
                </Checkbox>
              ))}
          </>
        )}
      </div>
    </div>
  );
}
