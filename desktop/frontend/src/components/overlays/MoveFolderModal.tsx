import { useState } from "react";
import {
  folderPath,
  canManageFolders,
  folderAccountName,
} from "../../state/cloudFolders";
import { Input } from "../ui/input";
import { useFiling } from "../folders/useFiling";
import { CreateFolderModal } from "../folders/CreateFolderModal";
import { Button } from "../ui/button";
import { useI18n, type TranslationKey } from "../../i18n";
import { useApp } from "../../state/AppContext";
import type { FolderId } from "../../types/mail";
import { Icon, type IconName } from "../common/Icon";
import { ModalShell } from "../common/ModalShell";

const TARGET_FOLDERS: Array<{
  id: FolderId;
  labelKey: TranslationKey;
  icon: IconName;
}> = [
  { id: "inbox", labelKey: "sidebar.unifiedInbox", icon: "inbox" },
  { id: "sent", labelKey: "sidebar.sent", icon: "send" },
  { id: "archive", labelKey: "sidebar.archive", icon: "archive" },
  { id: "spam", labelKey: "sidebar.spam", icon: "spam" },
  { id: "trash", labelKey: "sidebar.trash", icon: "trash" },
];

const DRAFT_RESTORE_FOLDER: {
  id: FolderId;
  labelKey: TranslationKey;
  icon: IconName;
} = { id: "drafts", labelKey: "sidebar.drafts", icon: "documentText" };

export function MoveFolderModal({ mailIds }: { mailIds: string[] }) {
  const { workspace, mailStore } = useApp();
  const { t } = useI18n();
  const { move } = useFiling();
  const [search, setSearch] = useState("");
  const [creating, setCreating] = useState(false);
  const [pending, setPending] = useState(false);
  const selection = new Set(mailIds);
  const items = mailStore.mails.filter((m) => selection.has(m.id));
  const scope = new Set(items.map((m) => m.accountId));
  const account =
    items.length === mailIds.length && scope.size === 1
      ? workspace.accounts.find(
          (a) =>
            a.id === items[0]?.accountId &&
            canManageFolders(a, workspace.folders),
        )
      : undefined;
  const folders = (workspace.folders ?? []).filter(
    (f) =>
      f.accountId === account?.id && f.selectable && (f.present || f.localOnly),
  );
  const matches = (label: string) =>
    label.toLowerCase().includes(search.trim().toLowerCase());
  const filtered = folders.filter((f) => matches(folderPath(f)));
  const isLocalDraftBatch =
    mailIds.length > 0 && mailIds.every((id) => id.startsWith("draftmsg-"));
  const targets = isLocalDraftBatch
    ? [DRAFT_RESTORE_FOLDER, ...TARGET_FOLDERS]
    : TARGET_FOLDERS;
  const standard = targets.filter((it) => matches(t(it.labelKey)));
  function close() {
    workspace.setOverlay({ type: "none" });
  }
  async function choose(id: FolderId, label: string) {
    if (pending) return;
    setPending(true);
    if (await move(mailIds, id, label, account?.id)) close();
    else setPending(false);
  }
  if (creating && account)
    return (
      <CreateFolderModal
        accountId={account.id}
        onCancel={() => setCreating(false)}
        onCreated={(f) => {
          setCreating(false);
          setSearch("");
          void choose(f.id, folderPath(f));
        }}
      />
    );
  function choice(id: FolderId, label: string, icon: IconName) {
    const current = items.length > 0 && items.every((m) => m.folder === id);
    return (
      <Button
        key={id}
        variant="plain"
        className="filing-choice"
        title={label}
        disabled={pending || current}
        onClick={() => void choose(id, label)}
      >
        <Icon name={icon} size={16} />
        <span className="truncate">{label}</span>
        <Icon name={current ? "check" : "chevronRight"} size={14} />
      </Button>
    );
  }
  return (
    <ModalShell
      heading={t("overlays.moveHeading")}
      subtitle={t("overlays.moveSubtitle", { count: mailIds.length })}
      maxWidth={444}
      onClose={() => {
        if (!pending) close();
      }}
    >
      {folders.length > 0 && (
        <Input
          autoFocus
          value={search}
          aria-label={t("folders.find")}
          placeholder={t("folders.find")}
          onChange={(e) => setSearch(e.target.value)}
        />
      )}
      <div className="filing-list">
        {account && (
          <div className="filing-head">
            <span
              className="truncate filing-muted"
              title={folderAccountName(account)}
            >
              {folderAccountName(account)}
            </span>
            <Button
              variant="plain"
              disabled={pending}
              className="filing-add"
              onClick={() => setCreating(true)}
            >
              <Icon name="plus" size={15} />
              {t("folders.new")}
            </Button>
          </div>
        )}
        {scope.size > 1 && (
          <div className="filing-muted">{t("folders.mixed")}</div>
        )}
        {filtered.map((f) =>
          choice(
            f.id,
            folderPath(f) + (f.localOnly ? " · " + t("folders.onDevice") : ""),
            "folder",
          ),
        )}
        {filtered.length > 0 && standard.length > 0 && (
          <div className="filing-separator" />
        )}
        {standard.map((f) => choice(f.id, t(f.labelKey), f.icon))}
        {!filtered.length && !standard.length && (
          <div className="filing-muted">{t("folders.emptySearch")}</div>
        )}
      </div>
    </ModalShell>
  );
}
