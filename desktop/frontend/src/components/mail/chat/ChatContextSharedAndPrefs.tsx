import { useChatAttachmentPreview } from "./useChatAttachmentPreview";
import { peekAttachment } from "../reader/attachmentPreview";
import { MemberAvatar } from "./ChatAvatar";
import { Button } from "../../ui/button";
import { useState } from "react";
import { useI18n } from "../../../i18n";
import { mailApi } from "../../../services/backendClient";
import { useApp } from "../../../state/AppContext";
import { useChatView } from "../../../state/ChatViewContext";
import type { ChatConversationDetail } from "../../../types/chat";
import { Icon } from "../../common/Icon";
import { resolveAttachmentVisual } from "./chatVisualHelpers";

const DEFAULT_VISIBLE_TOPICS = 6;

export function ChatContextSharedAndPrefs({
  detail,
}: {
  detail: ChatConversationDetail;
}) {
  const { t } = useI18n();
  const { toastStore } = useApp();
  const { preview, pending } = useChatAttachmentPreview(
    detail.sharedAttachments,
  );
  const chat = useChatView();
  const { groupSuggestion } = detail;
  const [expandedPeerKey, setExpandedPeerKey] = useState<string | null>(null);
  const peerKey = detail.conversation.peerKey;
  const topicsExpanded = expandedPeerKey === peerKey;
  const canFoldTopics = detail.topics.length > DEFAULT_VISIBLE_TOPICS;
  const visibleTopics =
    canFoldTopics && !topicsExpanded
      ? detail.topics.slice(0, DEFAULT_VISIBLE_TOPICS)
      : detail.topics;

  return (
    <>
      <div className="chat-ctx-section">
        <div className="chat-ctx-section-head">
          <h4>
            {t("chat.sharedFilesTitle", {
              count: detail.sharedAttachments.length,
            })}
          </h4>
        </div>
        {detail.sharedAttachments.length === 0 ? (
          <p className="chat-ctx-empty-hint">{t("chat.sharedFilesEmpty")}</p>
        ) : (
          <div className="chat-ctx-file-list">
            {detail.sharedAttachments.slice(0, 8).map((att) => {
              const vis = resolveAttachmentVisual(att.kind, att.ext);
              return (
                <div key={att.id} className="chat-ctx-file-row">
                  <Button
                    variant="plain"
                    className="chat-ctx-file-open"
                    onPointerEnter={(event) => peekAttachment(event, att)}
                    data-image={att.kind === "image" || undefined}
                    aria-busy={pending === att.id || undefined}
                    onClick={() => void preview(att)}
                  >
                    <span
                      className={`chat-att-icon-tile is-sm is-${vis.tone}`}
                      aria-hidden="true"
                    >
                      <Icon name={vis.icon} size={14} />
                    </span>
                    <span className="chat-ctx-file-meta">
                      <strong className="truncate">{att.name}</strong>
                      <span>
                        {vis.extLabel} · {att.sizeText}
                      </span>
                    </span>
                  </Button>
                  <Button
                    variant="plain"
                    className="chat-att-icon-btn"
                    aria-label={t("chat.saveAttachment")}
                    title={t("chat.saveAttachment")}
                    onClick={() =>
                      void mailApi.saveAttachmentAs(att.id).then((saved) => {
                        if (saved) {
                          toastStore.pushToast({
                            tone: "success",
                            title: `${att.name} → ${saved}`,
                          });
                        }
                      })
                    }
                  >
                    <Icon name="download" size={13} />
                  </Button>
                </div>
              );
            })}
          </div>
        )}
      </div>

      {detail.topics.length > 0 && (
        <div className="chat-ctx-section">
          <div className="chat-ctx-section-head">
            <h4>{t("chat.topicsTitle", { count: detail.topics.length })}</h4>
          </div>
          <div className="chat-ctx-topic-list">
            {visibleTopics.map((tp) => {
              const active = chat.topicFilter === tp.topicKey;
              return (
                <Button
                  variant="plain"
                  key={tp.topicKey}
                  className={`chat-ctx-topic-row${active ? " is-active" : ""}`}
                  onClick={() =>
                    chat.setTopicFilter(active ? null : tp.topicKey)
                  }
                >
                  <span className="truncate"># {tp.subject}</span>
                  <span className="chat-ctx-topic-count">
                    {t("chat.topicCountUnit", { count: tp.messageCount })}
                  </span>
                </Button>
              );
            })}
          </div>
          {canFoldTopics && (
            <Button
              variant="plain"
              className="chat-ctx-topics-more-btn"
              onClick={() =>
                setExpandedPeerKey(topicsExpanded ? null : peerKey)
              }
            >
              <Icon
                name={topicsExpanded ? "chevronUp" : "chevronDown"}
                size={12}
              />
              <span>
                {topicsExpanded
                  ? t("chat.collapseTopics")
                  : t("chat.expandAllTopics", { count: detail.topics.length })}
              </span>
            </Button>
          )}
        </div>
      )}

      {groupSuggestion && (
        <div className="chat-ctx-suggest-card">
          <div className="chat-ctx-suggest-top">
            <div className="row" style={{ gap: 5 }}>
              <Icon name="sparkle" size={13} />
              <span className="chat-ctx-suggest-badge">
                {t("chat.groupSuggestBadge")}
              </span>
            </div>
            <div className="chat-ctx-suggest-avatars">
              {groupSuggestion.members.slice(0, 4).map((m) => (
                <MemberAvatar key={m.email} member={m} />
              ))}
            </div>
          </div>
          <p className="chat-ctx-suggest-reason">
            {groupSuggestion.reasonText}
          </p>
          <Button
            variant="plain"
            className="chat-ctx-suggest-btn"
            onClick={() => chat.startGroupFromSuggestion(groupSuggestion)}
          >
            {t("chat.groupSuggestAction", { title: groupSuggestion.title })}
          </Button>
        </div>
      )}
    </>
  );
}
