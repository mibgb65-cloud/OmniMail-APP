import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import type { ChatVipPin } from "../../../types/chat";
import { Icon } from "../../common/Icon";
import { ProviderIcon } from "../../common/ProviderIcon";
import { inferProviderFromEmail } from "./chatVisualHelpers";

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
  const { workspace } = useApp();
  if (pins.length === 0) return null;

  return (
    <div className="chat-vip-strip" aria-label={t("chat.vipLabel")}>
      <div className="chat-vip-strip-head">
        <span className="chat-vip-strip-label">
          <Icon name="star" size={12} className="chat-vip-star-icon" />
          <span>{t("chat.vipLabel")}</span>
        </span>
        <span className="chat-vip-strip-sub">{t("chat.vipSubHint")}</span>
      </div>
      <div className="chat-vip-scroll">
        {pins.map((pin) => {
          const active = selectedPeerKey === pin.peerKey;
          const provider = inferProviderFromEmail(
            pin.primaryEmail,
            workspace.accounts,
          );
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
                <span className="chat-vip-provider-badge" aria-hidden="true">
                  <ProviderIcon provider={provider} size={10} bare />
                </span>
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
