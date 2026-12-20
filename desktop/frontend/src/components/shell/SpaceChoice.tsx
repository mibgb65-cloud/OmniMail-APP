import { useI18n } from "../../i18n";
import { Icon } from "../common/Icon";

export function SpaceMark({
  label,
  color,
  badge,
  className = "space-avatar space-avatar-trigger",
}: {
  label: string;
  color?: string;
  badge?: string;
  className?: string;
}) {
  const text =
    badge?.trim() ||
    Array.from(label.trim())[0]?.toUpperCase() ||
    Array.from(label.trim())[0] ||
    "·";
  return (
    <span
      aria-hidden="true"
      className={className}
      style={{ background: color || "#141E2E" }}
    >
      {text}
    </span>
  );
}

export function SpaceChoice({
  name,
  color,
  badge,
  accounts,
  current,
  locked,
}: {
  name: string;
  color?: string;
  badge?: string;
  accounts?: number;
  current: boolean;
  locked: boolean;
}) {
  const { t, plural, isEn } = useI18n();
  const fallbackBadge = Array.from(name.trim())[0] || "·";
  return (
    <>
      <span
        className="space-avatar"
        style={{ background: color || "#141E2E" }}
        aria-hidden="true"
      >
        {badge?.trim() || fallbackBadge}
      </span>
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
