import { useState } from "react";
import { useI18n } from "../../i18n";
import { parseBackendError } from "../../services/errorParser";
import { useApp } from "../../state/AppContext";
import {
  canUseFolders,
  canManageFolders,
  folderPath,
  type CloudFolder,
} from "../../state/cloudFolders";
import { Button } from "../ui/button";
import { Input } from "../ui/input";
import { Label } from "../ui/label";
import { Checkbox } from "../common/Checkbox";
import { FolderLocation } from "./FolderLocation";
import { ModalShell } from "../common/ModalShell";

interface CreateProps {
  accountId?: string;
  parentId?: string;
  onlineOnly?: boolean;
  onCancel?: () => void;
  onCreated?: (f: CloudFolder) => void;
}

export function CreateFolderModal({
  accountId,
  parentId,
  onlineOnly = false,
  onCancel,
  onCreated,
}: CreateProps) {
  const { workspace, toastStore } = useApp();
  const { t } = useI18n();
  const accounts = workspace.accounts.filter((a) =>
    onlineOnly ? canUseFolders(a) : canManageFolders(a, workspace.folders),
  );
  const [account, setAccount] = useState(
    accountId ??
      accounts.find((acc) => acc.isDefault)?.id ??
      accounts[0]?.id ??
      "",
  );
  const [parent, setParent] = useState(parentId ?? "");
  const [preferLocal, setPreferLocal] = useState(false);
  const [localParent, setLocalParent] = useState(() =>
    Boolean(workspace.folders?.find((f) => f.id === parentId)?.localOnly),
  );
  const [name, setName] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const close = onCancel ?? (() => workspace.setOverlay({ type: "none" }));
  const folders = (workspace.folders ?? []).filter(
    (f) =>
      f.accountId === account && (f.present || (!onlineOnly && f.localOnly)),
  );
  const base = folders.find((f) => f.id === parent);
  const selectedAccount = accounts.find((a) => a.id === account);
  const online = selectedAccount && canUseFolders(selectedAccount);
  const localOnly =
    !onlineOnly && (parent ? localParent : preferLocal || !online);
  const stale = Boolean(
    parent && (!base?.canCreate || Boolean(base.localOnly) !== localParent),
  );
  const trimmed = name.trim();
  const path = base ? base.path + base.delimiter + trimmed : trimmed;
  const invalid =
    /[\\/*%]/.test(trimmed) ||
    Boolean(base?.delimiter && trimmed.includes(base.delimiter));
  const duplicate = folders.some(
    (f) => f.path.toLowerCase() === path.toLowerCase(),
  );
  const warning = stale
    ? t("folders.unavailable")
    : invalid
      ? t("folders.badName")
      : duplicate
        ? t("folders.duplicate")
        : error;
  const ready =
    trimmed && selectedAccount && !busy && !invalid && !duplicate && !stale;
  async function save() {
    if (!ready) return;
    setBusy(true);
    setError("");
    try {
      const folder = await workspace.createFolder(
        account,
        parent,
        trimmed,
        localOnly,
      );
      if (!folder) return;
      toastStore.pushToast({
        tone: "success",
        title: t("folders.created", { name: folderPath(folder) }),
      });
      if (onCreated) onCreated(folder);
      else close();
    } catch (e) {
      setError(parseBackendError(e).message);
      setBusy(false);
      workspace.reloadFolders();
    }
  }
  return (
    <ModalShell
      maxWidth={436}
      heading={t(parent ? "folders.sub" : "folders.new")}
      subtitle={t(localOnly ? "folders.localHint" : "folders.createHint")}
      onClose={() => {
        if (!busy) close();
      }}
      footer={
        <div className="folder-actions">
          <Button disabled={busy} variant="secondary" onClick={close}>
            {t("common.cancel")}
          </Button>
          <Button type="submit" form="folder-create" disabled={!ready}>
            {t(busy ? "folders.creating" : "folders.create")}
          </Button>
        </div>
      }
    >
      <form
        id="folder-create"
        className="folder-form"
        onSubmit={(e) => {
          e.preventDefault();
          void save();
        }}
      >
        <FolderLocation
          accounts={accounts}
          folders={folders}
          account={account}
          parent={parent}
          busy={busy}
          locked={Boolean(onCreated && accountId)}
          onAccount={(id) => {
            setAccount(id);
            setParent("");
            setLocalParent(false);
            setError("");
          }}
          onParent={(id) => {
            setParent(id);
            setLocalParent(
              Boolean(folders.find((f) => f.id === id)?.localOnly),
            );
            setError("");
          }}
        />
        <div className="folder-name">
          <Label className="text-xs text-muted" htmlFor="folder-name">
            {t("folders.name")}
          </Label>
          <Input
            id="folder-name"
            autoFocus
            disabled={busy}
            value={name}
            maxLength={100}
            placeholder={t("folders.nameHint")}
            onChange={(e) => {
              setName(e.target.value);
              setError("");
            }}
            aria-invalid={Boolean(warning)}
          />
          {warning && (
            <div role="alert" className="filing-error">
              {warning}
            </div>
          )}
        </div>
        {!onlineOnly && online && !parent && (
          <Checkbox
            checked={preferLocal}
            disabled={busy}
            ariaLabel={t("folders.localOnly")}
            onChange={(value) => {
              setPreferLocal(value);
              setError("");
            }}
          >
            {t("folders.localOnly")}
          </Checkbox>
        )}
      </form>
    </ModalShell>
  );
}
