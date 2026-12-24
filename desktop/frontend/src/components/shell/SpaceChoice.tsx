import { useI18n } from "../../i18n";
import { Icon } from "../common/Icon";

export function SpaceMark({ label, color }: { label: string; color?: string }) {
  // 内置个人空间的旧默认色接近黑色，徽标随主题取色。
  const tint =
    color && /^#[a-f0-9]{6}$/i.test(color) && color.toLowerCase() !== "#141e2e"
      ? color
      : "var(--space-default-tint)";
  return (
    <span
      aria-hidden="true"
      className="space-symbol"
      style={{
        backgroundColor: `color-mix(in srgb, ${tint} 14%, var(--bg-sheet))`,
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
      <SpaceMark label={name} color={color} />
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
        {accounts !== undefined && (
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
      {current && <Icon name="check" className="space-check" size={14} />}
    </>
  );
}
