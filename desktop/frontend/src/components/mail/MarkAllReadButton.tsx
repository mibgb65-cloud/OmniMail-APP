import { Button } from "../ui/button";
import { useApp } from "../../state/AppContext";
import { useI18n } from "../../i18n";
import { Icon } from "../common/Icon";
import { Tooltip } from "../common/Tooltip";
export function MarkAllReadButton({ busy }: { busy: boolean }) {
  const {
    scopeUnreadCount: count,
    requestCurrentMarkAllRead,
    markAllScopeLabel,
  } = useApp();
  const { t } = useI18n();
  const label = count
    ? `${markAllScopeLabel} · ${t("mailList.markAllReadCountTip", { count })}`
    : t("mailList.markAllReadEmptyTip");
  return (
    <Tooltip label={label} shortcut="Shift+Ctrl+A">
      <Button
        variant="iconOutline"
        className="list-head-icon-btn list-mark-all-btn"
        aria-label={label}
        disabled={!count || busy}
        onClick={requestCurrentMarkAllRead}
      >
        <Icon name="checkCheck" size={14} />
      </Button>
    </Tooltip>
  );
}
