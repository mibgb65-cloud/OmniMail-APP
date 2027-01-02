import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { folderPath } from "../../../state/cloudFolders";
import { CustomSelect } from "../../common/CustomSelect";

interface Props {
  accountId: string;
  value: string;
  onChange: (folder: string) => void;
}

export function ImportFolderSelect({ accountId, value, onChange }: Props) {
  const { workspace } = useApp();
  const { t } = useI18n();
  const folders = (workspace.folders ?? []).filter(
    (f) =>
      f.accountId === accountId && f.selectable && (f.localOnly || f.present),
  );
  return (
    <CustomSelect
      fullWidth
      value={value}
      ariaLabel={t("mailImport.targetFolderAria")}
      options={[
        { value: "auto", label: t("mailImport.keepFolders") },
        { value: "inbox", label: t("mailImport.folderInbox") },
        { value: "sent", label: t("mailImport.folderSent") },
        { value: "drafts", label: t("sidebar.drafts") },
        { value: "archive", label: t("mailImport.folderArchive") },
        { value: "spam", label: t("sidebar.spam") },
        { value: "trash", label: t("sidebar.trash") },
        ...folders.map((f) => ({
          value: f.id,
          label: folderPath(f),
          sublabel: f.localOnly ? t("folders.onDevice") : undefined,
        })),
      ]}
      onChange={onChange}
    />
  );
}
