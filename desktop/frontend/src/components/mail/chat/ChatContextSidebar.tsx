import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { useChatView } from "../../../state/ChatViewContext";
import { Icon } from "../../common/Icon";
import { ChatContextIdentitySection } from "./ChatContextIdentitySection";
import { ChatContextSharedAndPrefs } from "./ChatContextSharedAndPrefs";

export function ChatContextSidebar() {
  const { t } = useI18n();
  const { viewport } = useApp();
  const chat = useChatView();
  const { detail, profileSidebarOpen, setProfileSidebarOpen } = chat;

  if (!detail || !profileSidebarOpen) return null;
  const { conversation, company, title, groups } = detail;
  const isOverlay = viewport !== "wide";

  const content = (
    <aside
      className={`panel-card chat-context-sidebar${isOverlay ? " is-drawer" : ""}`}
      aria-label={t("chat.contextAria")}
    >
      <div className="chat-ctx-hero">
        <button
          type="button"
          className="icon-btn chat-ctx-close-btn"
          aria-label={t("common.close")}
          onClick={() => setProfileSidebarOpen(false)}
        >
          <Icon name="x" size={14} />
        </button>

        <div
          className={`avatar avatar-tone-${conversation.avatarTone} chat-ctx-avatar`}
        >
          {conversation.avatarText}
        </div>
        <div className="row" style={{ gap: 5, justifyContent: "center" }}>
          <h3 className="chat-ctx-name truncate">{conversation.displayName}</h3>
          {conversation.vip && (
            <span className="chat-conv-vip-badge is-inline">★</span>
          )}
        </div>
        {(title || company) && (
          <p className="chat-ctx-role truncate">
            {[title, company].filter(Boolean).join(" · ")}
          </p>
        )}
        {groups.length > 0 && (
          <div className="chat-ctx-group-tags">
            {groups.map((g) => (
              <span key={g} className="chat-ctx-group-tag">
                {g}
              </span>
            ))}
          </div>
        )}
      </div>

      <div className="chat-ctx-scroll">
        <ChatContextIdentitySection detail={detail} />
        <ChatContextSharedAndPrefs detail={detail} />
      </div>
    </aside>
  );

  if (!isOverlay) return content;

  return (
    <div className="chat-ctx-drawer-layer">
      <div
        className="chat-ctx-backdrop"
        onClick={() => setProfileSidebarOpen(false)}
        aria-hidden="true"
      />
      {content}
    </div>
  );
}
