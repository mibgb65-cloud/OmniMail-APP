import { ConversationAvatar } from "./ChatAvatar";
import { Button } from "../../ui/button";
import { useLayoutEffect, useRef, useState } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { useChatView } from "../../../state/ChatViewContext";
import { Icon } from "../../common/Icon";
import { FadeScroll } from "../../common/scroll-fade/FadeScroll";
import { ChatContextIdentitySection } from "./ChatContextIdentitySection";
import { ChatContextSharedAndPrefs } from "./ChatContextSharedAndPrefs";

export function ChatContextSidebar() {
  const { t } = useI18n();
  const app = useApp();
  const chat = useChatView();
  const { detail, profileSidebarOpen, setProfileSidebarOpen } = chat;
  const aiDockedOpen = Boolean(app.aiStore?.aiOpen && app.viewport === "wide");
  const sidebar = useRef<HTMLElement>(null);
  const [crowded, setCrowded] = useState(false);
  const visible = Boolean(detail && profileSidebarOpen);
  useLayoutEffect(() => {
    if (!visible) return;
    // 观测整张工作纸与列表，避免档案栏本身宽度变化触发开合循环。
    const stage = sidebar.current?.closest<HTMLElement>('[data-sheet="mail"]');
    const list = stage?.querySelector<HTMLElement>(".chat-list-pane");
    const measure = () => {
      const available =
        stage && list ? stage.clientWidth - list.offsetWidth : 0;
      setCrowded(
        (aiDockedOpen && window.innerWidth < 1640) ||
          (available > 0 && available < 480 + 312),
      );
    };
    measure();
    const observer =
      typeof ResizeObserver === "undefined"
        ? null
        : new ResizeObserver(measure);
    if (stage) observer?.observe(stage);
    if (list) observer?.observe(list);
    window.addEventListener("resize", measure);
    return () => {
      observer?.disconnect();
      window.removeEventListener("resize", measure);
    };
  }, [visible, aiDockedOpen]);
  if (!detail || !profileSidebarOpen) return null;
  const { conversation, company, title } = detail;
  const isOverlay = app.viewport !== "wide" || crowded;
  const content = (
    <aside
      ref={sidebar}
      className={`panel-card chat-context-sidebar${isOverlay ? " is-drawer" : " sheet-pane sheet-divider-start"}`}
      aria-label={t("chat.contextAria")}
    >
      <div className="chat-ctx-topbar">
        <h3 className="chat-ctx-topbar-title">{t("chat.contextTitle")}</h3>
        <Button
          variant="icon"
          className="chat-ctx-close-btn"
          aria-label={t("common.close")}
          onClick={() => setProfileSidebarOpen(false)}
        >
          <Icon name="x" size={13} />
        </Button>
      </div>

      <FadeScroll className="chat-ctx-scroll" label={t("chat.contextTitle")}>
        <div className="chat-ctx-hero-card">
          <div className="chat-ctx-avatar-wrap">
            <ConversationAvatar
              item={conversation}
              className="chat-ctx-avatar"
            />
            <span className="chat-online-dot" aria-hidden="true" />
          </div>
          <div className="row" style={{ gap: 6, justifyContent: "center" }}>
            <h4 className="chat-ctx-name truncate">
              {conversation.displayName}
            </h4>
            {conversation.vip && <span className="chat-vip-tag-pill">VIP</span>}
          </div>
          {(title || company) && (
            <p className="chat-ctx-role truncate">
              {[company, title].filter(Boolean).join(" · ")}
            </p>
          )}

          <div className="chat-ctx-stats-grid">
            <div className="chat-ctx-stat-cell">
              <strong>{detail.messages.length}</strong>
              <span>{t("chat.statMessages")}</span>
            </div>
            <div className="chat-ctx-stat-cell">
              <strong>{detail.sharedAttachments.length}</strong>
              <span>{t("chat.statAttachments")}</span>
            </div>
            <div className="chat-ctx-stat-cell is-accent">
              <strong>{detail.topics.length}</strong>
              <span>{t("chat.statTopics")}</span>
            </div>
          </div>
        </div>

        <ChatContextIdentitySection detail={detail} />
        <ChatContextSharedAndPrefs detail={detail} />
      </FadeScroll>

      <div className="chat-ctx-prefs-footer">
        <Button
          variant="plain"
          role="switch"
          aria-checked={chat.vipPinBoost}
          className="chat-ctx-pref-row"
          onClick={() => chat.setVipPinBoost(!chat.vipPinBoost)}
        >
          <span>{t("chat.prefVipBoost")}</span>
          <span
            className={`chat-switch-track is-primary${chat.vipPinBoost ? " is-on" : ""}`}
            aria-hidden="true"
          >
            <span className="chat-switch-thumb" />
          </span>
        </Button>

        <Button
          variant="plain"
          role="switch"
          aria-checked={chat.stripQuotesEnabled}
          className="chat-ctx-pref-row"
          onClick={() => chat.setStripQuotesEnabled(!chat.stripQuotesEnabled)}
        >
          <span>{t("chat.prefStripQuotes")}</span>
          <span
            className={`chat-switch-track${chat.stripQuotesEnabled ? " is-on" : ""}`}
            aria-hidden="true"
          >
            <span className="chat-switch-thumb" />
          </span>
        </Button>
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
