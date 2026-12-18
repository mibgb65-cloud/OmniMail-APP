import { useState } from "react";
import { useI18n } from "../../i18n";
import { parseBackendError } from "../../services/errorParser";
import { useApp } from "../../state/AppContext";
import {
  canUseFolders,
  folderPath,
  type CloudFolder,
} from "../../state/cloudFolders";
import { resolveSidebarAccountTitle } from "../../utils/accountDisplay";
import { Button } from "../ui/button";
import { Input } from "../ui/input";
import { Label } from "../ui/label";
import { CustomSelect } from "../common/CustomSelect";
import { Icon } from "../common/Icon";
import { ModalShell } from "../common/ModalShell";
import { ProviderIcon } from "../common/ProviderIcon";
import { RuleFieldRow } from "../overlays/RuleEditorFooter";

interface CreateProps {
  accountId?: string;
  parentId?: string;
  onCancel?: () => void;
  onCreated?: (f: CloudFolder) => void;
}

export function CreateFolderModal({
  accountId,
  parentId,
  onCancel,
  onCreated,
}: CreateProps) {
  const { workspace, toastStore } = useApp();
  const { t, lang } = useI18n();
  const accounts = workspace.accounts.filter(canUseFolders);
  const [account, setAccount] = useState(
    accountId ??
      accounts.find((acc) => acc.isDefault)?.id ??
      accounts[0]?.id ??
      "",
  );
  const [parent, setParent] = useState(parentId ?? "");
  const [name, setName] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const close = onCancel ?? (() => workspace.setOverlay({ type: "none" }));
  const folders = (workspace.folders ?? []).filter(
    (f) => f.accountId === account && f.present,
  );
  const base = folders.find((f) => f.id === parent);
  const trimmed = name.trim();
  const path = base ? base.path + base.delimiter + trimmed : trimmed;
  const invalid =
    /[\\/*%]/.test(trimmed) ||
    Boolean(base?.delimiter && trimmed.includes(base.delimiter));
  const duplicate = folders.some(
    (f) => f.path.toLowerCase() === path.toLowerCase(),
  );
  const warning = invalid
    ? t("folders.badName")
    : duplicate
      ? t("folders.duplicate")
      : error;
  const ready = Boolean(
    trimmed &&
    account &&
    !busy &&
    !invalid &&
    !duplicate &&
    (!parent || base?.canCreate),
  );
  async function save() {
    if (!ready) return;
    setBusy(true);
    try {
      const folder = await workspace.createFolder(account, parent, trimmed);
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
      subtitle={t("folders.createHint")}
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
        <RuleFieldRow label={t("folders.account")}>
          <CustomSelect
            ariaLabel={t("folders.account")}
            value={account}
            fullWidth
            showSublabelInTrigger
            disabled={busy || Boolean(onCreated && accountId)}
            options={accounts.map((acc) => ({
              value: acc.id,
              label: resolveSidebarAccountTitle(acc, lang),
              sublabel: acc.email,
              icon: <ProviderIcon provider={acc.provider} size={17} />,
            }))}
            onChange={(id) => {
              setAccount(id);
              setParent("");
              setError("");
            }}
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
                  icon: <Icon name="folder" size={15} />,
                })),
            ]}
            onChange={(id) => {
              setParent(id);
              setError("");
            }}
          />
        </RuleFieldRow>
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
      </form>
    </ModalShell>
  );
}
