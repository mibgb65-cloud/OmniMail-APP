import { Button } from "../../ui/button";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { useChatView } from "../../../state/ChatViewContext";
import { Icon } from "../../common/Icon";
import { Tooltip } from "../../common/Tooltip";

export function ChatComposerFooter({
  canSend,
  onAttachClick,
}: {
  canSend: boolean;
  onAttachClick: () => void;
}) {
  const { t } = useI18n();
  const { viewport } = useApp();
  const chat = useChatView();

  return (
    <div className="chat-composer-footer">
      <div className="row chat-composer-tools">
        <Tooltip label={t("chat.attachViaComposeTip")} placement="top">
          <Button
            variant="plain"
            className={`chat-composer-square-btn${chat.capsuleAttachments.length > 0 ? " is-active" : ""}`}
            aria-label={t("chat.attachViaComposeTip")}
            onClick={onAttachClick}
          >
            <Icon name="paperclip" size={13} />
          </Button>
        </Tooltip>
        <Tooltip label={t("chat.scheduleTip")} placement="top">
          <Button
            variant="plain"
            className={`chat-composer-square-btn${chat.scheduleOpen || chat.capsuleSchedule ? " is-active" : ""}`}
            aria-label={t("chat.scheduleTip")}
            onClick={() => chat.setScheduleOpen(!chat.scheduleOpen)}
          >
            <Icon name="clock" size={13} />
          </Button>
        </Tooltip>
        <Button
          variant="plain"
          aria-label={t("chat.aiPolishBtn")}
          className={`chat-composer-tool-btn is-ai${chat.inlineAiOpen ? " is-active" : ""}`}
          onClick={() => chat.setInlineAiOpen(!chat.inlineAiOpen)}
        >
          <Icon name="omniAi" size={15} />
          <span>{t("chat.aiPolishBtn")}</span>
        </Button>
        <Tooltip label={t("chat.richComposeTip")} placement="top">
          <Button
            variant="plain"
            aria-label={t("chat.richComposeBtn")}
            className="chat-composer-tool-btn"
            onClick={chat.promoteToRichCompose}
          >
            <Icon name="external" size={12} />
            <span>{t("chat.richComposeBtn")}</span>
          </Button>
        </Tooltip>
      </div>

      <div className="row" style={{ gap: 10 }}>
        {viewport === "wide" && (
          <span className="chat-composer-kbd">Ctrl + Enter</span>
        )}
        <Button
          variant="plain"
          className="chat-send-btn"
          disabled={!canSend}
          onClick={chat.sendCapsuleReply}
        >
          <span>{t("chat.sendBtn")}</span>
          <Icon name="send" size={13} />
        </Button>
      </div>
    </div>
  );
}
