import { Input } from "../ui/input";
import { Label } from "../ui/label";
import { useI18n } from "../../i18n";
import { PasswordInput } from "../common/PasswordInput";

export function ImapServerFields({
  imapHost,
  imapPort,
  smtpHost,
  smtpPort,
  newSecret,
  onImapHostChange,
  onImapPortChange,
  onSmtpHostChange,
  onSmtpPortChange,
  onSecretChange,
}: {
  imapHost: string;
  imapPort: string;
  smtpHost: string;
  smtpPort: string;
  newSecret: string;
  onImapHostChange: (next: string) => void;
  onImapPortChange: (next: string) => void;
  onSmtpHostChange: (next: string) => void;
  onSmtpPortChange: (next: string) => void;
  onSecretChange: (next: string) => void;
}) {
  const { t } = useI18n();
  return (
    <>
      <div style={{ display: "grid", gridTemplateColumns: "2fr 1fr", gap: 10 }}>
        <div>
          <Label className="text-xs text-muted">
            {t("overlays.serverImapHostLabel")}
          </Label>
          <Input
            style={{ marginTop: 4 }}
            value={imapHost}
            onChange={(e) => onImapHostChange(e.target.value)}
          />
        </div>
        <div>
          <Label className="text-xs text-muted">
            {t("overlays.serverImapPortLabel")}
          </Label>
          <Input
            style={{ marginTop: 4 }}
            value={imapPort}
            onChange={(e) => onImapPortChange(e.target.value)}
          />
        </div>
      </div>
      <div style={{ display: "grid", gridTemplateColumns: "2fr 1fr", gap: 10 }}>
        <div>
          <Label className="text-xs text-muted">
            {t("overlays.serverSmtpHostLabel")}
          </Label>
          <Input
            style={{ marginTop: 4 }}
            value={smtpHost}
            onChange={(e) => onSmtpHostChange(e.target.value)}
          />
        </div>
        <div>
          <Label className="text-xs text-muted">
            {t("overlays.serverSmtpPortLabel")}
          </Label>
          <Input
            style={{ marginTop: 4 }}
            value={smtpPort}
            onChange={(e) => onSmtpPortChange(e.target.value)}
          />
        </div>
      </div>
      <div>
        <Label className="text-xs text-muted">
          {t("overlays.serverUpdatePwdLabel")}
        </Label>
        <PasswordInput
          style={{ marginTop: 4 }}
          value={newSecret}
          onChange={onSecretChange}
          placeholder={t("overlays.serverKeepPwdPlaceholder")}
          ariaLabel={t("overlays.serverUpdatePwdAria")}
        />
      </div>
    </>
  );
}
