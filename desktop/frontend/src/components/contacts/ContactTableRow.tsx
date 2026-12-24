import { Badge } from "../ui/badge";
import { Button } from "../ui/button";
import { memo, type MouseEvent } from "react";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import type { ContactItem } from "../../types/workspace";
import { Icon } from "../common/Icon";
import { Tooltip } from "../common/Tooltip";

interface Props {
  contact: ContactItem;
  selected: boolean;
  compact: boolean;
  onSelect: (id: string) => void;
  onMoreMenu: (e: MouseEvent<HTMLButtonElement>, c: ContactItem) => void;
  onContextMenu: (e: MouseEvent<HTMLDivElement>, c: ContactItem) => void;
}

export const ContactTableRow = memo(function ContactTableRow({
  contact: c,
  selected,
  compact,
  onSelect,
  onMoreMenu,
  onContextMenu,
}: Props) {
  const { composeStore } = useApp();
  const { isEn, t, formatTime, localizeGroup, localizeText } = useI18n();
  const moreTip = t("contacts.moreContactActionsTip");
  const role = localizeText(c.title);
  const grp =
    c.groups.map(localizeGroup).join(" / ") || t("contacts.defaultGroup");
  const rawTime =
    isEn && c.lastContactText.startsWith("最近 ")
      ? c.lastContactText.slice(3)
      : c.lastContactText;
  const avatarCls = `avatar avatar-${c.avatarTone}`;
  const rowCls = `contacts-table-row${selected ? " selected" : ""}`;
  return (
    <div
      className={rowCls}
      onClick={() => onSelect(c.id)}
      onContextMenu={(e) => onContextMenu(e, c)}
    >
      <div className="row" style={{ gap: 9, minWidth: 0 }}>
        <div className={avatarCls} style={{ width: 32, height: 32 }}>
          {c.avatarText}
        </div>
        <div style={{ minWidth: 0, flex: 1 }}>
          <div className="row" style={{ gap: 6, minWidth: 0 }}>
            <strong className="truncate">{c.name}</strong>
            {c.vip && <Badge variant="warning">VIP</Badge>}
          </div>
          <div className="text-xs text-muted truncate">{c.email}</div>
        </div>
      </div>
      <div style={{ minWidth: 0 }}>
        <div className="truncate" style={{ fontSize: 12, fontWeight: 600 }}>
          {localizeText(c.company)}
        </div>
        <div className="text-xs text-muted truncate">
          {compact ? `${role} · ${grp}` : role}
        </div>
      </div>
      <div style={{ minWidth: 0 }}>
        <Badge style={{ maxWidth: "100%", overflow: "hidden" }}>
          <span className="truncate">{localizeText(c.sourceTag)}</span>
        </Badge>
      </div>
      {!compact && (
        <div
          className="row"
          style={{ gap: 4, minWidth: 0, overflow: "hidden" }}
        >
          {c.groups.slice(0, 2).map((g) => (
            <Badge
              key={g}
              style={{ maxWidth: "100%", minWidth: 0, overflow: "hidden" }}
            >
              <span className="truncate">{localizeGroup(g)}</span>
            </Badge>
          ))}
        </div>
      )}
      <div style={{ minWidth: 0 }}>
        <div style={{ fontSize: 12, fontWeight: 600 }}>
          {t("contacts.mailCountText", { count: c.mailCount })}
        </div>
        <div className="text-xs text-muted truncate">{formatTime(rawTime)}</div>
      </div>
      <div className="row" style={{ justifyContent: "flex-end", gap: 5 }}>
        <Button
          variant="ghost"
          size="sm"
          style={{ height: 26, padding: "0 9px" }}
          onClick={(e) => {
            e.stopPropagation();
            composeStore.openNewCompose([`${c.name} <${c.email}>`]);
          }}
        >
          {t(compact ? "contacts.writeMailCompact" : "contacts.writeMailFull")}
        </Button>
        <Tooltip label={moreTip}>
          <Button
            variant="icon"
            style={{ width: 26, height: 26 }}
            aria-label={moreTip}
            onClick={(e) => onMoreMenu(e, c)}
          >
            <Icon name="more" size={13} />
          </Button>
        </Tooltip>
      </div>
    </div>
  );
});
