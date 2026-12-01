import type { CSSProperties } from "react";
import { isSyncLabelActive, useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { useChatView } from "../../../state/ChatViewContext";
import type { ChatTabId } from "../../../types/chat";
import { Icon } from "../../common/Icon";
import { Tooltip } from "../../common/Tooltip";
import { ChatConversationRow } from "./ChatConversationRow";
import { ChatVipStrip } from "./ChatVipStrip";
import { MarkAllReadButton } from "../MarkAllReadButton";

export function ChatListPane({
  readOnlyExit = false,
}: {
  readOnlyExit?: boolean;
}) {
  const { t } = useI18n();
  const { viewport, workspace, triggerSyncAll } = useApp();
  const chat = useChatView();
  const {
    listData,
    activeTab,
    setActiveTab,
    selectedPeerKey,
    openConversation,
  } = chat;

  const isCompact = viewport === "compact";
  const isBusy =
    chat.loadingList ||
    isSyncLabelActive(workspace.syncLabel) ||
    workspace.accounts.some((a) => a.status === "syncing");

  const unreadTotal = listData.items.reduce(
    (acc, it) => acc + it.unreadCount,
    0,
  );
  const tabs: Array<{ id: ChatTabId; label: string; count: number }> = [
    { id: "direct", label: t("chat.tabDirect"), count: listData.directCount },
    { id: "group", label: t("chat.tabGroup"), count: listData.groupCount },
    {
      id: "automated",
      label: t("chat.tabAutomated"),
      count: listData.automatedCount,
    },
  ];
  const activeIdx = Math.max(
    0,
    tabs.findIndex((item) => item.id === activeTab),
  );

  return (
    <section
      className="panel-card mail-list-pane chat-list-pane"
      aria-label={t("chat.paneAria")}
    >
      <div className="list-header">
        <div className="list-title-row">
          <div style={{ minWidth: 0, flex: 1 }}>
            <h1 className="list-title truncate">{t("chat.title")}</h1>
            {!isCompact && (
              <p className="list-subtitle truncate">
                {t("chat.subtitle", {
                  direct: listData.directCount,
                  unread: unreadTotal,
                })}
              </p>
            )}
          </div>
          <div className="row" style={{ gap: 5, flexShrink: 0 }}>
            {!readOnlyExit && <MarkAllReadButton busy={isBusy} />}
            {!isCompact && (
              <Tooltip label={t("mailList.refreshSyncTip")} shortcut="Ctrl+R">
                <button
                  type="button"
                  className={`icon-btn icon-btn-bordered list-head-icon-btn${isBusy ? " is-spinning" : ""}`}
                  onClick={triggerSyncAll}
                  aria-label={t("mailList.refreshSyncTip")}
                >
                  <Icon name="refresh" size={13} />
                </button>
              </Tooltip>
            )}
          </div>
        </div>

        <div
          className="filter-tabs chat-filter-tabs"
          role="tablist"
          style={{ "--active-tab-idx": activeIdx } as CSSProperties}
        >
          <span className="filter-tabs-indicator" aria-hidden="true" />
          {tabs.map((tab) => (
            <button
              key={tab.id}
              type="button"
              role="tab"
              aria-selected={activeTab === tab.id}
              className={`filter-tab${activeTab === tab.id ? " active" : ""}`}
              onClick={() => {
                setActiveTab(tab.id);
                chat.setTopicFilter(null);
              }}
            >
              <span>{tab.label}</span>
              {tab.count > 0 && (
                <span className="chat-tab-count">{tab.count}</span>
              )}
            </button>
          ))}
        </div>
      </div>

      {activeTab === "direct" && (
        <ChatVipStrip
          pins={listData.vipPins}
          selectedPeerKey={selectedPeerKey}
          onSelect={(peerKey) => {
            openConversation(peerKey);
            chat.setTopicFilter(null);
          }}
        />
      )}

      <div className="chat-conv-list-scroll">
        {listData.items.length === 0 ? (
          <div className="chat-empty-list">
            <div className="chat-empty-icon">
              <Icon name="chatBubble" size={22} />
            </div>
            <strong>{t("chat.emptyListTitle")}</strong>
            <p>{t("chat.emptyListDesc")}</p>
          </div>
        ) : (
          listData.items.map((item) => (
            <ChatConversationRow
              key={item.peerKey}
              item={item}
              selected={selectedPeerKey === item.peerKey}
              onSelect={() => {
                openConversation(item.peerKey);
                chat.setTopicFilter(null);
              }}
            />
          ))
        )}
      </div>

      {(listData.automatedCount > 0 || activeTab === "automated") && (
        <button
          type="button"
          className={`chat-digest-bar${activeTab === "automated" ? " is-active" : ""}`}
          onClick={() =>
            setActiveTab(activeTab === "automated" ? "direct" : "automated")
          }
        >
          <span className="chat-digest-icon" aria-hidden="true">
            <Icon name="bell" size={14} />
          </span>
          <span className="chat-digest-text">
            <strong>{t("chat.digestTitle")}</strong>
            <span className="truncate">
              {activeTab === "automated"
                ? t("chat.digestBackDirect")
                : listData.automatedPreview
                  ? t("chat.digestSubtitle", {
                      count: listData.automatedCount,
                      preview: listData.automatedPreview,
                    })
                  : t("chat.digestSubtitleEmpty")}
            </span>
          </span>
          {listData.automatedUnread > 0 && activeTab !== "automated" && (
            <span className="chat-conv-unread-pill">
              {listData.automatedUnread}
            </span>
          )}
          <Icon name="chevronRight" size={13} />
        </button>
      )}
    </section>
  );
}
