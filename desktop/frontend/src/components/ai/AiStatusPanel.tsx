import { Button } from "../ui/button";
import { useI18n, type TranslationKey } from "../../i18n";
import { useApp } from "../../state/AppContext";
import type { AiRunStatus } from "../../types/workspace";
import { Icon } from "../common/Icon";

const STATUS_META: Record<
  Exclude<AiRunStatus, "idle" | "processing">,
  {
    tone: "warning" | "danger";
    titleKey: TranslationKey;
    detailKey: TranslationKey;
    actionKey: TranslationKey;
  }
> = {
  error: {
    tone: "danger",
    titleKey: "ai.errFailedTitle",
    detailKey: "ai.errFailedDetail",
    actionKey: "ai.retryCurrentAction",
  },
  "invalid-key": {
    tone: "danger",
    titleKey: "ai.errInvalidKeyTitle",
    detailKey: "ai.errInvalidKeyDetail",
    actionKey: "ai.errInvalidKeyAction",
  },
  "quota-exceeded": {
    tone: "warning",
    titleKey: "ai.errQuotaTitle",
    detailKey: "ai.errQuotaDetail",
    actionKey: "ai.errQuotaAction",
  },
  unavailable: {
    tone: "warning",
    titleKey: "ai.errUnavailableTitle",
    detailKey: "ai.errUnavailableDetail",
    actionKey: "ai.errUnavailableAction",
  },
  "disabled-sensitive": {
    tone: "warning",
    titleKey: "ai.errSensitiveTitle",
    detailKey: "ai.errSensitiveDetail",
    actionKey: "ai.errSensitiveAction",
  },
};

export function AiStatusPanel({
  status,
  detail,
  onRetry,
}: {
  status: AiRunStatus;
  detail: string;
  onRetry: () => void;
}) {
  const { t } = useI18n();
  const { workspace, aiStore } = useApp();

  if (status === "processing") {
    return (
      <div className="ai-processing-row">
        <div className="ai-processing-copy" role="status">
          <span className="agent-thinking-label">
            {t("ai.processingTitle")}
          </span>
          <div className="ai-processing-hint">
            {t("ai.processingPrivacyHint")}
          </div>
        </div>
        <Button
          variant="ghost"
          size="sm"
          style={{ flexShrink: 0 }}
          onClick={() => aiStore.stopGeneration()}
        >
          {t("ai.stopGenerating")}
        </Button>
      </div>
    );
  }

  if (status === "idle") return null;

  const meta = STATUS_META[status];
  return (
    <div className={`ai-status-box ${meta.tone}`}>
      <div className="row-between">
        <strong>{t(meta.titleKey)}</strong>
        <Icon name="alertCircle" size={15} />
      </div>
      <div style={{ lineHeight: 1.5 }}>
        {status === "error" && detail ? detail : t(meta.detailKey)}
      </div>
      <div className="row">
        <Button
          variant="secondary"
          size="sm"
          onClick={() => {
            if (status === "invalid-key" || status === "quota-exceeded") {
              workspace.setOverlay({ type: "settings", tab: "ai" });
            } else if (status === "disabled-sensitive") {
              workspace.setOverlay({ type: "settings", tab: "privacy" });
            } else if (status === "unavailable") {
              aiStore.dismissStatus();
            } else {
              onRetry();
            }
          }}
        >
          {t(meta.actionKey)}
        </Button>
        <Button variant="ghost" size="sm" onClick={aiStore.dismissStatus}>
          {t("ai.dismissBtn")}
        </Button>
      </div>
    </div>
  );
}
