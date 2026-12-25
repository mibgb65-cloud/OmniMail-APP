import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { PasswordInput } from "../common/PasswordInput";
import { SpaceMark } from "../shell/SpaceChoice";

export function ProfileUnlockForm({
  targetId,
  pin,
  onChange,
  onSubmit,
}: {
  targetId: string;
  pin: string;
  onChange: (pin: string) => void;
  onSubmit?: () => void;
}) {
  const { workspace } = useApp();
  const { t, localizeText } = useI18n();
  const target = workspace.profiles.find((profile) => profile.id === targetId);
  const name = localizeText(target?.name ?? targetId);
  return (
    <form
      className="settings-stack"
      onSubmit={(event) => {
        event.preventDefault();
        onSubmit?.();
      }}
    >
      <div className="row space-unlock-target">
        <SpaceMark label={name} color={target?.color} />
        <span className="truncate" title={name}>
          {t("overlays.profTargetLabel", { name })}
        </span>
      </div>
      <PasswordInput
        autoFocus
        value={pin}
        onChange={onChange}
        placeholder={t("overlays.profPinPlaceholder")}
        ariaLabel={t("overlays.profPinAria")}
      />
    </form>
  );
}
