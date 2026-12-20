import { Button } from "../../ui/button";
import { useI18n } from "../../../i18n";
import { useChatView } from "../../../state/ChatViewContext";
import { Icon } from "../../common/Icon";
import { resolveAttachmentVisual } from "./chatVisualHelpers";

export function ChatCapsuleAttachmentsBar() {
  const { t } = useI18n();
  const chat = useChatView();
  const { capsuleAttachments, capsuleSchedule } = chat;

  if (capsuleAttachments.length === 0 && !capsuleSchedule) return null;

  return (
    <div className="chat-capsule-chips-row">
      {capsuleSchedule && (
        <span className="chat-capsule-sched-chip">
          <Icon name="clock" size={12} />
          <span className="truncate">
            {t("chat.scheduleBadge", { time: capsuleSchedule.text })}
          </span>
          <Button
            variant="plain"
            className="chat-capsule-chip-remove"
            aria-label={t("chat.clearScheduleTip")}
            title={t("chat.clearScheduleTip")}
            onClick={chat.clearCapsuleSchedule}
          >
            <Icon name="x" size={11} />
          </Button>
        </span>
      )}

      {capsuleAttachments.map((att) => {
        const ext = att.name.split(".").pop() ?? "";
        const vis = resolveAttachmentVisual(undefined, ext);
        return (
          <span key={att.id} className="chat-capsule-att-chip">
            <Icon name={vis.icon} size={12} />
            <span className="truncate">{att.name}</span>
            <span className="chat-capsule-att-size">{att.sizeText}</span>
            <Button
              variant="plain"
              className="chat-capsule-chip-remove"
              aria-label={t("chat.removeAttachmentTip")}
              title={t("chat.removeAttachmentTip")}
              onClick={() => chat.removeCapsuleAttachment(att.id)}
            >
              <Icon name="x" size={11} />
            </Button>
          </span>
        );
      })}
    </div>
  );
}
