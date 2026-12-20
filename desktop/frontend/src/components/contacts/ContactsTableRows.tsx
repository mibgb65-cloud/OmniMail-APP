import { useCallback, useState, type MouseEvent } from "react";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { useValuePresence } from "../../state/usePresence";
import type { ContactItem } from "../../types/workspace";
import { ActionMenu, type ActionMenuEntry } from "../common/ActionMenu";
import { FadeScroll } from "../common/scroll-fade/FadeScroll";
import { ContactTableRow } from "./ContactTableRow";
import { useVirtualRows } from "./useVirtualRows";

interface Props {
  contacts: ContactItem[];
  selectedId: string | null;
  onSelect: (id: string) => void;
}
export function ContactsTableRows({ contacts, selectedId, onSelect }: Props) {
  const { viewport, workspace, toastStore } = useApp();
  const { addBlacklist, toggleContactVip, setOverlay } = workspace;
  const { t } = useI18n();
  const [menu, setMenu] = useState<[ContactItem, number, number] | null>(null);
  const { rendered: active, closing } = useValuePresence(menu, 100);
  const compact = viewport === "compact";
  const virtual = useVirtualRows(contacts.length);

  const openMoreMenu = useCallback(
    (e: MouseEvent<HTMLButtonElement>, c: ContactItem) => {
      e.stopPropagation();
      const r = e.currentTarget.getBoundingClientRect();
      setMenu([c, r.right - 196, r.bottom + 6]);
    },
    [],
  );
  const openContext = useCallback(
    (e: MouseEvent<HTMLDivElement>, c: ContactItem) => {
      e.preventDefault();
      e.stopPropagation();
      setMenu([c, e.clientX, e.clientY]);
    },
    [],
  );

  const menuItems = (c: ContactItem): ActionMenuEntry[] => [
    {
      label: t("contacts.menuViewDetails"),
      icon: "users",
      onSelect: () => onSelect(c.id),
    },
    {
      label: t(c.vip ? "contacts.menuUnsetVip" : "contacts.menuSetVip"),
      icon: "star",
      onSelect: () => toggleContactVip(c.id),
    },
    {
      label: t("contacts.menuEditProfile"),
      icon: "edit",
      onSelect: () => setOverlay({ type: "contact-edit", contactId: c.id }),
    },
    { type: "divider" },
    {
      label: t("contacts.menuAddToBlacklist"),
      icon: "ban",
      danger: true,
      onSelect: () => {
        const target = c.email;
        const reason = t("contacts.blacklistQuickReason", { name: c.name });
        const addedAt = "2026-11-22";
        addBlacklist({
          target,
          kind: "address",
          reason,
          blockedCount: 0,
          addedAt,
        });
        const title = t("toasts.blockedEmail", { email: target });
        toastStore.pushToast({ tone: "warning", title });
      },
    },
  ];

  const orgCol = compact
    ? "contacts.colOrgGroupCompact"
    : "contacts.colCompanyTitle";
  const visible = contacts.slice(virtual.start, virtual.end);
  return (
    <>
      <div className="contacts-table-head">
        <span>{t("contacts.colContactEmail")}</span>
        <span>{t(orgCol)}</span>
        <span>{t("contacts.colSourceAccount")}</span>
        {!compact && <span>{t("contacts.colGroups")}</span>}
        <span>{t("contacts.colActivity")}</span>
        <span style={{ textAlign: "right" }}>{t("contacts.colActions")}</span>
      </div>
      <FadeScroll
        className="contacts-rows-scroll"
        label={t("contacts.rowsScrollLabel")}
        viewportProps={{ ref: virtual.viewportRef, onScroll: virtual.onScroll }}
      >
        {virtual.topHeight > 0 && (
          <div
            aria-hidden="true"
            style={{ height: virtual.topHeight, flexShrink: 0 }}
          />
        )}
        {visible.map((c) => (
          <ContactTableRow
            key={c.id}
            contact={c}
            selected={selectedId === c.id}
            compact={compact}
            onSelect={onSelect}
            onMoreMenu={openMoreMenu}
            onContextMenu={openContext}
          />
        ))}
        {virtual.bottomHeight > 0 && (
          <div
            aria-hidden="true"
            style={{ height: virtual.bottomHeight, flexShrink: 0 }}
          />
        )}
      </FadeScroll>
      {active && (
        <ActionMenu
          x={active[1]}
          y={active[2]}
          closing={closing}
          minWidth={198}
          onClose={() => setMenu(null)}
          items={menuItems(active[0])}
        />
      )}
    </>
  );
}
