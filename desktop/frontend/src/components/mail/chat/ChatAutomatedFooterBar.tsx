import { Button } from "../../ui/button";
import { useI18n } from "../../../i18n";
import { useChatView } from "../../../state/ChatViewContext";
import { Icon } from "../../common/Icon";
import { ChatComposerCapsule } from "./ChatComposerCapsule";

export function ChatAutomatedFooterBar() {
  const { t } = useI18n();
  const chat = useChatView();
  const conv = chat.detail?.conversation;
  if (!conv) return null;

  const peerKey = conv.peerKey;
  const isAutomated = conv.kind === "automated";
  const hasActiveDraft =
    Boolean(chat.composerText.trim()) ||
    chat.capsuleAttachments.length > 0 ||
    Boolean(chat.expandedReplyPeers[peerKey]);

  if (!isAutomated || hasActiveDraft) {
    return <ChatComposerCapsule />;
  }

  return (
    <div className="chat-automated-footer-bar">
      <div className="chat-automated-footer-hint truncate">
        <Icon name="bell" size={13} />
        <span className="truncate">{t("chat.automatedReadonlyHint")}</span>
      </div>
      <div className="chat-automated-footer-actions">
        <Button
          variant="plain"
          className="chat-auto-bar-btn"
          onClick={() => void chat.switchPeerCategory(peerKey, "direct")}
        >
          <Icon name="chatBubble" size={12} />
          <span>{t("chat.moveToDirect")}</span>
        </Button>
        <Button
          variant="plain"
          className="chat-auto-bar-btn is-primary"
          onClick={() => chat.expandAutomatedComposer(peerKey)}
        >
          <Icon name="reply" size={12} />
          <span>{t("chat.expandReplyComposerBtn")}</span>
        </Button>
      </div>
    </div>
  );
}
