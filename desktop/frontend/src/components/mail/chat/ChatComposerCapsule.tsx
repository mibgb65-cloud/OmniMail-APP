import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { useChatView } from "../../../state/ChatViewContext";
import { originalReplyAction } from "../../ai/aiAnalysisPrompt";
import { CustomSelect } from "../../common/CustomSelect";
import { Icon } from "../../common/Icon";
import { FadeTextarea } from "../../common/scroll-fade/FadeTextarea";
import { Tooltip } from "../../common/Tooltip";

export function ChatComposerCapsule() {
  const { t } = useI18n();
  const app = useApp();
  const { workspace, viewport } = app;
  const chat = useChatView();

  const accountOptions = workspace.accounts.map((acc) => ({
    value: acc.id,
    label: acc.shortTag || acc.name,
    sublabel: acc.email,
  }));
  const currentAccount =
    workspace.accounts.find((a) => a.id === chat.composerAccountId) ??
    workspace.accounts[0];
  const receiveOnly = currentAccount?.sendMode === "receive-only";
  const hasText = Boolean(chat.composerText.trim());
  const anchorSubject =
    chat.anchorBubble?.normalizedTopic ||
    chat.detail?.conversation.latestSubject ||
    chat.detail?.conversation.displayName ||
    "";

  return (
    <div className="chat-composer-shell">
      <div className="chat-composer-capsule">
        <div className="chat-composer-meta-bar">
          <div className="row" style={{ gap: 6, minWidth: 0, flex: 1 }}>
            {accountOptions.length > 0 && (
              <CustomSelect
                compact
                showSublabelInTrigger={viewport === "wide"}
                ariaLabel={t("chat.senderIdentityAria")}
                value={chat.composerAccountId}
                options={accountOptions}
                onChange={chat.setComposerAccountId}
              />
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
                <span className="chat-anchor-badge truncate">
                  <Icon name="reply" size={11} />
                  <span>
                    {t("chat.replyAnchorPrefix")}
                    {anchorSubject}
                  </span>
                </span>
              )
            )}
          </div>

          <div className="row" style={{ gap: 4, flexShrink: 0 }}>
            <button
              type="button"
              className={`chat-meta-pill-btn${chat.newTopicMode ? " is-active" : ""}`}
              onClick={() => chat.setNewTopicMode(!chat.newTopicMode)}
            >
              {chat.newTopicMode
                ? t("chat.replyModeToggle")
                : t("chat.newTopicToggle")}
            </button>
            <button
              type="button"
              className={`chat-meta-pill-btn${chat.ccOpen ? " is-active" : ""}`}
              onClick={() => chat.setCcOpen(!chat.ccOpen)}
            >
              {t("chat.ccToggle")}
            </button>
          </div>
        </div>

        {chat.ccOpen && (
          <div className="chat-composer-cc-row">
            <span className="chat-cc-label">Cc</span>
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
            <Tooltip label={t("chat.richComposeTip")} placement="top">
              <button
                type="button"
                className="chat-composer-tool-btn"
                onClick={chat.promoteToRichCompose}
              >
                <Icon name="pen" size={13} />
                <span>{t("chat.richComposeBtn")}</span>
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
          </div>

          <div className="row" style={{ gap: 8 }}>
            {viewport === "wide" && <span className="kbd">Ctrl + Enter</span>}
            <button
              type="button"
              className="btn btn-sm btn-primary chat-send-btn"
              disabled={!hasText || receiveOnly}
              onClick={chat.sendCapsuleReply}
            >
              <Icon name="send" size={13} />
              <span>{t("chat.sendBtn")}</span>
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}
