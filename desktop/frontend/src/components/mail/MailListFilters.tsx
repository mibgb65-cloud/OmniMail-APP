import type { CSSProperties } from "react";
import { Button } from "../ui/button";
import { useApp } from "../../state/AppContext";
import { useI18n } from "../../i18n";
import type { MailFilterTab } from "../../types/mail";

export function MailListFilters({
  showUnread,
  badgeCount,
}: {
  showUnread: boolean;
  badgeCount: number;
}) {
  const { mailStore } = useApp();
  const { filterTab } = mailStore;
  const { t } = useI18n();
  const tabs: Array<{ id: MailFilterTab; label: string }> = [
    { id: "all", label: t("mailList.tabAll") },
  ];
  if (showUnread)
    tabs.push({
      id: "unread",
      label:
        badgeCount <= 0
          ? t("mailList.tabUnread")
          : t("mailList.tabUnreadCount", { count: badgeCount }),
    });
  tabs.push(
    { id: "starred", label: t("mailList.tabStarred") },
    { id: "attachments", label: t("mailList.tabFiles") },
  );
  const activeTabIdx = Math.max(
    0,
    tabs.findIndex((item) => item.id === filterTab),
  );

  return (
    <div
      className="filter-tabs segmented"
      role="tablist"
      style={
        {
          "--active-tab-idx": activeTabIdx,
          "--tab-count": tabs.length,
        } as CSSProperties
      }
    >
      <span className="filter-tabs-indicator" aria-hidden="true" />
      {tabs.map((tab) => (
        <Button
          variant="plain"
          key={tab.id}
          role="tab"
          aria-selected={filterTab === tab.id}
          className={`filter-tab ${filterTab === tab.id ? "active" : ""}`}
          onClick={() => mailStore.setFilterTab(tab.id)}
        >
          {tab.id === "unread" && badgeCount > 0 ? (
            <>
              {t("mailList.tabUnread")}
              <span className="list-tab-count">
                {tab.label.slice(t("mailList.tabUnread").length)}
              </span>
            </>
          ) : (
            tab.label
          )}
        </Button>
      ))}
    </div>
  );
}
