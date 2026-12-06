import { useMemo, useState } from "react";
import { useI18n } from "../../../i18n";
import { useChatView } from "../../../state/ChatViewContext";
import type { ChatBubble } from "../../../types/chat";
import { Icon } from "../../common/Icon";
import { FadeScroll } from "../../common/scroll-fade/FadeScroll";
import { ChatAiPendingCard } from "./ChatAiPendingCard";
import { ChatAutomatedFooterBar } from "./ChatAutomatedFooterBar";
import { ChatBubbleCard } from "./ChatBubbleCard";
import { ChatHistoryCompletenessBar } from "./ChatHistoryCompletenessBar";
import { ChatStreamHeader } from "./ChatStreamHeader";
import { ChatStreamOlderBar } from "./ChatStreamOlderBar";
import { useChatStreamScroll } from "./useChatStreamScroll";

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
  const [expandedPeers, setExpandedPeers] = useState<Record<string, boolean>>(
    {},
  );
  const noopLoadOlder = async () => undefined;
  const { scrollRef, handleScroll, triggerLoadOlder } = useChatStreamScroll({
    peerKey: detail?.conversation.peerKey ?? "",
    messages: detail?.messages ?? [],
    hasMoreOlder: Boolean(chat.hasMoreOlder),
    loadingOlder: Boolean(chat.loadingOlder),
    onLoadOlder: chat.loadOlderMessages ?? noopLoadOlder,
  });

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
          segKey: "",
          topicKey: m.topicKey,
          subject: m.normalizedTopic,
          items: [m],
        });
      } else {
        last.items.push(m);
      }
    }
    // 以每个话题分段最新一条消息 ID 作为稳定键，避免向前翻页合并同话题时折叠态丢失
    for (const seg of out) {
      const tailId = seg.items[seg.items.length - 1]?.id ?? "";
      seg.segKey = `${seg.topicKey}-${tailId}`;
    }
    return out;
  }, [visibleMessages]);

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
  const archivedCount = (
    archivedSegments.length > 0 ? archivedSegments : segments.slice(0, -1)
  ).reduce((sum, s) => sum + s.items.length, 0);

  return (
    <section
      className="panel-card chat-stream-pane"
      aria-label={t("chat.streamAria")}
    >
      <ChatStreamHeader detail={detail} />

      <FadeScroll
        className="chat-stream-fade"
        surface="--chat-stream-bg"
        label={t("chat.streamAria")}
        viewportProps={{ ref: scrollRef, onScroll: handleScroll }}
      >
        <ChatHistoryCompletenessBar detail={detail} />
        <ChatStreamOlderBar
          hasMoreOlder={Boolean(chat.hasMoreOlder)}
          loadingOlder={Boolean(chat.loadingOlder)}
          loadedCount={detail.messages.length}
          totalCount={detail.totalMessageCount ?? detail.messages.length}
          isFiltering={Boolean(chat.topicFilter || chat.inChatQuery.trim())}
          onLoadOlder={triggerLoadOlder}
          canFoldHistory={canFoldHistory}
          historyExpanded={historyExpanded}
          archivedSubject={segments[0]?.subject ?? ""}
          archivedCount={archivedCount}
          onToggleHistory={() =>
            setExpandedPeers((p) => ({ ...p, [peerKey]: !historyExpanded }))
          }
        />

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
      </FadeScroll>

      {detail.pendingReply && <ChatAiPendingCard card={detail.pendingReply} />}
      <ChatAutomatedFooterBar />
    </section>
  );
}
