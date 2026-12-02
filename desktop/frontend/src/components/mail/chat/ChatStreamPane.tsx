import { useEffect, useMemo, useRef, useState } from "react";
import { useI18n } from "../../../i18n";
import { useChatView } from "../../../state/ChatViewContext";
import type { ChatBubble } from "../../../types/chat";
import { Icon } from "../../common/Icon";
import { ChatAiPendingCard } from "./ChatAiPendingCard";
import { ChatAutomatedFooterBar } from "./ChatAutomatedFooterBar";
import { ChatBubbleCard } from "./ChatBubbleCard";
import { ChatHistoryCompletenessBar } from "./ChatHistoryCompletenessBar";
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
  const [expandedPeers, setExpandedPeers] = useState<Record<string, boolean>>(
    {},
  );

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

  const peerKey = detail.conversation.peerKey;
  const isGroup = detail.conversation.kind === "group";
  const canFoldHistory =
    !chat.topicFilter &&
    !chat.inChatQuery.trim() &&
    visibleMessages.length > 10 &&
    segments.length >= 2;
  const historyExpanded = Boolean(expandedPeers[peerKey]);
  const archivedSegments =
    canFoldHistory && !historyExpanded ? segments.slice(0, -1) : [];
  const renderedSegments =
    canFoldHistory && !historyExpanded ? segments.slice(-1) : segments;
  const archivedCount = archivedSegments.reduce(
    (sum, s) => sum + s.items.length,
    0,
  );

  return (
    <section
      className="panel-card chat-stream-pane"
      aria-label={t("chat.streamAria")}
    >
      <ChatStreamHeader detail={detail} />

      <div ref={scrollRef} className="chat-stream-scroll">
        <ChatHistoryCompletenessBar detail={detail} />
        {canFoldHistory && (
          <div className="chat-archive-fold-bar">
            <span className="row truncate" style={{ gap: 6 }}>
              <Icon name="archive" size={13} />
              <span className="truncate">
                {t("chat.archivedHistorySummary", {
                  subject: segments[0].subject,
                  count:
                    archivedCount ||
                    segments
                      .slice(0, -1)
                      .reduce((s, x) => s + x.items.length, 0),
                })}
              </span>
            </span>
            <button
              type="button"
              className="chat-archive-fold-link"
              onClick={() =>
                setExpandedPeers((p) => ({ ...p, [peerKey]: !historyExpanded }))
              }
            >
              {historyExpanded
                ? t("chat.collapseHistoryBtn")
                : t("chat.expandHistoryBtn")}
            </button>
          </div>
        )}

        {renderedSegments.length === 0 ? (
          <div className="chat-no-messages">{t("chat.noMessagesYet")}</div>
        ) : (
          renderedSegments.map((seg, idx) => {
            const isLatestSeg = idx === renderedSegments.length - 1;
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
      <ChatAutomatedFooterBar />
    </section>
  );
}
