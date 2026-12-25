import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { CustomSelect } from "../common/CustomSelect";
import { Icon } from "../common/Icon";
import { Button } from "../ui/button";
import { getActionTypeOptions } from "../overlays/ruleEditorMeta";
import { RuleFieldRow } from "../overlays/RuleEditorFooter";
import { RuleTarget } from "./RuleTarget";

type Action = { type: string; target: string };
export function RuleActions({
  actions,
  accountId,
  create,
  onChange,
}: {
  actions: Action[];
  accountId: string;
  create: (index: number) => void;
  onChange: (actions: Action[]) => void;
}) {
  const { lang, t } = useI18n();
  const { mailStore } = useApp();
  return (
    <div className="settings-field">
      {actions.map((a, i) => {
        const set = (next: Action) =>
          onChange(actions.map((item, index) => (index === i ? next : item)));
        return (
          <div className="settings-row" key={i}>
            <div className="filing-controls" style={{ flex: 1 }}>
              <RuleFieldRow label={t("folders.action")}>
                <CustomSelect
                  fullWidth
                  value={a.type}
                  options={getActionTypeOptions(lang).filter(
                    (item) => actions.length === 1 || item.value !== "record",
                  )}
                  ariaLabel={t("overlays.ruleActionAria")}
                  onChange={(type) =>
                    set({
                      type,
                      target:
                        type === "add_label"
                          ? (mailStore.labels[0]?.id ?? "")
                          : "",
                    })
                  }
                />
              </RuleFieldRow>
              <RuleTarget
                action={a.type}
                accountId={accountId}
                value={a.target}
                onChange={(target) => set({ ...a, target })}
                onCreate={() => create(i)}
              />
            </div>
            {actions.length > 1 && (
              <Button
                variant="icon"
                aria-label={t("workflow.removeAction")}
                onClick={() =>
                  onChange(actions.filter((_, index) => index !== i))
                }
              >
                <Icon name="x" size={14} />
              </Button>
            )}
          </div>
        );
      })}
      {actions.length < 12 && actions[0]?.type !== "record" && (
        <div>
          <Button
            size="sm"
            variant="ghost"
            onClick={() => onChange([...actions, { type: "star", target: "" }])}
          >
            <Icon name="plus" size={14} />
            {t("workflow.addAction")}
          </Button>
        </div>
      )}
    </div>
  );
}
