import { useI18n } from "../../../i18n";
import {
  isLocalArchiveAccount,
  type EmailAccount,
} from "../../../types/account";
import { Checkbox } from "../../common/Checkbox";

export function PSTOptions({
  account,
  upload,
  onUpload,
}: {
  account?: EmailAccount;
  upload: boolean;
  onUpload: (value: boolean) => void;
}) {
  const { t } = useI18n();
  const available =
    account?.protocol === "imap" && !isLocalArchiveAccount(account);
  const title = t("mailImport.uploadPst");
  return (
    <div className="mail-import-pst" data-upload={upload}>
      {available && (
        <Checkbox checked={upload} onChange={onUpload} ariaLabel={title}>
          {title}
        </Checkbox>
      )}
      <span className="text-xs text-muted">
        {!available
          ? t("mailImport.pstLocal")
          : upload
            ? t("mailImport.uploadScope", { email: account.email })
            : t("mailImport.pstHint")}
      </span>
    </div>
  );
}
