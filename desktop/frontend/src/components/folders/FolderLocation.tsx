import { useI18n } from "../../i18n";
import { folderPath, type CloudFolder } from "../../state/cloudFolders";
import { isLocalArchiveAccount, type EmailAccount } from "../../types/account";
import { resolveSidebarAccountTitle } from "../../utils/accountDisplay";
import { CustomSelect } from "../common/CustomSelect";
import { Icon } from "../common/Icon";
import { ProviderIcon } from "../common/ProviderIcon";
import { RuleFieldRow } from "../overlays/RuleEditorFooter";

interface Props {
  accounts: EmailAccount[];
  folders: CloudFolder[];
  busy: boolean;
  locked: boolean;
  account: string;
  parent: string;
  onAccount: (id: string) => void;
  onParent: (id: string) => void;
}

export function FolderLocation({
  account,
  parent,
  accounts,
  folders,
  busy,
  locked,
  onAccount,
  onParent,
}: Props) {
  const { t, lang } = useI18n();
  return (
    <>
      <RuleFieldRow label={t("folders.account")}>
        <CustomSelect
          ariaLabel={t("folders.account")}
          value={account}
          fullWidth
          showSublabelInTrigger
          disabled={busy || locked}
          options={accounts.map((acc) => ({
            value: acc.id,
            label: resolveSidebarAccountTitle(acc, lang),
            sublabel: isLocalArchiveAccount(acc)
              ? t("mailImport.localArchiveBadge")
              : acc.email,
            icon: <ProviderIcon provider={acc.provider} size={17} />,
          }))}
          onChange={onAccount}
        />
      </RuleFieldRow>
      <RuleFieldRow label={t("folders.parent")}>
        <CustomSelect
          fullWidth
          value={parent}
          disabled={busy}
          ariaLabel={t("folders.parent")}
          options={[
            {
              value: "",
              label: t("folders.root"),
              icon: <Icon name="inbox" size={15} />,
            },
            ...folders
              .filter((f) => f.canCreate)
              .map((f) => ({
                value: f.id,
                label: folderPath(f),
                sublabel: f.localOnly ? t("folders.onDevice") : undefined,
                icon: <Icon name="folder" size={15} />,
              })),
          ]}
          onChange={onParent}
        />
      </RuleFieldRow>
    </>
  );
}
