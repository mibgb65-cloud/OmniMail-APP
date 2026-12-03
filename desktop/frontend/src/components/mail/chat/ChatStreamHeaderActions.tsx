import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { useChatView } from "../../../state/ChatViewContext";
import { openOriginalMailFromChat } from "../../../state/openOriginalMailFromChat";
import type { ChatConversationDetail } from "../../../types/chat";
import { Icon } from "../../common/Icon";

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

  return (
    <div className="row" style={{ gap: 6, flexShrink: 0 }}>
      {!isGroup && (
        <button
          type="button"
          className="chat-header-btn"
          onClick={() =>
            void chat.switchPeerCategory(
              conversation.peerKey,
              isAutomated ? "direct" : "automated",
            )
          }
        >
          <Icon name={isAutomated ? "chatBubble" : "bell"} size={13} />
          {showBtnText && (
            <span>
              {isAutomated ? t("chat.moveToDirect") : t("chat.moveToAutomated")}
            </span>
          )}
        </button>
      )}

      <button
        type="button"
        className={`chat-header-btn${chat.inChatSearchOpen ? " is-active" : ""}`}
        aria-label={t("chat.searchInChatTip")}
        onClick={() => {
          if (chat.inChatSearchOpen) chat.setInChatQuery("");
          chat.setInChatSearchOpen(!chat.inChatSearchOpen);
        }}
      >
        <Icon name="search" size={13} />
        {showBtnText && <span>{t("chat.headerActionSearch")}</span>}
      </button>

      <button
        type="button"
        className={`chat-header-btn${chat.bilingualMode ? " is-active" : ""}`}
        aria-label={t("chat.bilingualToggleTip")}
        title={t("chat.bilingualToggleTip")}
        onClick={() => chat.toggleBilingualStream(detail.messages)}
      >
        <Icon name="language" size={13} />
        {showBtnText && <span>{t("chat.headerActionBilingual")}</span>}
      </button>

      {detail.defaultReplyMailId && (
        <button
          type="button"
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
          {showBtnText && <span>{t("chat.headerActionMail")}</span>}
        </button>
      )}

      <button
        type="button"
        className={`chat-header-btn${chat.profileSidebarOpen ? " is-active" : ""}`}
        aria-label={t("chat.toggleProfileTip")}
        onClick={() => chat.setProfileSidebarOpen(!chat.profileSidebarOpen)}
      >
        <Icon name="users" size={13} />
        {showBtnText && <span>{t("chat.headerActionProfile")}</span>}
      </button>
    </div>
  );
}
