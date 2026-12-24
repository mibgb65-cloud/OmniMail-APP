import { Badge } from "../ui/badge";
import { Button } from "../ui/button";
import { useI18n } from "../../i18n";
import type { MuseThreadSummary } from "../../types/muse";
import {
  formatAgentMailTime,
  parseMailAddressDisplay,
} from "../../utils/agentMailFormat";
import { SenderAvatar } from "../mail/SenderAvatar";

export function MuseThreadRow({
  item,
  selected,
  compact,
  onSelectThread,
}: {
  item: MuseThreadSummary;
  selected: boolean;
  compact: boolean;
  onSelectThread: (id: string) => void;
}) {
  const { lang, t } = useI18n();
  const rawSender =
    item.lastFromName || item.lastFrom || item.participants[0] || "";
  const parsed = parseMailAddressDisplay(rawSender);
  const sender = parsed.name || parsed.email || t("muse.unknownSenderFallback");
  const timeStr =
    item.timeKnown && item.createdAtMs > 0
      ? formatAgentMailTime(
          new Date(item.createdAtMs).toISOString(),
          lang,
          "list",
        )
      : t("muse.timeUnknown");

  return (
    <Button
      variant="plain"
      className={`mail-card muse-thread-card ${selected ? "selected" : ""}`}
      aria-pressed={selected}
      onClick={() => onSelectThread(item.id)}
    >
      <SenderAvatar
        name={sender}
        email={parsed.email || parseMailAddressDisplay(item.lastFrom).email}
        className="agent-list-avatar"
      />
      <div className="mail-card-sender">
        <span className="truncate">{sender}</span>
      </div>
      <span className="source-tag truncate" data-provider="muse">
        Muse
      </span>
      <span className="mail-card-time">{timeStr}</span>
      <div className="mail-card-subject truncate">
        {item.subject || t("muse.noSubjectFallback")}
      </div>
      <Badge className="mail-meta-pill">
        {t("muse.messageCountBadge", { count: item.messageCount })}
      </Badge>
      {!compact && item.preview && (
        <div className="mail-card-snippet">{item.preview}</div>
      )}
    </Button>
  );
}
