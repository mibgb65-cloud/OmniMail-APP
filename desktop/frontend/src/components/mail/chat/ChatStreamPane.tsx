import { useEffect, useMemo, useRef } from "react";
import { useI18n } from "../../../i18n";
import { useChatView } from "../../../state/ChatViewContext";
import type { ChatBubble } from "../../../types/chat";
import { Icon } from "../../common/Icon";
import { ChatAiPendingCard } from "./ChatAiPendingCard";
import { ChatBubbleCard } from "./ChatBubbleCard";
import { ChatComposerCapsule } from "./ChatComposerCapsule";
import { ChatStreamHeader } from "./ChatStreamHeader";

interface TopicSegment {
  segKey: string;
  topicKey: string;
  subject: string;
  items: ChatBubble[];
}

export function ChatStreamPane() {
  const { t } = useI18n();
  const chat = useChatView();
  const { detail } = chat;
  const scrollRef = useRef<HTMLDivElement | null>(null);

  const visibleMessages = useMemo(() => {
    if (!detail) return [];
    const q = chat.inChatQuery.trim().toLowerCase();
    return detail.messages.filter((m) => {
      if (chat.topicFilter && m.topicKey !== chat.topicFilter) return false;
      if (!q) return true;
      const hay = [
        m.subject,
        m.senderName,
        ...m.cleanParagraphs,
        ...m.attachments.map((a) => a.name),
      ]
        .join(" ")
        .toLowerCase();
      return hay.includes(q);
    });
  }, [chat.inChatQuery, chat.topicFilter, detail]);

  const segments = useMemo<TopicSegment[]>(() => {
    const out: TopicSegment[] = [];
    for (const m of visibleMessages) {
      const last = out[out.length - 1];
      if (!last || last.topicKey !== m.topicKey) {
        out.push({
          segKey: `${m.topicKey}-${m.id}`,
          topicKey: m.topicKey,
          subject: m.normalizedTopic,
          items: [m],
        });
      } else {
        last.items.push(m);
      }
    }
    return out;
  }, [visibleMessages]);

  useEffect(() => {
    const el = scrollRef.current;
    if (!el) return;
    el.scrollTop = el.scrollHeight;
  }, [detail?.conversation.peerKey, detail?.messages.length]);

  if (!detail) {
    return (
      <section
        className="panel-card chat-stream-pane is-empty"
        aria-label={t("chat.streamAria")}
      >
        <div className="chat-empty-stream">
          <div className="chat-empty-icon">
            <Icon name="chatBubble" size={26} />
          </div>
          <h2>{t("chat.emptyStreamTitle")}</h2>
          <p>{t("chat.emptyStreamDesc")}</p>
        </div>
      </section>
    );
  }

  const isGroup = detail.conversation.kind === "group";

  return (
    <section
      className="panel-card chat-stream-pane"
      aria-label={t("chat.streamAria")}
    >
      <ChatStreamHeader detail={detail} />

      <div ref={scrollRef} className="chat-stream-scroll">
        {segments.length === 0 ? (
          <div className="chat-no-messages">{t("chat.noMessagesYet")}</div>
        ) : (
          segments.map((seg, idx) => {
            const isLatestSeg = idx === segments.length - 1;
            const collapsed =
              !isLatestSeg && Boolean(chat.collapsedTopics[seg.segKey]);
            const firstTime = seg.items[0]?.timeText;
            return (
              <div key={seg.segKey} className="chat-topic-segment">
                <div className="chat-topic-divider">
                  <span className="chat-topic-divider-line" />
                  <span className="chat-topic-divider-pill">
                    {firstTime && <span>{firstTime} ·</span>}
                    <strong>
                      {t("chat.topicSwitchedDivider", { subject: seg.subject })}
                    </strong>
                    {!isLatestSeg && (
                      <button
                        type="button"
                        className="chat-topic-fold-btn"
                        onClick={() => chat.toggleCollapsedTopic(seg.segKey)}
                      >
                        {collapsed
                          ? t("chat.expandTopic", { count: seg.items.length })
                          : t("chat.collapseTopic")}
                      </button>
                    )}
                  </span>
                  <span className="chat-topic-divider-line" />
                </div>

                {!collapsed &&
                  seg.items.map((bubble) => (
                    <ChatBubbleCard
                      key={bubble.id}
                      bubble={bubble}
                      isGroup={isGroup}
                    />
                  ))}
              </div>
            );
          })
        )}
      </div>

      {detail.pendingReply && <ChatAiPendingCard card={detail.pendingReply} />}
      <ChatComposerCapsule />
    </section>
  );
}
