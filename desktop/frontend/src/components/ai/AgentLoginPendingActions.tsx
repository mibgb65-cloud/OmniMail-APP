import { Button } from "../ui/button";
import { useState } from "react";
import { useI18n } from "../../i18n";
import { agentApi } from "../../services/backendClient";

export function AgentCancelLoginButton({
  loggingIn,
  onCancel,
}: {
  loggingIn: boolean;
  onCancel?: () => void;
}) {
  const { t } = useI18n();
  if (!loggingIn || !onCancel) return null;
  return (
    <Button variant="secondary" size="sm" onClick={onCancel}>
      {t("agentCopilot.guideCancelLoginBtn")}
    </Button>
  );
}

export function AgentLoginUrlFallback({
  loggingIn,
  authUrl,
}: {
  loggingIn: boolean;
  authUrl?: string;
}) {
  const { t } = useI18n();
  const [copied, setCopied] = useState(false);
  if (!loggingIn || !authUrl) return null;

  const handleCopy = async () => {
    try {
      await navigator.clipboard?.writeText(authUrl);
      setCopied(true);
      window.setTimeout(() => setCopied(false), 2000);
    } catch {
      // 忽略剪贴板权限拒绝
    }
  };

  return (
    <div
      style={{
        display: "flex",
        flexDirection: "column",
        gap: 5,
        marginTop: 6,
        padding: "7px 9px",
        borderRadius: 8,
        background: "var(--bg-subtle, rgba(15, 23, 42, 0.04))",
        border: "1px dashed var(--border-default)",
      }}
    >
      <span className="text-xs text-muted">
        {copied
          ? t("agentCopilot.guideCopiedLoginUrlToast")
          : t("agentCopilot.guideLoginUrlReadyHint")}
      </span>
      <div className="row" style={{ gap: 6, flexWrap: "wrap" }}>
        <Button
          variant="secondary"
          size="sm"
          onClick={() => void agentApi.openExternalUrl(authUrl)}
        >
          {t("agentCopilot.guideOpenBrowserFallbackBtn")}
        </Button>
        <Button variant="ghost" size="sm" onClick={() => void handleCopy()}>
          {t("agentCopilot.guideCopyLoginUrlBtn")}
        </Button>
      </div>
    </div>
  );
}
