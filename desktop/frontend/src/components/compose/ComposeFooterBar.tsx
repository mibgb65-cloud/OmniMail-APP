import { DialogHeader, DialogTitle, DialogFooter } from "../ui/dialog";
import { Badge } from "../ui/badge";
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
        {aiBusy && (
          <span className="cia-header-drafting-pill">
            <i className="cia-dot-pulse" aria-hidden="true" />
            <span>{t("compose.aiDraftingHeaderPill")}</span>
          </span>
        )}
        <Badge className="truncate">{savedAtText}</Badge>
      </div>
      <div className="row" style={{ gap: 6, flexShrink: 0 }}>
        <Tooltip label={t("compose.minimizeTip")}>
          <Button variant="ghost" size="sm" onClick={onMinimize}>
            <Icon name="minus" size={14} /> {t("compose.minimizeBtn")}
          </Button>
        </Tooltip>
        <Tooltip label={t("compose.closeKeepDraftTip")} shortcut="Esc">
          <Button
            variant="iconOutline"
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
  onDiscard,
}: ComposeFooterBarProps) {
  const { t } = useI18n();
  return (
    <DialogFooter className="compose-footer-fixed">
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
          variant="secondary"
          disabled={aiBusy || receiveOnly}
          onClick={onSchedule}
        >
          <Icon name="clock" size={13} /> {t("compose.scheduleSendBtn")}
        </Button>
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
        <span className={`kbd${aiBusy || receiveOnly ? " is-muted" : ""}`}>
          Ctrl + Enter
        </span>
        {!isCompact && !aiBusy && !receiveOnly && (
          <span className="text-xs text-muted">
            {t("compose.quickSendHint")}
          </span>
        )}
        <Tooltip label={t("compose.deleteDraftTip")} placement="top">
          <Button
            variant="iconOutline"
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
