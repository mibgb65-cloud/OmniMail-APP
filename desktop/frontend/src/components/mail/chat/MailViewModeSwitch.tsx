import { useI18n } from "../../../i18n";
import { useOptionalChatView } from "../../../state/ChatViewContext";
import { Icon } from "../../common/Icon";
import { Tooltip } from "../../common/Tooltip";

export function MailViewModeSwitch({
  readOnly = false,
}: {
  readOnly?: boolean;
}) {
  const { t } = useI18n();
  const chat = useOptionalChatView();
  if (!chat) return null;
  const { viewMode, setViewMode } = chat;

  return (
    <Tooltip label={t("chat.modeSwitchTip")} shortcut="Alt+V">
      <div
        className="mail-view-mode-switch"
        role="tablist"
        aria-label={t("chat.modeSwitchAria")}
        data-mode={viewMode}
      >
        <button
          type="button"
          role="tab"
          aria-selected={viewMode === "list"}
          className={`mail-view-mode-btn${viewMode === "list" ? " is-active" : ""}`}
          disabled={readOnly}
          onClick={() => setViewMode("list")}
        >
          <Icon name="listBullet" size={13} />
          <span>{t("chat.modeList")}</span>
        </button>
        <button
          type="button"
          role="tab"
          aria-selected={viewMode === "chat"}
          className={`mail-view-mode-btn${viewMode === "chat" ? " is-active" : ""}`}
          disabled={readOnly}
          onClick={() => setViewMode("chat")}
        >
          <Icon name="chatBubble" size={13} />
          <span>{t("chat.modeChat")}</span>
        </button>
      </div>
    </Tooltip>
  );
}
