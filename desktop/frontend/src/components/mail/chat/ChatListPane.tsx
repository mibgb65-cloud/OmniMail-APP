import { Button } from "../../ui/button";
import { useState } from "react";
import { isSyncLabelActive, useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { useChatView } from "../../../state/ChatViewContext";
import { resolveSidebarAccountTitle } from "../../../utils/accountDisplay";
import { Icon } from "../../common/Icon";
import { Tooltip } from "../../common/Tooltip";
import { MarkAllReadButton } from "../MarkAllReadButton";
import { MailListResizeHandle } from "../MailListResizeHandle";
import { ChatConversationRow } from "./ChatConversationRow";
import { ChatListFilterMenu } from "./ChatListFilterMenu";
import { ChatVipStrip } from "./ChatVipStrip";

export function ChatListPane({
  readOnlyExit = false,
}: {
  readOnlyExit?: boolean;
}) {
  const { t, lang } = useI18n();
  const {
    viewport,
    workspace,
    mailStore,
    triggerSyncAll,
    minimizeComposePane,
  } = useApp();
  const chat = useChatView();
  const [unreadOnly, setUnreadOnly] = useState(false);
  const {
    listData,
    activeTab,
    setActiveTab,
    selectedPeerKey,
    openConversation,
  } = chat;

  const isCompact = viewport === "compact";
  const selectConversation = (peerKey: string) => {
    minimizeComposePane();
    openConversation(peerKey);
    chat.setTopicFilter(null);
  };
  const account = workspace.accounts.find(
    (item) => item.id === mailStore.activeAccountId,
  );
  const isBusy =
    chat.loadingList ||
    isSyncLabelActive(workspace.syncLabel) ||
    workspace.accounts.some((a) => a.status === "syncing");

  const unreadTotal = listData.items.reduce(
    (acc, it) => acc + it.unreadCount,
    0,
  );
  const visibleItems = unreadOnly
    ? listData.items.filter((it) => it.unreadCount > 0)
    : listData.items;

  return (
    <section
      className="panel-card mail-list-pane chat-list-pane sheet-pane sheet-divider-end"
      aria-label={t("chat.paneAria")}
    >
      <div className="list-header chat-list-header-slim">
        <div className="list-title-row">
          <div style={{ minWidth: 0, flex: 1 }}>
            <h1 className="list-title truncate">{t("chat.title")}</h1>
            {(!isCompact || account) && (
              <p className="list-subtitle truncate" title={account?.email}>
                {account
                  ? t("chat.accountSubtitle", {
                      name: resolveSidebarAccountTitle(account, lang),
                      unread: unreadTotal,
                    })
                  : t("chat.subtitle", {
                      accounts: Math.max(1, workspace.accounts.length),
                      unread: unreadTotal,
                    })}
              </p>
            )}
          </div>
          <div className="row" style={{ gap: 5, flexShrink: 0 }}>
            {!readOnlyExit && <MarkAllReadButton busy={isBusy} />}
            {!isCompact && (
              <Tooltip label={t("mailList.refreshSyncTip")} shortcut="Ctrl+R">
                <Button
                  variant="icon"
                  className={`list-head-icon-btn${isBusy ? " is-spinning" : ""}`}
                  onClick={triggerSyncAll}
                  aria-label={t("mailList.refreshSyncTip")}
                >
                  <Icon name="refresh" size={13} />
                </Button>
              </Tooltip>
            )}
            <ChatListFilterMenu
              listData={listData}
              activeTab={activeTab}
              unreadOnly={unreadOnly}
              unreadTotal={unreadTotal}
              onSelectTab={(tab) => {
                setActiveTab(tab);
                chat.setTopicFilter(null);
              }}
              onToggleUnread={() => setUnreadOnly((v) => !v)}
              onResetAll={() => {
                setUnreadOnly(false);
                setActiveTab("all");
                chat.setTopicFilter(null);
              }}
            />
          </div>
        </div>
      </div>

      {activeTab !== "automated" && (
        <ChatVipStrip
          pins={listData.vipPins}
          selectedPeerKey={selectedPeerKey}
          onSelect={selectConversation}
        />
      )}

      <div className="chat-conv-list-scroll">
        {visibleItems.length === 0 ? (
          <div className="chat-empty-list">
            <div className="chat-empty-icon">
              <Icon name="chatBubble" size={22} />
            </div>
            <strong>{t("chat.emptyListTitle")}</strong>
            <p>{t("chat.emptyListDesc")}</p>
          </div>
        ) : (
          visibleItems.map((item) => (
            <ChatConversationRow
              key={item.peerKey}
              item={item}
              selected={selectedPeerKey === item.peerKey}
              onSelect={() => selectConversation(item.peerKey)}
            />
          ))
        )}
      </div>
      {!readOnlyExit && <MailListResizeHandle />}
    </section>
  );
}
