import { useI18n } from "../../../../i18n";
import { useApp } from "../../../../state/AppContext";
import { isLocalArchiveAccount } from "../../../../types/account";
import type { ClientRow } from "../../../../types/clientImport";
import { resolveSidebarAccountTitle } from "../../../../utils/accountDisplay";
import { Checkbox } from "../../../common/Checkbox";
import { CustomSelect } from "../../../common/CustomSelect";
import { Icon } from "../../../common/Icon";
import { ProviderIcon } from "../../../common/ProviderIcon";
import { NewArchiveFields } from "../NewArchiveFields";
import { ClientMark, useClientLabel } from "./ClientMark";
import type { ImportPlan } from "./useClientImport";

export function useTargetOptions() {
  const { workspace } = useApp();
  const { lang, t } = useI18n();
  return [
    ...workspace.accounts.map((account) => ({
      value: account.id,
      label: resolveSidebarAccountTitle(account, lang),
      sublabel: isLocalArchiveAccount(account)
        ? t("mailImport.localArchiveBadge")
        : account.email,
      icon: <ProviderIcon provider={account.provider} size={16} />,
    })),
    {
      value: "new-archive",
      label: t("mailImport.createLocalArchiveToggle"),
      icon: <Icon name="plus" size={15} />,
    },
  ];
}

export function ClientSourceRow({
  row,
  plan,
  options,
}: {
  row: ClientRow;
  plan: ImportPlan;
  options: ReturnType<typeof useTargetOptions>;
}) {
  const { t } = useI18n();
  const { source, checked, accountId, matched } = row;
  const label = useClientLabel()(source.client);
  const title =
    source.email &&
    source.name.toLowerCase() ===
      `${source.email}.${source.format}`.toLowerCase()
      ? source.email
      : source.name;
  const assigned = options.some((option) => option.value === source.archiveId);
  const destinations = assigned
    ? options
    : [
        ...options.slice(0, -1),
        {
          value: source.archiveId,
          label: t("mailImport.autoArchive"),
          sublabel: source.archiveName,
          icon: <Icon name="archive" size={15} />,
        },
        options.at(-1)!,
      ];
  const aria = label + " · " + title;
  const archive = plan.archiveFor === source.id;
  return (
    <div
      className="client-source"
      data-checked={checked}
      data-missing={checked && !accountId}
    >
      <div className="client-route">
        <Checkbox
          checked={checked}
          disabled={plan.busy}
          ariaLabel={aria}
          onChange={(checked) => plan.update([source.id], { checked })}
        />
        <ClientMark client={source.client} />
        <div className="client-info">
          <strong className="truncate">{label}</strong>
          <span className="truncate" title={title}>
            {title}
          </span>
        </div>
        <span
          className="client-direction"
          data-match={matched}
          title={
            matched
              ? t("mailImport.matched")
              : t("mailImport.targetAccountLabel")
          }
        >
          <Icon name={matched ? "checkCircle" : "arrowRight"} size={16} />
        </span>
        <CustomSelect
          fullWidth
          compact
          showSublabelInTrigger={!matched && accountId !== source.archiveId}
          value={accountId}
          disabled={plan.busy}
          ariaLabel={t("mailImport.targetFor", { name: aria })}
          options={
            accountId
              ? destinations
              : [
                  {
                    value: "",
                    label: t("mailImport.targetAccountPlaceholder"),
                  },
                  ...destinations,
                ]
          }
          searchLabel={
            options.length > 8 ? t("mailImport.targetAccountAria") : undefined
          }
          onChange={(value) => plan.assign(source.id, value)}
        />
      </div>
      {archive && (
        <NewArchiveFields
          creatingArchive={plan.creatingArchive}
          onCreateLocalArchive={plan.addArchive}
          onClose={plan.closeArchive}
        />
      )}
    </div>
  );
}
