import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { canManageFolders, folderAccountName } from "../../state/cloudFolders";
import { Button } from "../ui/button";
import { Icon } from "../common/Icon";
import { Tooltip } from "../common/Tooltip";
import { ModalShell } from "../common/ModalShell";
import { FolderBranch } from "./FolderBranch";
import { useAccountFolders } from "./useAccountFolders";

export function FolderRulesButton({
  showLabel = false,
}: {
  showLabel?: boolean;
}) {
  const { workspace } = useApp();
  const { t } = useI18n();
  return (
    <Tooltip label={t("folders.rules")}>
      <Button
        variant="plain"
        aria-label={t("folders.rules")}
        onClick={() => workspace.setOverlay({ type: "settings", tab: "rules" })}
        className="folder-tool"
      >
        <Icon name="adjustments" size={15} />
        {showLabel && t("folders.manage")}
      </Button>
    </Tooltip>
  );
}

export function FolderLoadStatus() {
  const { workspace } = useApp();
  const { t } = useI18n();
  if (workspace.foldersFailed) {
    return (
      <Button
        variant="plain"
        className="folder-note"
        onClick={workspace.reloadFolders}
      >
        {t("folders.loadFailed")} · {t("folders.retry")}
      </Button>
    );
  }
  return workspace.foldersLoading ? (
    <div
      className="folder-pending"
      aria-label={t("folders.title")}
      aria-busy="true"
    />
  ) : null;
}

export function FoldersModal() {
  const { workspace, mailStore } = useApp();
  const { t } = useI18n();
  const groups = useAccountFolders(workspace.folders);
  const accounts = workspace.accounts.filter(
    (a) => canManageFolders(a) || groups.has(a.id),
  );
  const current = accounts.find((a) => a.id === mailStore.activeAccountId);
  const canCreate = current
    ? canManageFolders(current, workspace.folders)
    : accounts.some((a) => canManageFolders(a, workspace.folders));
  const visible = (current ? [current] : accounts).filter((a) =>
    groups.has(a.id),
  );
  const close = () => workspace.setOverlay({ type: "none" });
  const create = () =>
    workspace.setOverlay({ type: "create-folder", accountId: current?.id });
  return (
    <ModalShell heading={t("folders.title")} maxWidth={420} onClose={close}>
      <section className="cloud-folders" aria-label={t("folders.title")}>
        <div className="folder-heading">
          {accounts.some((a) => a.protocol === "imap") && (
            <FolderRulesButton showLabel />
          )}
          {canCreate && (
            <Button variant="plain" onClick={create} className="folder-tool">
              <Icon name="plus" size={15} />
              {t("folders.new")}
            </Button>
          )}
        </div>
        <FolderLoadStatus />
        {!workspace.foldersLoading &&
          !workspace.foldersFailed &&
          !visible.length &&
          canCreate && (
            <Button className="folder-first" variant="plain" onClick={create}>
              <Icon name="folder" size={15} />
              {t("folders.new")}
            </Button>
          )}
        {visible.map((account) => (
          <div key={account.id}>
            {accounts.length > 1 && (
              <div
                className="folder-account truncate"
                title={folderAccountName(account)}
              >
                {folderAccountName(account)}
              </div>
            )}
            {groups.get(account.id)?.map((node) => (
              <FolderBranch
                key={node.folder.id}
                node={node}
                depth={0}
                onNavigate={close}
              />
            ))}
          </div>
        ))}
      </section>
    </ModalShell>
  );
}
