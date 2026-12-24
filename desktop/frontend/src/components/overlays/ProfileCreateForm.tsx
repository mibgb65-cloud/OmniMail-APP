import { Button } from "../ui/button";
import { Input } from "../ui/input";
import { Label } from "../ui/label";
import { useI18n } from "../../i18n";
import { PasswordInput } from "../common/PasswordInput";
import { SettingsGroup } from "../settings/SettingsGroup";

export interface CreateProfileFormValues {
  name: string;
  pin: string;
  customDir: string;
}

export function ProfileCreateForm({
  val,
  onChange,
  onPickDir,
}: {
  val: CreateProfileFormValues;
  onChange: (patch: Partial<CreateProfileFormValues>) => void;
  onPickDir: () => void;
}) {
  const { t } = useI18n();
  return (
    <div className="settings-stack">
      <Label className="space-field">
        {t("overlays.profNameLabel")}
        <Input
          autoFocus
          maxLength={40}
          value={val.name}
          onChange={(e) => onChange({ name: e.target.value })}
          placeholder={t("overlays.profNamePlaceholder")}
        />
      </Label>
      <SettingsGroup
        title={t("overlays.profMoreOptions")}
        defaultOpen={Boolean(val.pin || val.customDir)}
      >
        <div className="space-field">
          <span>{t("overlays.profOptionalPinLabel")}</span>
          <PasswordInput
            value={val.pin}
            maxLength={32}
            onChange={(pin) => onChange({ pin })}
            ariaLabel={t("overlays.profNewPinAria")}
            placeholder={t("overlays.profOptionalPinPlaceholder")}
          />
        </div>
        <div className="space-field">
          <Label htmlFor="space-directory">
            {t("overlays.profCustomDirLabel")}
          </Label>
          <div className="row space-directory">
            <Input
              id="space-directory"
              value={val.customDir}
              onChange={(e) => onChange({ customDir: e.target.value })}
              placeholder={t("overlays.profCustomDirPlaceholder")}
            />
            <Button variant="secondary" onClick={onPickDir}>
              {t("common.browse")}
            </Button>
          </div>
        </div>
      </SettingsGroup>
    </div>
  );
}
