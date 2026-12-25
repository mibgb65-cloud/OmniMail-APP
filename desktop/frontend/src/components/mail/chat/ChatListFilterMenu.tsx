import { Button } from "../../ui/button";
import { useEffect, useRef, useState } from "react";
import { useI18n } from "../../../i18n";
import type { ChatConversationList, ChatTabId } from "../../../types/chat";
import { Icon } from "../../common/Icon";
import { Tooltip } from "../../common/Tooltip";

export function ChatListFilterMenu({
  listData,
  activeTab,
  unreadOnly,
  unreadTotal,
  onSelectTab,
  onToggleUnread,
  onResetAll,
}: {
  listData: ChatConversationList;
  activeTab: ChatTabId;
  unreadOnly: boolean;
  unreadTotal: number;
  onSelectTab: (tab: ChatTabId) => void;
  onToggleUnread: () => void;
  onResetAll: () => void;
}) {
  const { t } = useI18n();
  const [menuOpen, setMenuOpen] = useState(false);
  const menuRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    if (!menuOpen) return;
    const onDocDown = (e: MouseEvent) => {
      if (menuRef.current && !menuRef.current.contains(e.target as Node)) {
        setMenuOpen(false);
      }
    };
    document.addEventListener("mousedown", onDocDown);
    return () => document.removeEventListener("mousedown", onDocDown);
  }, [menuOpen]);

  const totalConvCount =
    listData.directCount + listData.groupCount + listData.automatedCount;
  const peopleCount = listData.directCount + listData.groupCount;
  const isFiltered = unreadOnly || activeTab !== "all";

  return (
    <div
      ref={menuRef}
      className="chat-filter-menu-anchor"
      onKeyDown={(event) => {
        if (menuOpen && event.key === "Escape") {
          event.preventDefault();
          event.stopPropagation();
          setMenuOpen(false);
          menuRef.current?.querySelector("button")?.focus();
        }
      }}
    >
      <Tooltip label={t("chat.filterMenuTip")}>
        <Button
          variant="icon"
          aria-haspopup="menu"
          className={`list-head-icon-btn${isFiltered ? " is-active" : ""}`}
          onClick={() => setMenuOpen((v) => !v)}
          aria-label={t("chat.filterMenuTip")}
          aria-expanded={menuOpen}
        >
          <Icon name="filter" size={13} />
        </Button>
      </Tooltip>
      {menuOpen && (
        <div className="chat-filter-popover floating-surface" role="menu">
          <Button
            variant="plain"
            role="menuitemradio"
            aria-checked={activeTab === "all" && !unreadOnly}
            className={`chat-filter-menu-item${activeTab === "all" && !unreadOnly ? " is-active" : ""}`}
            onClick={() => {
              onResetAll();
              setMenuOpen(false);
            }}
          >
            <span>{t("chat.filterAll")}</span>
            <span className="chat-filter-menu-count">{totalConvCount}</span>
          </Button>
          <Button
            variant="plain"
            role="menuitemcheckbox"
            aria-checked={unreadOnly}
            className={`chat-filter-menu-item${unreadOnly ? " is-active" : ""}`}
            onClick={() => {
              onToggleUnread();
              setMenuOpen(false);
            }}
          >
            <span>{t("chat.filterUnread")}</span>
            <span className="chat-filter-menu-count">{unreadTotal}</span>
          </Button>
          <Button
            variant="plain"
            role="menuitemradio"
            aria-checked={activeTab === "people"}
            className={`chat-filter-menu-item${activeTab === "people" ? " is-active" : ""}`}
            onClick={() => {
              onSelectTab("people");
              setMenuOpen(false);
            }}
          >
            <span>{t("chat.filterPeople")}</span>
            <span className="chat-filter-menu-count">{peopleCount}</span>
          </Button>
          <Button
            variant="plain"
            role="menuitemradio"
            aria-checked={activeTab === "automated"}
            className={`chat-filter-menu-item${activeTab === "automated" ? " is-active" : ""}`}
            onClick={() => {
              onSelectTab("automated");
              setMenuOpen(false);
            }}
          >
            <span>{t("chat.filterAutomated")}</span>
            <span className="chat-filter-menu-count">
              {listData.automatedCount}
            </span>
          </Button>
        </div>
      )}
    </div>
  );
}
