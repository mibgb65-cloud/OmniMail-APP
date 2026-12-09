import { useState } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { isWailsDesktop } from "../../../state/storageHelpers";
import type { MailItem, MailLabel } from "../../../types/mail";
import {
  canExtractMailSchedule,
  requestMailScheduleExtraction,
  useMailScheduleExtractEntry,
} from "../../calendar/calendarExtractBus";
import { Icon } from "../../common/Icon";
import { ProviderIcon } from "../../common/ProviderIcon";
import { Tooltip } from "../../common/Tooltip";
import { LabelPickerPopover } from "../LabelPickerPopover";
import { ReaderOtpBanner } from "./ReaderOtpBanner";

export function ReaderSubjectSection({
  mail,
  labels,
  translatedSubject,
  translationMode,
  targetLanguage,
}: {
  mail: MailItem;
  labels: MailLabel[];
  translatedSubject?: string;
  translationMode: string;
  targetLanguage?: string;
}) {
  const { t, localizeText } = useI18n();
  const { workspace, mailStore, aiStore } = useApp();
  const [pickerAnchor, setPickerAnchor] = useState<HTMLElement | null>(null);
  const extractState = useMailScheduleExtractEntry(mail.id);
  const showExtractChip =
    canExtractMailSchedule(
      mail,
      workspace.settings.aiEnabled,
      isWailsDesktop(),
      aiStore.isSensitiveBlocked(mail),
    ) && !extractState.active;

  const displaySubject = mail.subject.trim()
    ? localizeText(mail.subject)
    : t("common.noSubject");

  return (
    <>
      <div className="reader-badges-row">
        <div className="reader-badges-chips">
          <span className="pill pill-neutral reader-account-pill">
            <ProviderIcon provider={mail.provider} size={16} />
            <span>{mail.accountTag}</span>
          </span>
          {mail.meetingInvite && (
            <span className="pill pill-blue">
              {t("reader.calendarInvitePill")}
            </span>
          )}
          {labels.map((lbl) => {
            const dispName = localizeText(lbl.name);
            return (
              <span
                key={lbl.id}
                className="pill reader-label-chip"
                style={{
                  background: `${lbl.color}18`,
                  color: lbl.color,
                  border: `1px solid ${lbl.color}38`,
                }}
              >
                <span
                  className="reader-label-chip-dot"
                  style={{ background: lbl.color }}
                  aria-hidden="true"
                />
                <span>{dispName}</span>
                <button
                  type="button"
                  className="reader-label-chip-remove"
                  aria-label={t("labels.removeSubjectLabelAria", {
                    name: dispName,
                  })}
                  onClick={(e) => {
                    e.stopPropagation();
                    mailStore.toggleMailLabel([mail.id], lbl.id);
                  }}
                >
                  <Icon name="x" size={11} />
                </button>
              </span>
            );
          })}
          <Tooltip label={t("labels.addSubjectLabelTip")} shortcut="L">
            <button
              type="button"
              aria-label={t("labels.addSubjectLabelTip")}
              aria-expanded={pickerAnchor !== null}
              className={`reader-label-add-chip${pickerAnchor ? " is-open" : ""}`}
              onMouseDown={(e) => e.stopPropagation()}
              onClick={(e) => {
                e.stopPropagation();
                const el = e.currentTarget;
                setPickerAnchor((prev) => (prev ? null : el));
              }}
            >
              <Icon name="plus" size={11} />
            </button>
          </Tooltip>
          {mail.statusBadge && (
            <span className="pill pill-warning">
              {localizeText(mail.statusBadge)}
            </span>
          )}
        </div>
        <div className="reader-badges-tail">
          {showExtractChip && (
            <button
              type="button"
              className="reader-extract-schedule-chip"
              disabled={extractState.busy}
              onClick={() => requestMailScheduleExtraction(mail.id)}
            >
              <Icon name="sparkle" size={12} />
              <span>{t("calendar.extract")}</span>
            </button>
          )}
          <span className="reader-thread-meta">
            {mail.meetingInvite
              ? t("reader.calendarEventMeta")
              : t("reader.threadCountMeta", { count: mail.messages.length })}
          </span>
        </div>
      </div>

      {pickerAnchor && (
        <LabelPickerPopover
          mailIds={[mail.id]}
          anchorEl={pickerAnchor}
          onClose={() => setPickerAnchor(null)}
        />
      )}

      <h2
        className="reader-subject"
        title={translatedSubject ? displaySubject : undefined}
      >
        {translationMode === "translated" && translatedSubject
          ? translatedSubject
          : displaySubject}
      </h2>
      {translationMode === "bilingual" && translatedSubject && (
        <p className="reader-translated-subject" lang={targetLanguage}>
          {translatedSubject}
        </p>
      )}
      {mail.otp && <ReaderOtpBanner mail={mail} />}
    </>
  );
}
