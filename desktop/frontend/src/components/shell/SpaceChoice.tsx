import { useI18n } from "../../i18n";
import { Icon } from "../common/Icon";

export function SpaceMark({ label, color }: { label: string; color?: string }) {
  const tint =
    color && /^#[a-f0-9]{6}$/i.test(color) ? color : "var(--brand-accent)";
  return (
    <span
      aria-hidden="true"
      className="space-symbol"
      style={{
        backgroundColor:
          "color-mix(in srgb, " + tint + " 16%, var(--bg-popover))",
      }}
    >
      {Array.from(label.trim())[0]?.toUpperCase() || (
        <Icon name="workspace" size={14} />
      )}
    </span>
  );
}

export function SpaceChoice({
  name,
  color,
  accounts,
  current,
  locked,
}: {
  name: string;
  color?: string;
  accounts?: number;
  current: boolean;
  locked: boolean;
}) {
  const { t, plural, isEn } = useI18n();
  return (
    <>
      {accounts !== undefined && <SpaceMark label={name} color={color} />}
      <span className="space-identity">
        <span
          className="truncate"
          onMouseEnter={({ currentTarget }) => {
            currentTarget.title =
              currentTarget.scrollWidth > currentTarget.clientWidth ? name : "";
          }}
        >
          {name}
        </span>
        {current && accounts !== undefined && (
          <small>
            {isEn
              ? plural(accounts, "account")
              : t("sidebar.workspaceAccounts", { count: accounts })}
          </small>
        )}
      </span>
      {locked && (
        <span
          className="space-lock"
          role="img"
          aria-label={t("overlays.profLocked")}
        >
          <Icon name="lock" size={14} />
        </span>
      )}
      {current && <Icon name="check" className="space-check" size={16} />}
    </>
  );
}
