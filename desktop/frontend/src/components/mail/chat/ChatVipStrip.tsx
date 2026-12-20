import { SenderAvatar } from "../SenderAvatar";
import { Button } from "../../ui/button";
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
      <div className="chat-vip-scroll">
        {pins.map((pin) => {
          const active = selectedPeerKey === pin.peerKey;
          return (
            <Button
              variant="plain"
              key={pin.peerKey}
              className={`chat-vip-item${active ? " is-active" : ""}`}
              onClick={() => onSelect(pin.peerKey)}
              title={`${pin.displayName} (${pin.primaryEmail})`}
            >
              <span
                className={`chat-vip-ring${pin.unreadCount > 0 ? " has-unread" : ""}`}
              >
                <SenderAvatar
                  className="chat-vip-avatar"
                  name={pin.displayName}
                  email={pin.primaryEmail}
                  avatarText={pin.avatarText}
                  avatarTone={pin.avatarTone}
                />
                {pin.unreadCount > 0 && (
                  <span className="chat-vip-unread-dot">
                    {pin.unreadCount > 9 ? "9+" : pin.unreadCount}
                  </span>
                )}
              </span>
              <span className="chat-vip-name truncate">{pin.displayName}</span>
            </Button>
          );
        })}
      </div>
    </div>
  );
}
