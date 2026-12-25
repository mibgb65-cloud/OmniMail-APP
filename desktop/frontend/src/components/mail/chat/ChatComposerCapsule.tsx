import { Button } from "../../ui/button";
import { Input } from "../../ui/input";
import { useRef } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { useChatView } from "../../../state/ChatViewContext";
import { useChatFileDrop } from "./useChatFileDrop";
import { CustomSelect } from "../../common/CustomSelect";
import { Icon } from "../../common/Icon";
import { ProviderIcon } from "../../common/ProviderIcon";
import { FadeTextarea } from "../../common/scroll-fade/FadeTextarea";
import { ChatCapsuleAttachmentsBar } from "./ChatCapsuleAttachmentsBar";
import { ChatComposerFooter } from "./ChatComposerFooter";
import { ChatComposerInlineAi } from "./ChatComposerInlineAi";
import { ChatSchedulePopover } from "./ChatSchedulePopover";
import { formatAccountSendLabel } from "./chatVisualHelpers";

export function ChatComposerCapsule() {
  const { t } = useI18n();
  const { workspace, viewport } = useApp();
  const chat = useChatView();
  const fileInputRef = useRef<HTMLInputElement | null>(null);
  const drop = useChatFileDrop();

  const accountOptions = workspace.accounts.map((acc) => ({
    value: acc.id,
    label:
      viewport === "wide"
        ? t("chat.sentViaAccount", { account: formatAccountSendLabel(acc) })
        : acc.shortTag || acc.name,
    sublabel: acc.email,
    icon: <ProviderIcon provider={acc.provider} size={16} />,
  }));
  const receiveOnly =
    (
      workspace.accounts.find((a) => a.id === chat.composerAccountId) ??
      workspace.accounts[0]
    )?.sendMode === "receive-only";
  const canSend =
    (Boolean(chat.composerText.trim()) || chat.capsuleAttachments.length > 0) &&
    !receiveOnly;
  const peerName = chat.detail?.conversation.displayName || "";
  const anchorSubject =
    chat.anchorBubble?.normalizedTopic ||
    chat.detail?.conversation.latestSubject ||
    "";
  const handleAttachClick = async () => {
    if (!(await chat.pickCapsuleFiles())) fileInputRef.current?.click();
  };

  return (
    <div className="chat-composer-shell">
      <Input
        variant="plain"
        ref={fileInputRef}
        type="file"
        multiple
        hidden
        onChange={(e) => {
          if (e.target.files?.length) {
            void chat.uploadCapsuleFiles(e.target.files, false);
            e.target.value = "";
          }
        }}
      />

      <div {...drop}>
        <div className="chat-composer-meta-bar">
          <div className="chat-reply-context">
            <Icon name="reply" size={12} />
            {peerName && (
              <span className="chat-reply-target truncate" title={peerName}>
                {t("chat.replyToTarget", { name: peerName })}
              </span>
            )}
            {chat.newTopicMode ? (
              <Input
                variant="plain"
                type="text"
                className="chat-new-topic-input"
                value={chat.newTopicSubject}
                onChange={(e) => chat.setNewTopicSubject(e.target.value)}
                placeholder={t("chat.newTopicPlaceholder")}
              />
            ) : (
              anchorSubject && (
                <span className="truncate">
                  ·{" "}
                  {/^(re|回复)\s*[:：]/i.test(anchorSubject)
                    ? ""
                    : t("chat.replyAnchorPrefix")}
                  {anchorSubject}
                </span>
              )
            )}
          </div>

          <div className="row chat-composer-identities">
            <Button
              variant="plain"
              className={`chat-meta-pill-btn${chat.ccOpen ? " is-active" : ""}`}
              onClick={() => chat.setCcOpen(!chat.ccOpen)}
            >
              {t("chat.ccToggle")}
            </Button>
            <Button
              variant="plain"
              className={`chat-meta-pill-btn${chat.newTopicMode ? " is-active" : ""}`}
              onClick={() => chat.setNewTopicMode(!chat.newTopicMode)}
            >
              {chat.newTopicMode
                ? t("chat.replyModeToggle")
                : t("chat.newTopicToggle")}
            </Button>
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

        <div className="chat-composer-extras">
          {chat.ccOpen && (
            <div className="chat-composer-cc-row">
              <span>{t("compose.ccLabel")}</span>
              <Input
                variant="plain"
                type="text"
                className="chat-cc-input"
                value={chat.ccInput}
                onChange={(e) => chat.setCcInput(e.target.value)}
                placeholder={t("chat.ccPlaceholder")}
              />
            </div>
          )}

          <ChatComposerInlineAi />
          <ChatCapsuleAttachmentsBar />
          <ChatSchedulePopover />
        </div>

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
          onPaste={(e) => {
            const files = Array.from(e.clipboardData?.files ?? []);
            if (files.length > 0) {
              e.preventDefault();
              void chat.uploadCapsuleFiles(files, true);
            }
          }}
          onKeyDown={(e) => {
            if ((e.ctrlKey || e.metaKey) && e.key === "Enter" && canSend) {
              e.preventDefault();
              chat.sendCapsuleReply();
            }
          }}
        />

        <ChatComposerFooter
          canSend={canSend}
          onAttachClick={() => void handleAttachClick()}
        />
      </div>
    </div>
  );
}
