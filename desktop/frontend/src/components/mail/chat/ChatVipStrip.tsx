import { useI18n } from "../../../i18n";
import type { ChatVipPin } from "../../../types/chat";

export function ChatVipStrip({
  pins,
  selectedPeerKey,
  onSelect,
}: {
  pins: ChatVipPin[];
  selectedPeerKey: string;
  onSelect: (peerKey: string) => void;
}) {
  const { t } = useI18n();
  if (pins.length === 0) return null;

  return (
    <div className="chat-vip-strip" aria-label={t("chat.vipLabel")}>
      <div className="chat-vip-strip-head">
        <span className="chat-vip-strip-label">{t("chat.vipLabel")}</span>
      </div>
      <div className="chat-vip-scroll">
        {pins.map((pin) => {
          const active = selectedPeerKey === pin.peerKey;
          return (
            <button
              key={pin.peerKey}
              type="button"
              className={`chat-vip-item${active ? " is-active" : ""}`}
              onClick={() => onSelect(pin.peerKey)}
              title={`${pin.displayName} (${pin.primaryEmail})`}
            >
              <span
                className={`chat-vip-ring avatar-tone-${pin.avatarTone}${pin.unreadCount > 0 ? " has-unread" : ""}`}
              >
                <span className="chat-vip-avatar">{pin.avatarText}</span>
                {pin.unreadCount > 0 && (
                  <span className="chat-vip-unread-dot">
                    {pin.unreadCount > 9 ? "9+" : pin.unreadCount}
                  </span>
                )}
              </span>
              <span className="chat-vip-name truncate">{pin.displayName}</span>
            </button>
          );
        })}
      </div>
    </div>
  );
}
