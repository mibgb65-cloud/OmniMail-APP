import { AddToConversation } from "../../ai/references/AddToConversation";
import { Button } from "../../ui/button";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { useChatView } from "../../../state/ChatViewContext";
import { openOriginalMailFromChat } from "../../../state/openOriginalMailFromChat";
import type { ChatConversationDetail } from "../../../types/chat";
import { Icon } from "../../common/Icon";
import { Tooltip } from "../../common/Tooltip";

export function ChatStreamHeaderActions({
  detail,
}: {
  detail: ChatConversationDetail;
}) {
  const { t } = useI18n();
  const { workspace, mailStore, viewport } = useApp();
  const chat = useChatView();
  const { conversation } = detail;
  const showBtnText = viewport !== "compact";
  const isGroup = conversation.kind === "group";
  const isAutomated = conversation.kind === "automated";
  const moveLabel = isAutomated
    ? t("chat.moveToDirect")
    : t("chat.moveToAutomated");

  return (
    <div className="chat-header-actions">
      <AddToConversation
        compact
        activeWindow="chat"
        item={{
          kind: "conversation",
          id: conversation.peerKey,
          label: conversation.displayName,
        }}
      />
      {!isGroup && (
        <Tooltip label={moveLabel}>
          <Button
            variant="plain"
            className="chat-header-btn"
            aria-label={moveLabel}
            onClick={() =>
              void chat.switchPeerCategory(
                conversation.peerKey,
                isAutomated ? "direct" : "automated",
              )
            }
          >
            <Icon name={isAutomated ? "chatBubble" : "bell"} size={13} />
            {showBtnText && (
              <span className="chat-hdr-btn-label">{moveLabel}</span>
            )}
          </Button>
        </Tooltip>
      )}

      <Tooltip label={t("chat.searchInChatTip")}>
        <Button
          variant="plain"
          className={`chat-header-btn${chat.inChatSearchOpen ? " is-active" : ""}`}
          aria-label={t("chat.searchInChatTip")}
          onClick={() => {
            if (chat.inChatSearchOpen) chat.setInChatQuery("");
            chat.setInChatSearchOpen(!chat.inChatSearchOpen);
          }}
        >
          <Icon name="search" size={13} />
          {showBtnText && (
            <span className="chat-hdr-btn-label">
              {t("chat.headerActionSearch")}
            </span>
          )}
        </Button>
      </Tooltip>

      <Tooltip label={t("chat.bilingualToggleTip")}>
        <Button
          variant="plain"
          className={`chat-header-btn${chat.bilingualMode ? " is-active" : ""}`}
          aria-label={t("chat.bilingualToggleTip")}
          onClick={() => chat.toggleBilingualStream(detail.messages)}
        >
          <Icon name="language" size={13} />
          {showBtnText && (
            <span className="chat-hdr-btn-label">
              {t("chat.headerActionBilingual")}
            </span>
          )}
        </Button>
      </Tooltip>

      {detail.defaultReplyMailId && (
        <Tooltip label={t("chat.openClassicReaderTip")}>
          <Button
            variant="plain"
            className="chat-header-btn"
            aria-label={t("chat.openClassicReaderTip")}
            onClick={() => {
              const matched = detail.messages.find(
                (m) => m.id === detail.defaultReplyMailId,
              );
              void openOriginalMailFromChat({
                target: {
                  id: detail.defaultReplyMailId,
                  folder: matched?.folder,
                  accountId: matched?.accountId ?? detail.defaultAccountId,
                },
                mailStore,
                setViewMode: chat.setViewMode,
                setScreen: workspace.setScreen,
                setCompactView: workspace.setCompactView,
              });
            }}
          >
            <Icon name="mail" size={13} />
            {showBtnText && (
              <span className="chat-hdr-btn-label">
                {t("chat.headerActionMail")}
              </span>
            )}
          </Button>
        </Tooltip>
      )}

      <Tooltip label={t("chat.toggleProfileTip")}>
        <Button
          variant="plain"
          className={`chat-header-btn${chat.profileSidebarOpen ? " is-active" : ""}`}
          aria-label={t("chat.toggleProfileTip")}
          onClick={() => chat.setProfileSidebarOpen(!chat.profileSidebarOpen)}
        >
          <Icon name="users" size={13} />
          {showBtnText && (
            <span className="chat-hdr-btn-label">
              {t("chat.headerActionProfile")}
            </span>
          )}
        </Button>
      </Tooltip>
    </div>
  );
}
