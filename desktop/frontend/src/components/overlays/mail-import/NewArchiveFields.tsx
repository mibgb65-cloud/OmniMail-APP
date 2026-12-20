import { useState } from "react";
import { useI18n } from "../../../i18n";
import { Button } from "../../ui/button";
import { Input } from "../../ui/input";
import { Label } from "../../ui/label";

export function NewArchiveFields({
  creatingArchive,
  onCreateLocalArchive,
  onClose,
}: {
  creatingArchive: boolean;
  onCreateLocalArchive: (name: string, email: string) => Promise<boolean>;
  onClose: () => void;
}) {
  const { t } = useI18n();
  const [archiveName, setArchiveName] = useState("");
  const [archiveEmail, setArchiveEmail] = useState("");
  const handleCreate = async () => {
    if (await onCreateLocalArchive(archiveName, archiveEmail)) onClose();
  };
  return (
    <div className="mail-import-archive-box">
      <div className="mail-import-grid">
        <Label className="mail-import-field text-xs text-muted">
          <span>{t("mailImport.localArchiveNameLabel")}</span>
          <Input
            maxLength={24}
            value={archiveName}
            onChange={(e) => setArchiveName(e.target.value)}
            placeholder={t("mailImport.localArchiveNamePlaceholder")}
          />
        </Label>
        <Label className="mail-import-field text-xs text-muted">
          <span>{t("mailImport.localArchiveEmailLabel")}</span>
          <Input
            maxLength={160}
            value={archiveEmail}
            onChange={(e) => setArchiveEmail(e.target.value)}
            placeholder={t("mailImport.localArchiveEmailPlaceholder")}
          />
        </Label>
      </div>
      <div className="row" style={{ gap: 8 }}>
        <Button
          size="sm"
          disabled={creatingArchive || !archiveName.trim()}
          onClick={() => void handleCreate()}
        >
          {t("mailImport.localArchiveCreateBtn")}
        </Button>
        <Button variant="ghost" size="sm" onClick={() => onClose()}>
          {t("mailImport.localArchiveCancelBtn")}
        </Button>
      </div>
    </div>
  );
}
