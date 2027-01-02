import { useState } from "react";
import { useI18n } from "../../i18n";
import { parseBackendError } from "../../services/errorParser";
import { useApp } from "../../state/AppContext";
import {
  folderAccountName,
  folderName,
  folderPath,
} from "../../state/cloudFolders";
import { ModalShell } from "../common/ModalShell";
import { Button } from "../ui/button";
import { Input } from "../ui/input";
import { Label } from "../ui/label";

export function ManageFolderModal({
  folderId,
  remove,
}: {
  folderId: string;
  remove: boolean;
}) {
  const { workspace, mailStore, toastStore } = useApp();
  const { t } = useI18n();
  const [localOnly] = useState(() =>
    Boolean(workspace.folders.find((row) => row.id === folderId)?.localOnly),
  );
  const f = workspace.folders.find(
    (row) =>
      row.id === folderId &&
      row.selectable &&
      Boolean(row.localOnly) === localOnly,
  );
  const [value, setValue] = useState(f ? folderName(f) : "");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const close = () => workspace.setOverlay({ type: "none" });
  const name = value.trim();
  const invalid =
    !remove &&
    (/[\\/*%]/.test(name) ||
      Boolean(f?.delimiter && name.includes(f.delimiter)));
  const duplicate =
    f &&
    !remove &&
    workspace.folders.some(
      (other) =>
        other.accountId === f.accountId &&
        (other.present || other.localOnly) &&
        other.id !== f.id &&
        other.path.toLowerCase() ===
          (f.path.slice(0, -folderName(f).length) + name).toLowerCase(),
    );
  const inUse =
    remove &&
    (mailStore.mails.some((m) => m.folder === folderId) ||
      workspace.rules.some((r) => r.actionTarget === folderId));
  const warning = !f
    ? t("folders.unavailable")
    : inUse
      ? t("folders.blocked")
      : invalid
        ? t("folders.badName")
        : duplicate
          ? t("folders.duplicate")
          : error;
  const ready =
    f &&
    !busy &&
    !inUse &&
    !invalid &&
    !duplicate &&
    (remove || Boolean(name && name !== folderName(f)));
  async function save() {
    if (!ready || !f) return;
    setBusy(true);
    try {
      await workspace.manageFolder(f, name, remove);
      if (remove && mailStore.activeFolder === folderId)
        mailStore.selectFolder("inbox");
      close();
      toastStore.pushToast({
        tone: "success",
        title: t(remove ? "folders.removed" : "folders.renamed"),
      });
    } catch (err) {
      setError(parseBackendError(err).message);
      workspace.reloadFolders();
      setBusy(false);
    }
  }
  const account = workspace.accounts.find((a) => a.id === f?.accountId);
  return (
    <ModalShell
      heading={t(remove ? "folders.remove" : "folders.rename")}
      subtitle={account && folderAccountName(account)}
      maxWidth={420}
      onClose={() => {
        if (!busy) close();
      }}
      footer={
        <div className="folder-actions">
          <Button variant="secondary" onClick={close} disabled={busy}>
            {t("common.cancel")}
          </Button>
          <Button
            variant={remove ? "destructive" : "default"}
            disabled={!ready}
            type="submit"
            form="manage-folder"
          >
            {t(remove ? "common.delete" : "folders.save")}
          </Button>
        </div>
      }
    >
      <form
        className="folder-form"
        id="manage-folder"
        onSubmit={(e) => {
          e.preventDefault();
          void save();
        }}
      >
        {f &&
          (remove ? (
            <p className="filing-summary">
              {t(
                f.localOnly
                  ? "folders.confirmRemoveLocal"
                  : "folders.confirmRemove",
                { path: folderPath(f) },
              )}
            </p>
          ) : (
            <div className="folder-name">
              <Label htmlFor="change-name" className="text-xs text-muted">
                {folderPath(f)}
              </Label>
              <Input
                id="change-name"
                autoFocus
                value={value}
                maxLength={100}
                disabled={busy}
                onChange={(e) => {
                  setValue(e.target.value);
                  setError("");
                }}
              />
            </div>
          ))}
        {warning && (
          <div className="filing-error" role="alert">
            {warning}
          </div>
        )}
      </form>
    </ModalShell>
  );
}
