import { useState } from "react";
import { useI18n } from "../../../i18n";
import { useChatView } from "../../../state/ChatViewContext";
import type { ChatConversationDetail } from "../../../types/chat";
import { Icon } from "../../common/Icon";

export function ChatContextIdentitySection({
  detail,
}: {
  detail: ChatConversationDetail;
}) {
  const { t } = useI18n();
  const chat = useChatView();
  const [addingAlias, setAddingAlias] = useState(false);
  const [aliasInput, setAliasInput] = useState("");
  const { conversation, groupSuggestion } = detail;
  const isGroup = conversation.kind === "group";

  const handleBind = async () => {
    const ok = await chat.bindAlias(aliasInput);
    if (ok) {
      setAliasInput("");
      setAddingAlias(false);
    }
  };

  return (
    <>
      <div className="chat-ctx-section">
        <div className="chat-ctx-section-head">
          <h4>
            {isGroup
              ? t("chat.groupMembersBadge", {
                  count: conversation.participantCount,
                })
              : t("chat.profileSectionEmails")}
          </h4>
        </div>

        {isGroup ? (
          <div className="chat-ctx-email-list">
            {detail.participants.map((p) => (
              <div key={p.email} className="chat-ctx-email-row">
                <span
                  className={`chat-group-mini-avatar avatar-tone-${p.avatarTone}`}
                >
                  {p.avatarText}
                </span>
                <div style={{ minWidth: 0, flex: 1 }}>
                  <div className="text-xs font-medium truncate">{p.name}</div>
                  <div className="chat-ctx-email-addr truncate">{p.email}</div>
                </div>
              </div>
            ))}
          </div>
        ) : (
          <div className="chat-ctx-email-list">
            <div className="chat-ctx-email-row">
              <span className="chat-ctx-email-tag is-primary">
                {t("chat.primaryTag")}
              </span>
              <span className="chat-ctx-email-addr truncate">
                {conversation.primaryEmail}
              </span>
            </div>
            {conversation.alternateEmails.map((al) => (
              <div key={al} className="chat-ctx-email-row">
                <span className="chat-ctx-email-tag">{t("chat.aliasTag")}</span>
                <span className="chat-ctx-email-addr truncate">{al}</span>
              </div>
            ))}

            {conversation.contactId &&
              (addingAlias ? (
                <div className="chat-ctx-alias-form">
                  <input
                    type="email"
                    className="chat-ctx-alias-input"
                    value={aliasInput}
                    onChange={(e) => setAliasInput(e.target.value)}
                    placeholder={t("chat.addAliasPlaceholder")}
                    onKeyDown={(e) => {
                      if (e.key === "Enter") void handleBind();
                    }}
                  />
                  <button
                    type="button"
                    className="btn btn-sm btn-primary"
                    onClick={() => void handleBind()}
                  >
                    {t("chat.addAliasConfirm")}
                  </button>
                </div>
              ) : (
                <button
                  type="button"
                  className="chat-ctx-add-alias-btn"
                  onClick={() => setAddingAlias(true)}
                >
                  {t("chat.addAliasBtn")}
                </button>
              ))}
          </div>
        )}
      </div>

      {groupSuggestion && (
        <div className="chat-ctx-suggest-card">
          <div className="row" style={{ gap: 6 }}>
            <Icon name="sparkle" size={13} />
            <span className="chat-ctx-suggest-badge">
              {t("chat.groupSuggestBadge")}
            </span>
          </div>
          <p className="chat-ctx-suggest-reason">
            {groupSuggestion.reasonText}
          </p>
          <div className="chat-ctx-suggest-avatars">
            {groupSuggestion.members.map((m) => (
              <span
                key={m.email}
                className={`chat-group-mini-avatar avatar-tone-${m.avatarTone}`}
                title={`${m.name} <${m.email}>`}
              >
                {m.avatarText}
              </span>
            ))}
          </div>
          <button
            type="button"
            className="chat-ctx-suggest-btn"
            onClick={() => chat.startGroupFromSuggestion(groupSuggestion)}
          >
            {t("chat.groupSuggestAction")}
          </button>
        </div>
      )}
    </>
  );
}
