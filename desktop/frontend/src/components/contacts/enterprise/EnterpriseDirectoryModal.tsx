import { useState } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { CustomSelect } from "../../common/CustomSelect";
import { ModalShell } from "../../common/ModalShell";
import { MailboxDirectory } from "./MailboxDirectory";
import { supportsDirectory } from "./mailbox";
import type { RecipientField } from "./recipients";

export interface DirectoryProps {
  draftId?: string;
  field?: RecipientField;
}

export function EnterpriseDirectoryModal({ draftId, field }: DirectoryProps) {
  const { workspace, composeStore, mailStore } = useApp();
  const { t } = useI18n();
  const accounts = draftId
    ? workspace.accounts
    : workspace.accounts.filter(supportsDirectory);
  const [profile] = useState(workspace.activeProfileId);
  const [accountId, setAccountId] = useState(() =>
    draftId
      ? composeStore.draft?.accountId
      : (accounts.find((a) => a.id === mailStore?.activeAccountId)?.id ??
        accounts.find((a) => a.isDefault)?.id ??
        accounts[0]?.id),
  );
  const account = accounts.find((a) => a.id === accountId);
  const stale =
    profile !== workspace.activeProfileId ||
    (draftId &&
      (composeStore.draft?.id !== draftId ||
        composeStore.draft.accountId !== accountId));
  const close = () => workspace.setOverlay({ type: "none" });
  const mailbox =
    account &&
    !stale &&
    (!draftId && accounts.length > 1 ? (
      <CustomSelect
        compact
        ariaLabel={t("enterprise.account")}
        value={account.id}
        options={accounts.map((a) => ({ label: a.email, value: a.id }))}
        onChange={setAccountId}
      />
    ) : (
      <span className="ed-mailbox truncate" title={account.email}>
        {account.email}
      </span>
    ));
  return (
    <ModalShell
      heading={t(draftId ? "enterprise.choose" : "enterprise.title")}
      maxWidth={1010}
      onClose={close}
      noPadding
      cardClassName="enterprise-modal"
      headerRight={mailbox}
    >
      {account && !stale ? (
        <MailboxDirectory
          key={account.id}
          accountId={account.id}
          enterprise={supportsDirectory(account)}
          draftId={draftId}
          field={field}
          close={close}
        />
      ) : (
        <div role="alert" className="ed-empty">
          {t(
            draftId || accounts.length
              ? "enterprise.stale"
              : "enterprise.emptyAccount",
          )}
        </div>
      )}
    </ModalShell>
  );
}
