import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { resolveSidebarAccountTitle } from "../../utils/accountDisplay";
import { CustomSelect } from "../common/CustomSelect";
import { ProviderIcon } from "../common/ProviderIcon";
import { RuleFieldRow } from "../overlays/RuleEditorFooter";

export function RuleAccountSelect({
  value,
  onChange,
}: {
  value: string;
  onChange: (account: string) => void;
}) {
  const { t, lang } = useI18n();
  const { workspace } = useApp();
  const label = t("overlays.ruleScopeLabel");
  const options = [
    {
      value: "all",
      label: t("overlays.ruleAllAccountsCountOpt", {
        count: workspace.accounts.length,
      }),
    },
    ...workspace.accounts.map((acc) => ({
      value: acc.id,
      label: resolveSidebarAccountTitle(acc, lang),
      sublabel: acc.email,
      icon: <ProviderIcon provider={acc.provider} size={18} />,
    })),
  ];
  return (
    <RuleFieldRow label={label}>
      <CustomSelect
        fullWidth
        showSublabelInTrigger
        minMenuWidth={280}
        value={value}
        ariaLabel={label}
        options={options}
        onChange={onChange}
      />
    </RuleFieldRow>
  );
}
