import { withPlaceholder } from "../conditions/options";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { canUseFolders, folderPath } from "../../state/cloudFolders";
import { Button } from "../ui/button";
import { Icon } from "../common/Icon";
import { CustomSelect } from "../common/CustomSelect";
import { RuleFieldRow } from "../overlays/RuleEditorFooter";

export function RuleTarget({
  action,
  accountId,
  value,
  onChange,
  onCreate,
}: {
  action: string;
  accountId: string;
  value: string;
  onChange: (v: string) => void;
  onCreate: () => void;
}) {
  const { workspace, mailStore } = useApp();
  const { t } = useI18n();
  if (action === "add_label")
    return (
      <RuleFieldRow label={t("labels.batchLabel")}>
        <CustomSelect
          fullWidth
          value={value}
          ariaLabel={t("labels.batchLabel")}
          options={withPlaceholder(
            mailStore.labels.map((l) => ({
              value: l.id,
              label: l.name,
            })),
            value,
            t("conditionUi.choose"),
            t("conditionUi.missing"),
          )}
          onChange={onChange}
        />
      </RuleFieldRow>
    );
  if (action !== "move") return null;
  const allowed = workspace.accounts.some(
    (a) => a.id === accountId && canUseFolders(a),
  );
  const folders = workspace.folders.filter(
    (f) => f.accountId === accountId && f.present && f.selectable,
  );
  const selected = folders.find((f) => f.id === value);
  const prompt = !allowed
    ? t("folders.chooseAccount")
    : value && !selected
      ? t("folders.unavailable")
      : t("folders.pick");
  return (
    <RuleFieldRow label={t("folders.to")}>
      <div className="rule-folder">
        {allowed && !folders.length ? (
          <Button variant="secondary" onClick={onCreate}>
            <Icon name="plus" size={15} />
            {t("folders.new")}
          </Button>
        ) : (
          <>
            <CustomSelect
              value={selected?.id ?? ""}
              fullWidth
              ariaLabel={t("folders.to")}
              searchLabel={t("folders.find")}
              disabled={!allowed}
              options={[
                { value: "", label: prompt },
                ...folders.map((f) => ({
                  value: f.id,
                  label: folderPath(f),
                  icon: <Icon name="folder" size={15} />,
                })),
              ]}
              onChange={onChange}
            />
            {allowed && (
              <Button
                variant="iconOutline"
                aria-label={t("folders.new")}
                title={t("folders.new")}
                onClick={onCreate}
              >
                <Icon name="plus" size={15} />
              </Button>
            )}
          </>
        )}
      </div>
    </RuleFieldRow>
  );
}
