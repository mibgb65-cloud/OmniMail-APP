import { useI18n, type TranslationKey } from "../../../i18n";
import type { JmapPushState } from "../../../types/account";

const pushLabels: Record<JmapPushState, TranslationKey> = {
  idle: "jmap.idle",
  sse_connected: "jmap.live",
  polling_fallback: "jmap.polling",
  reconnecting: "jmap.reconnecting",
  disabled: "jmap.disabled",
};

export function JmapStatusBadge({
  state = "idle",
  detailed,
}: {
  state?: JmapPushState;
  detailed?: boolean;
}) {
  const { t } = useI18n();
  const live = state === "sse_connected";
  const polling = state === "polling_fallback";
  return (
    <span
      className="jmap-protocol-badge"
      data-push={state}
      title={t(pushLabels[state])}
    >
      {live && <span aria-hidden="true" className="jmap-live-dot" />}
      {t(
        detailed || (!live && !polling)
          ? pushLabels[state]
          : live
            ? "jmap.liveBadge"
            : "jmap.pollingBadge",
      )}
    </span>
  );
}
