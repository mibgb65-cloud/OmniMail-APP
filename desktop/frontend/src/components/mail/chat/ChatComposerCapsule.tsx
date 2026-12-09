import { useRef, useState } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { useChatView } from "../../../state/ChatViewContext";
import { isWailsDesktop } from "../../../state/storageHelpers";
import { useNativeFileDropSurface } from "../../../state/useNativeFileDropSurface";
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
  const [dragOver, setDragOver] = useState(false);
  const { setDropTargetEl, nativeDragging, clearNativeDrag } =
    useNativeFileDropSurface("chat-capsule", (payload) => {
      setDragOver(false);
      chat.mergeNativeDroppedCapsuleFiles(payload.files);
    });

  const accountOptions = workspace.accounts.map((acc) => ({
    value: acc.id,
    label:
      viewport === "wide"
        ? t("chat.sentViaAccount", { account: formatAccountSendLabel(acc) })
        : acc.shortTag || acc.name,
    sublabel: acc.email,
    icon: <ProviderIcon provider={acc.provider} size={13} bare />,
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
      <input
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

      <div
        ref={setDropTargetEl}
        data-file-drop-target="chat-capsule"
        className={`chat-composer-capsule${dragOver || nativeDragging ? " is-drag-over" : ""}`}
        onDragOver={(e) => {
          if (e.dataTransfer?.types?.includes("Files")) {
            e.preventDefault();
            e.dataTransfer.dropEffect = "copy";
            setDragOver(true);
          }
        }}
        onDragLeave={() => setDragOver(false)}
        onDrop={(e) => {
          setDragOver(false);
          clearNativeDrag();
          if (e.dataTransfer?.files?.length) {
            e.preventDefault();
            if (!isWailsDesktop()) {
              void chat.uploadCapsuleFiles(e.dataTransfer.files, false);
            }
          }
        }}
      >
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

        <ChatComposerInlineAi />
        <ChatCapsuleAttachmentsBar />
        <ChatSchedulePopover />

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
