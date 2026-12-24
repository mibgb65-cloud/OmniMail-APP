import { useI18n } from "../../i18n";
import { useSending } from "../../state/transferProgress";
import { formatBytes } from "../../state/storageHelpers";
import { Icon } from "../common/Icon";
import { Tooltip } from "../common/Tooltip";

export function TopBarSendProgress() {
  const send = useSending();
  const { t } = useI18n();
  if (!send) return null;
  const uploading = send.stage === "uploading";
  const sent = send.stage === "sent";
  const waiting = send.stage === "confirming";
  const percent = uploading
    ? Math.floor((send.writtenBytes * 100) / send.totalBytes)
    : undefined;
  const label = sent
    ? t("toasts.mailDelivered")
    : waiting
      ? t("toasts.sendConfirming")
      : percent !== undefined
        ? t("toasts.sendUploading", { percent })
        : t("chat.outboxSending");
  const detail = uploading
    ? `${label} · ${formatBytes(send.writtenBytes)} / ${formatBytes(send.totalBytes)}`
    : label;
  return (
    <Tooltip label={detail}>
      <span
        className="send-progress"
        data-stage={send.stage}
        role={sent ? "status" : "progressbar"}
        aria-label={label}
        aria-valuenow={percent}
      >
        <span
          className="send-ring"
          aria-hidden="true"
          style={
            uploading
              ? {
                  background: `conic-gradient(currentColor ${percent}%, var(--border-strong) 0)`,
                }
              : undefined
          }
        >
          <Icon name={sent ? "check" : waiting ? "clock" : "send"} size={13} />
        </span>
        <span className="send-progress-label">{label}</span>
      </span>
    </Tooltip>
  );
}
