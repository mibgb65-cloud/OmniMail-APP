import { useState } from "react";
import { GetCodexQuota } from "../../../../bindings/omnimail/services/agentservice";
import { useI18n } from "../../../i18n";
import { Button } from "../../ui/button";
import { isWailsDesktop } from "../../../state/storageHelpers";
import "./codex-details.css";

export function CodexQuota() {
  const { t, lang } = useI18n();
  const [data, setData] = useState<Awaited<ReturnType<typeof GetCodexQuota>>>();
  const [busy, setBusy] = useState(false);
  if (!isWailsDesktop()) return null;
  const read = async () => {
    setBusy(true);
    try {
      setData(await GetCodexQuota());
    } catch {
      setData(null);
    } finally {
      setBusy(false);
    }
  };
  const format = new Intl.DateTimeFormat(lang, {
    month: "short",
    day: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  });
  const period = (minutes: number) => {
    if (minutes <= 0) return t("codexUi.quota");
    if (minutes % 1440 === 0) return t("codexUi.days", { n: minutes / 1440 });
    if (minutes % 60 === 0) return t("codexUi.hours", { n: minutes / 60 });
    return t("codexUi.minutes", { n: minutes });
  };
  return (
    <div className="codex-quota">
      <div className="row-between">
        <strong>{t("codexUi.quotaTitle")}</strong>
        <Button
          size="sm"
          variant="ghost"
          disabled={busy}
          onClick={() => void read()}
        >
          {t(
            busy
              ? "codexUi.processing"
              : data === undefined
                ? "codexUi.checkQuota"
                : "codexUi.refresh",
          )}
        </Button>
      </div>
      {data !== undefined && !data?.length && (
        <span role="status">{t("codexUi.noQuota")}</span>
      )}
      {data?.map((w, i) => (
        <div className="codex-quota-window" key={i}>
          <span>{period(w.windowDurationMins)}</span>
          <meter
            min={0}
            max={100}
            value={100 - w.usedPercent}
            aria-label={period(w.windowDurationMins)}
          />
          <span>
            {t("codexUi.remaining", { percent: 100 - w.usedPercent })}
          </span>
          {w.resetsAt > 0 && w.resetsAt < 8640000000000 && (
            <span>
              {t("codexUi.reset")} {format.format(w.resetsAt * 1000)}
            </span>
          )}
        </div>
      ))}
    </div>
  );
}
