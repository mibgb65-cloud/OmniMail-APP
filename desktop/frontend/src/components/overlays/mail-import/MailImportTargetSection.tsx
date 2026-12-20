import { NewArchiveFields } from "./NewArchiveFields";
import type { MailImportScanSummary } from "../../../types/mailImport";
import { PSTOptions } from "./PSTOptions";
import { Button } from "../../ui/button";
import { Input } from "../../ui/input";
import { Label } from "../../ui/label";
import { useState } from "react";
import { useI18n } from "../../../i18n";
import type { EmailAccount } from "../../../types/account";
import { isLocalArchiveAccount } from "../../../types/account";
import { resolveSidebarAccountTitle } from "../../../utils/accountDisplay";
import { Checkbox } from "../../common/Checkbox";
import { CustomSelect } from "../../common/CustomSelect";
import { Icon } from "../../common/Icon";

export function MailImportTargetSection({
  accounts,
  summary,
  uploadPst,
  onUpload,
  accountId,
  folder,
  markAsRead,
  skipDuplicates,
  mapSubdirsToLabels,
  tagLabelName,
  creatingArchive,
  onAccountChange,
  onFolderChange,
  onMarkAsReadChange,
  onSkipDuplicatesChange,
  onMapSubdirsChange,
  onTagLabelChange,
  onCreateLocalArchive,
}: {
  accounts: EmailAccount[];
  summary: MailImportScanSummary | null;
  uploadPst: boolean;
  onUpload: (value: boolean) => void;
  accountId: string;
  folder: string;
  markAsRead: boolean;
  skipDuplicates: boolean;
  mapSubdirsToLabels: boolean;
  tagLabelName: string;
  creatingArchive: boolean;
  onAccountChange: (id: string) => void;
  onFolderChange: (folder: string) => void;
  onMarkAsReadChange: (v: boolean) => void;
  onSkipDuplicatesChange: (v: boolean) => void;
  onMapSubdirsChange: (v: boolean) => void;
  onTagLabelChange: (v: string) => void;
  onCreateLocalArchive: (name: string, email: string) => Promise<boolean>;
}) {
  const { lang, t } = useI18n();
  const [showNewArchive, setShowNewArchive] = useState(accounts.length === 0);

  const pstOnly = Boolean(
    summary?.pstCount && summary.pstCount === summary.totalFiles,
  );
  const accountOptions =
    accounts.length > 0
      ? accounts.map((acc) => ({
          value: acc.id,
          label: resolveSidebarAccountTitle(acc, lang),
          sublabel: isLocalArchiveAccount(acc)
            ? t("mailImport.localArchiveBadge")
            : acc.email,
        }))
      : [{ value: "", label: t("mailImport.targetAccountPlaceholder") }];

  return (
    <div className="settings-card mail-import-section">
      <div className="row-between">
        <strong style={{ fontSize: 13 }}>
          {t("mailImport.targetSectionTitle")}
        </strong>
        <Button
          variant="ghost"
          size="sm"
          onClick={() => setShowNewArchive((v) => !v)}
        >
          <Icon name="archive" size={14} />
          {t("mailImport.createLocalArchiveToggle")}
        </Button>
      </div>

      {accounts.length === 0 && (
        <div className="text-xs text-muted">
          {t("mailImport.noAccountHint")}
        </div>
      )}

      {showNewArchive && (
        <NewArchiveFields
          creatingArchive={creatingArchive}
          onCreateLocalArchive={onCreateLocalArchive}
          onClose={() => setShowNewArchive(false)}
        />
      )}
      <div className="mail-import-grid">
        <div className="mail-import-field">
          <span className="text-xs text-muted">
            {t("mailImport.targetAccountLabel")}
          </span>
          <CustomSelect
            fullWidth
            value={accountId}
            disabled={accounts.length === 0}
            ariaLabel={t("mailImport.targetAccountAria")}
            options={accountOptions}
            onChange={(val) => onAccountChange(String(val))}
          />
        </div>
        {pstOnly ? (
          <div className="mail-import-field">
            <span className="text-xs text-muted">
              {t("mailImport.pstLayout")}
            </span>
            <span className="mail-import-layout">
              <Icon name="folder" size={15} />
              {t("mailImport.pstHierarchy")}
            </span>
          </div>
        ) : (
          <div className="mail-import-field">
            <span className="text-xs text-muted">
              {t(
                summary?.pstCount
                  ? "mailImport.otherFolder"
                  : "mailImport.targetFolderLabel",
              )}
            </span>
            <CustomSelect
              fullWidth
              value={folder}
              ariaLabel={t("mailImport.targetFolderAria")}
              options={[
                { value: "archive", label: t("mailImport.folderArchive") },
                { value: "inbox", label: t("mailImport.folderInbox") },
                { value: "sent", label: t("mailImport.folderSent") },
              ]}
              onChange={(val) => onFolderChange(String(val))}
            />
          </div>
        )}
      </div>
      {Boolean(summary?.pstCount) && (
        <PSTOptions
          account={accounts.find((a) => a.id === accountId)}
          upload={uploadPst}
          onUpload={onUpload}
        />
      )}
      <Label className="mail-import-field text-xs text-muted">
        <span>{t("mailImport.extraTagLabel")}</span>
        <Input
          maxLength={30}
          value={tagLabelName}
          onChange={(e) => onTagLabelChange(e.target.value)}
          placeholder={t("mailImport.extraTagPlaceholder")}
        />
      </Label>

      <div className="mail-import-options">
        <Checkbox checked={markAsRead} onChange={onMarkAsReadChange}>
          {t("mailImport.markAsReadLabel")}
        </Checkbox>
        <Checkbox
          checked={uploadPst || skipDuplicates}
          disabled={uploadPst}
          onChange={onSkipDuplicatesChange}
        >
          {t("mailImport.skipDuplicatesLabel")}
        </Checkbox>
        {(!pstOnly || Boolean(summary?.subdirCount)) && (
          <Checkbox checked={mapSubdirsToLabels} onChange={onMapSubdirsChange}>
            {t("mailImport.mapSubdirsLabel")}
          </Checkbox>
        )}
      </div>
    </div>
  );
}
