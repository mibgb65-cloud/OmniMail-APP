import { useState } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { useChatView } from "../../../state/ChatViewContext";
import type { ChatConversationDetail } from "../../../types/chat";
import { ProviderIcon } from "../../common/ProviderIcon";
import { inferProviderFromEmail } from "./chatVisualHelpers";

export function ChatContextIdentitySection({
  detail,
}: {
  detail: ChatConversationDetail;
}) {
  const { t } = useI18n();
  const { workspace } = useApp();
  const chat = useChatView();
  const [addingAlias, setAddingAlias] = useState(false);
  const [aliasInput, setAliasInput] = useState("");
  const { conversation } = detail;
  const isGroup = conversation.kind === "group";
  const aliasTotal = 1 + conversation.alternateEmails.length;

  const handleBind = async () => {
    const ok = await chat.bindAlias(aliasInput);
    if (ok) {
      setAliasInput("");
      setAddingAlias(false);
    }
  };

  return (
    <div className="chat-ctx-section">
      <div className="chat-ctx-section-head">
        <h4>
          {isGroup
            ? t("chat.groupMembersBadge", {
                count: conversation.participantCount,
              })
            : t("chat.profileSectionEmails", { count: aliasTotal })}
        </h4>
        {!isGroup && conversation.contactId && !addingAlias && (
          <button
            type="button"
            className="chat-ctx-add-alias-btn"
            onClick={() => setAddingAlias(true)}
          >
            {t("chat.addAliasBtn")}
          </button>
        )}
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
            <ProviderIcon
              provider={inferProviderFromEmail(
                conversation.primaryEmail,
                workspace.accounts,
              )}
              size={22}
            />
            <span className="chat-ctx-email-addr truncate">
              {conversation.primaryEmail}
            </span>
            <span className="chat-ctx-email-tag is-primary">
              {t("chat.primaryTag")}
            </span>
          </div>
          {conversation.alternateEmails.map((al) => (
            <div key={al} className="chat-ctx-email-row">
              <ProviderIcon
                provider={inferProviderFromEmail(al, workspace.accounts)}
                size={22}
              />
              <span className="chat-ctx-email-addr truncate">{al}</span>
              <span className="chat-ctx-email-tag">{t("chat.aliasTag")}</span>
            </div>
          ))}

          {addingAlias && (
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
                autoFocus
              />
              <button
                type="button"
                className="btn btn-sm btn-primary"
                onClick={() => void handleBind()}
              >
                {t("chat.addAliasConfirm")}
              </button>
            </div>
          )}
        </div>
      )}
    </div>
  );
}
