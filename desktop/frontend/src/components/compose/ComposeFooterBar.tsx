import { DialogHeader, DialogTitle, DialogFooter } from "../ui/dialog";
import { Button } from "../ui/button";
import { useI18n } from "../../i18n";
import type { ComposeDraftState } from "../../types/settings";
import { Icon } from "../common/Icon";
import { Tooltip } from "../common/Tooltip";

interface ComposeHeaderProps {
  mode: ComposeDraftState["mode"];
  savedAtText: string;
  aiBusy?: boolean;
  onMinimize: () => void;
}

export function ComposeHeader({
  mode,
  savedAtText,
  aiBusy = false,
  onMinimize,
}: ComposeHeaderProps) {
  const { t } = useI18n();
  const modeTitle =
    mode === "new"
      ? t("compose.newMailTitle")
      : mode === "forward"
        ? t("compose.forwardMailTitle")
        : t("compose.replyMailTitle");
  return (
    <DialogHeader className="compose-modal-header">
      <div className="row" style={{ gap: 8, minWidth: 0 }}>
        <DialogTitle className="truncate">{modeTitle}</DialogTitle>
        <span className="compose-saved truncate" title={savedAtText}>
          {savedAtText}
        </span>
      </div>
      <div className="row" style={{ gap: 6, flexShrink: 0 }}>
        <Tooltip label={t("compose.minimizeTip")}>
          <Button
            variant="ghost"
            size="sm"
            className="compose-minimize"
            aria-label={t("compose.minimizeBtn")}
            onClick={onMinimize}
          >
            <Icon name="minus" size={14} />
            <span>{t("compose.minimizeBtn")}</span>
          </Button>
        </Tooltip>
        <Tooltip
          label={t("compose.closeKeepDraftTip")}
          shortcut={aiBusy ? undefined : "Esc"}
        >
          <Button
            variant="icon"
            style={{ width: 28, height: 28 }}
            aria-label={t("compose.closeComposeAria")}
            onClick={onMinimize}
          >
            <Icon name="x" size={14} />
          </Button>
        </Tooltip>
      </div>
    </DialogHeader>
  );
}

interface ComposeFooterBarProps {
  calendarInvite?: boolean;
  scheduledAt?: string;
  isCompact: boolean;
  aiBusy?: boolean;
  receiveOnly?: boolean;
  onSend: () => void;
  onSchedule: () => void;
  onCancelSchedule: () => void;
  onDiscard: () => void;
}

export function ComposeFooterBar({
  calendarInvite,
  scheduledAt,
  isCompact,
  aiBusy = false,
  receiveOnly = false,
  onSend,
  onSchedule,
  onCancelSchedule,
  onDiscard,
}: ComposeFooterBarProps) {
  const { t } = useI18n();
  return (
    <DialogFooter
      className="compose-footer-fixed"
      data-scheduled={Boolean(scheduledAt)}
    >
      <div className="row" style={{ gap: 8, minWidth: 0 }}>
        <Button
          className="compose-send"
          disabled={aiBusy || receiveOnly}
          onClick={onSend}
        >
          <span>
            {scheduledAt
              ? t("compose.confirmScheduleSend")
              : t(calendarInvite ? "calendar.send" : "compose.sendBtn")}
          </span>
          <Icon name="send" size={13} />
        </Button>
        <Button
          variant="ghost"
          disabled={aiBusy || receiveOnly}
          onClick={onSchedule}
        >
          <Icon name="clock" size={13} />
          {t(
            scheduledAt ? "compose.editScheduleBtn" : "compose.scheduleSendBtn",
          )}
        </Button>
        {scheduledAt && (
          <Button variant="ghost" disabled={aiBusy} onClick={onCancelSchedule}>
            <Icon name="x" size={13} />
            {t("reader.cancelSchedule")}
          </Button>
        )}
        {receiveOnly ? (
          <span className="text-xs text-muted">
            {t("onboarding.oauthOutlookSendBlocked")}
          </span>
        ) : (
          aiBusy &&
          !isCompact && (
            <span className="cia-footer-lock-hint truncate">
              {t("compose.footerSendLockedHint")}
            </span>
          )
        )}
      </div>

      <div className="row" style={{ gap: 8, flexShrink: 0 }}>
        {!aiBusy && !receiveOnly && (
          <>
            <span className="kbd">Ctrl + Enter</span>
            {!isCompact && (
              <span className="text-xs text-muted">
                {t("compose.quickSendHint")}
              </span>
            )}
          </>
        )}
        <Tooltip label={t("compose.deleteDraftTip")} placement="top">
          <Button
            variant="icon"
            style={{ width: 32, height: 32, color: "var(--status-danger)" }}
            aria-label={t("compose.deleteDraftTip")}
            onClick={onDiscard}
          >
            <Icon name="trash" size={14} />
          </Button>
        </Tooltip>
      </div>
    </DialogFooter>
  );
}
