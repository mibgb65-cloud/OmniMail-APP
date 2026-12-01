import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { useChatView } from "../../../state/ChatViewContext";
import { originalReplyAction } from "../../ai/aiAnalysisPrompt";
import { CustomSelect } from "../../common/CustomSelect";
import { Icon } from "../../common/Icon";
import { ProviderIcon } from "../../common/ProviderIcon";
import { FadeTextarea } from "../../common/scroll-fade/FadeTextarea";
import { Tooltip } from "../../common/Tooltip";
import { formatAccountSendLabel } from "./chatVisualHelpers";

export function ChatComposerCapsule() {
  const { t } = useI18n();
  const app = useApp();
  const { workspace, viewport } = app;
  const chat = useChatView();

  const accountOptions = workspace.accounts.map((acc) => ({
    value: acc.id,
    label:
      viewport === "wide"
        ? t("chat.sentViaAccount", { account: formatAccountSendLabel(acc) })
        : acc.shortTag || acc.name,
    sublabel: acc.email,
    icon: <ProviderIcon provider={acc.provider} size={13} bare />,
  }));
  const currentAccount =
    workspace.accounts.find((a) => a.id === chat.composerAccountId) ??
    workspace.accounts[0];
  const receiveOnly = currentAccount?.sendMode === "receive-only";
  const hasText = Boolean(chat.composerText.trim());
  const peerName = chat.detail?.conversation.displayName || "";
  const anchorSubject =
    chat.anchorBubble?.normalizedTopic ||
    chat.detail?.conversation.latestSubject ||
    "";

  return (
    <div className="chat-composer-shell">
      <div className="chat-composer-capsule">
        <div className="chat-composer-meta-bar">
          <div className="chat-reply-context">
            <Icon name="reply" size={12} />
            {peerName && (
              <span className="chat-reply-target">
                {t("chat.replyToTarget", { name: peerName })}
              </span>
            )}
            {chat.newTopicMode ? (
              <input
                type="text"
                className="chat-new-topic-input"
                value={chat.newTopicSubject}
                onChange={(e) => chat.setNewTopicSubject(e.target.value)}
                placeholder={t("chat.newTopicPlaceholder")}
              />
            ) : (
              anchorSubject && (
                <span className="truncate">
                  · {t("chat.replyAnchorPrefix")}
                  {anchorSubject}
                </span>
              )
            )}
          </div>

          <div className="row" style={{ gap: 5, flexShrink: 0 }}>
            <button
              type="button"
              className={`chat-meta-pill-btn${chat.ccOpen ? " is-active" : ""}`}
              onClick={() => chat.setCcOpen(!chat.ccOpen)}
            >
              {t("chat.ccToggle")}
            </button>
            <button
              type="button"
              className={`chat-meta-pill-btn${chat.newTopicMode ? " is-active" : ""}`}
              onClick={() => chat.setNewTopicMode(!chat.newTopicMode)}
            >
              {chat.newTopicMode
                ? t("chat.replyModeToggle")
                : t("chat.newTopicToggle")}
            </button>
            {accountOptions.length > 0 && (
              <CustomSelect
                compact
                ariaLabel={t("chat.senderIdentityAria")}
                value={chat.composerAccountId}
                options={accountOptions}
                onChange={chat.setComposerAccountId}
              />
            )}
          </div>
        </div>

        {chat.ccOpen && (
          <div className="chat-composer-cc-row">
            <span>Cc</span>
            <input
              type="text"
              className="chat-cc-input"
              value={chat.ccInput}
              onChange={(e) => chat.setCcInput(e.target.value)}
              placeholder={t("chat.ccPlaceholder")}
            />
          </div>
        )}

        <FadeTextarea
          frameClassName="chat-composer-textarea-frame"
          surface="--chat-composer-surface"
          className="chat-composer-textarea"
          aria-label={t("chat.composerPlaceholder")}
          value={chat.composerText}
          onChange={(e) => chat.setComposerText(e.target.value)}
          placeholder={
            receiveOnly
              ? t("chat.receiveOnlyHint")
              : t("chat.composerPlaceholder")
          }
          onKeyDown={(e) => {
            if ((e.ctrlKey || e.metaKey) && e.key === "Enter" && !receiveOnly) {
              e.preventDefault();
              chat.sendCapsuleReply();
            }
          }}
        />

        <div className="chat-composer-footer">
          <div className="row" style={{ gap: 6 }}>
            <Tooltip label={t("chat.attachViaComposeTip")} placement="top">
              <button
                type="button"
                className="chat-composer-square-btn"
                aria-label={t("chat.attachViaComposeTip")}
                onClick={chat.promoteToRichCompose}
              >
                <Icon name="paperclip" size={13} />
              </button>
            </Tooltip>
            <button
              type="button"
              className="chat-composer-tool-btn is-ai"
              onClick={() => {
                if (chat.anchorBubble?.id) {
                  app.mailStore.openMail(chat.anchorBubble.id);
                }
                app.requestAiAction(
                  t("ai.generateReplyDraft"),
                  originalReplyAction(),
                );
              }}
            >
              <Icon name="sparkle" size={13} />
              <span>{t("chat.aiPolishBtn")}</span>
            </button>
            <Tooltip label={t("chat.richComposeTip")} placement="top">
              <button
                type="button"
                className="chat-composer-tool-btn"
                onClick={chat.promoteToRichCompose}
              >
                <Icon name="external" size={12} />
                <span>{t("chat.richComposeBtn")}</span>
              </button>
            </Tooltip>
          </div>

          <div className="row" style={{ gap: 10 }}>
            {viewport === "wide" && (
              <span className="chat-composer-kbd">Ctrl + Enter</span>
            )}
            <button
              type="button"
              className="chat-send-btn"
              disabled={!hasText || receiveOnly}
              onClick={chat.sendCapsuleReply}
            >
              <span>{t("chat.sendBtn")}</span>
              <Icon name="send" size={13} />
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}
