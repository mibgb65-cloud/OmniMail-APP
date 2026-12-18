import { Button } from "../../ui/button";
import { Input } from "../../ui/input";
import { useEffect, useRef } from "react";
import { useI18n } from "../../../i18n";
import { Icon } from "../../common/Icon";
import { Tooltip } from "../../common/Tooltip";
import type { QuickReplyTargetController } from "./useQuickReplyTarget";

export interface QuickReplyTargetBarProps {
  target: QuickReplyTargetController;
  onOpenFullCompose: () => void;
}

export function QuickReplyTargetBar({
  target,
  onOpenFullCompose,
}: QuickReplyTargetBarProps) {
  const {
    recipients,
    invalidTokens,
    source,
    isEdited,
    canReset,
    editing,
    editInput,
    editError,
    startEdit,
    setEditInput,
    commitEdit,
    cancelEdit,
    resetTarget,
  } = target;
  const { t } = useI18n();
  const inputRef = useRef<HTMLInputElement | null>(null);

  useEffect(() => {
    if (editing) {
      inputRef.current?.focus();
      inputRef.current?.select();
    }
  }, [editing]);

  const hasValid = recipients.length > 0 && invalidTokens.length === 0;
  const summaryText = recipients.join(", ");
  const warnMessage =
    invalidTokens.length > 0
      ? t("reader.quickReplyInvalidTargetWarn", {
          invalid: invalidTokens.join(", "),
        })
      : t("reader.quickReplyMissingTargetWarn");

  if (editing) {
    return (
      <div
        className={`quick-reply-target-bar${editError ? " is-invalid" : ""}`}
        data-quick-reply-target="editing"
      >
        <div className="quick-reply-target-editor">
          <div className="quick-reply-target-editor-row">
            <span className="quick-reply-target-label">
              {t("reader.quickReplyTargetLabel")}
            </span>
            <Input
              variant="plain"
              ref={inputRef}
              type="text"
              className="quick-reply-target-input"
              aria-label={t("reader.quickReplyTargetInputAria")}
              placeholder={t("reader.quickReplyTargetPlaceholder")}
              value={editInput}
              onChange={(e) => setEditInput(e.target.value)}
              onKeyDown={(e) => {
                if (e.key === "Enter") {
                  e.preventDefault();
                  commitEdit();
                } else if (e.key === "Escape") {
                  e.preventDefault();
                  cancelEdit();
                }
              }}
            />
            <Button
              variant="default"
              size="sm"
              className="quick-reply-target-link"
              onMouseDown={(e) => e.preventDefault()}
              onClick={() => void commitEdit()}
            >
              {t("reader.quickReplyTargetConfirm")}
            </Button>
            <Button
              variant="ghost"
              size="sm"
              className="quick-reply-target-link"
              onMouseDown={(e) => e.preventDefault()}
              onClick={cancelEdit}
            >
              {t("reader.quickReplyTargetCancel")}
            </Button>
          </div>
          {editError && (
            <div className="quick-reply-target-error" role="alert">
              <Icon name="alertCircle" size={13} />
              <span>{editError}</span>
            </div>
          )}
        </div>
      </div>
    );
  }

  if (!hasValid) {
    return (
      <div
        className="quick-reply-target-bar is-invalid"
        data-quick-reply-target="invalid"
        role="alert"
      >
        <div className="quick-reply-target-warn">
          <span className="quick-reply-target-warn-main">
            <Icon name="alertCircle" size={14} />
            <span>{warnMessage}</span>
          </span>
          <span className="quick-reply-target-actions">
            <Button
              variant="secondary"
              size="sm"
              className="quick-reply-target-link"
              onMouseDown={(e) => e.preventDefault()}
              onClick={startEdit}
            >
              {t("reader.quickReplyFillRecipientBtn")}
            </Button>
            <Button
              variant="ghost"
              size="sm"
              className="quick-reply-target-link"
              onMouseDown={(e) => e.preventDefault()}
              onClick={onOpenFullCompose}
            >
              {t("reader.quickReplyOpenFullBtn")}
            </Button>
          </span>
        </div>
      </div>
    );
  }

  return (
    <div className="quick-reply-target-bar" data-quick-reply-target="valid">
      <div className="quick-reply-target-summary">
        <span className="quick-reply-target-label">
          {t("reader.quickReplyTargetLabel")}
        </span>
        <Tooltip label={summaryText} placement="top">
          <span className="quick-reply-target-list">{summaryText}</span>
        </Tooltip>
        {isEdited ? (
          <span className="quick-reply-target-badge">
            {t("reader.quickReplyTargetEditedBadge")}
          </span>
        ) : (
          source === "reply-to" && (
            <span className="quick-reply-target-badge">
              {t("reader.quickReplyTargetReplyToBadge")}
            </span>
          )
        )}
      </div>
      <div className="quick-reply-target-actions">
        {canReset && (
          <Button
            variant="ghost"
            size="sm"
            className="quick-reply-target-link"
            onMouseDown={(e) => e.preventDefault()}
            onClick={resetTarget}
          >
            {t("reader.quickReplyTargetReset")}
          </Button>
        )}
        <Button
          variant="ghost"
          size="sm"
          className="quick-reply-target-link"
          aria-label={t("reader.quickReplyEditTargetAria")}
          onMouseDown={(e) => e.preventDefault()}
          onClick={startEdit}
        >
          {t("reader.quickReplyEditTargetBtn")}
        </Button>
      </div>
    </div>
  );
}
