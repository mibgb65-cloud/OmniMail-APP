import type { useAgentQueue } from "../../../state/useAgentQueue";
import { useI18n } from "../../../i18n";
import { Button } from "../../ui/button";
import { Icon } from "../../common/Icon";

export function QueuedTurns({
  items,
}: {
  items: ReturnType<typeof useAgentQueue>;
}) {
  const { t } = useI18n();
  if (!items.queue.length) return null;
  return (
    <div className="agent-queue">
      <div className="row-between">
        <strong>
          {t("codexUi.queued")} · {items.queue.length}
        </strong>
        {items.paused && (
          <Button size="sm" variant="ghost" onClick={items.resume}>
            {t("codexUi.resumeQueue")}
          </Button>
        )}
      </div>
      {items.queue.map((item) => (
        <div className="row" key={item.id}>
          {item.approvalMode && (
            <span className="omni-queue-mode" data-mode={item.approvalMode}>
              {t(
                item.approvalMode === "auto" ? "omni.automatic" : "omni.manual",
              )}
            </span>
          )}
          <span className="truncate" title={item.text}>
            {item.text}
          </span>
          <Button
            variant="iconCompact"
            aria-label={t("codexUi.removeQueue")}
            onClick={() => items.remove(item.id)}
          >
            <Icon name="x" size={13} />
          </Button>
        </div>
      ))}
    </div>
  );
}
