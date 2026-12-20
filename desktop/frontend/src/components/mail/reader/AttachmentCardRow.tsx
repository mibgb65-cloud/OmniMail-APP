import { AddToConversation } from "../../ai/references/AddToConversation";
import { peekAttachment } from "./attachmentPreview";
import { Button } from "../../ui/button";
import { useI18n } from "../../../i18n";
import type { AttachmentItem } from "../../../types/mail";
import { AsyncStateGlyph } from "../../common/AsyncStateGlyph";
import { Icon } from "../../common/Icon";
import { Tooltip } from "../../common/Tooltip";
import "./attachment-card.css";

export type AttPhase = "idle" | "downloading" | "just-ready" | "error";

export function AttachmentCardRow({
  att,
  phase,
  progress,
  onPreview,
  onSaveAs,
}: {
  att: AttachmentItem;
  phase: AttPhase;
  progress?: number;
  onPreview: () => void;
  onSaveAs: () => void;
}) {
  const { t } = useI18n();
  const downloading = phase === "downloading";
  const subText = downloading
    ? progress && progress > 0
      ? t("reader.attDownloadingPct", { size: att.sizeText, pct: progress })
      : t("reader.attFetchingCache", { size: att.sizeText })
    : phase === "just-ready"
      ? t("reader.attCachedReady", { size: att.sizeText })
      : `${att.ext} · ${att.sizeText}${att.status === "remote" ? t("reader.attOnDemandSuffix") : ""}`;

  return (
    <div className="attachment-card" data-att-phase={phase}>
      <Button
        variant="plain"
        className="attachment-open"
        title={att.name}
        aria-disabled={downloading}
        aria-busy={downloading}
        aria-label={t("documentPreview.openNamed", { name: att.name })}
        data-image={att.kind === "image" || undefined}
        onPointerEnter={
          downloading ? undefined : (event) => peekAttachment(event, att)
        }
        onClick={downloading ? undefined : onPreview}
      >
        <span className="attachment-icon">
          {downloading ? (
            <AsyncStateGlyph status="loading" progress={progress} size={17} />
          ) : phase === "just-ready" ? (
            <AsyncStateGlyph status="success" size={17} />
          ) : (
            <Icon name={att.kind === "image" ? "image" : "file"} size={16} />
          )}
        </span>
        <span className="attachment-details">
          <strong className="truncate">{att.name}</strong>
          <span
            role="status"
            className={`truncate ${phase === "just-ready" ? "att-ready-pill" : ""}`}
          >
            {subText}
          </span>
        </span>
      </Button>

      <div className="attachment-actions" role="group" aria-label={att.name}>
        <Tooltip label={t("reader.attPreviewBtn")} placement="top">
          <Button
            variant="plain"
            aria-label={t("documentPreview.openNamed", { name: att.name })}
            disabled={downloading}
            onClick={onPreview}
          >
            <Icon name="eye" size={15} />
            <span>{t("reader.attPreviewBtn")}</span>
          </Button>
        </Tooltip>
        <Tooltip label={t("reader.attSaveToLocalTip")} placement="top">
          <Button
            variant="plain"
            aria-label={t("reader.attSaveAria", { name: att.name })}
            disabled={downloading}
            onClick={onSaveAs}
          >
            <Icon name="download" size={15} />
            <span>{t("overlays.attSaveAsBtn")}</span>
          </Button>
        </Tooltip>
        <AddToConversation
          item={{ kind: "attachment", id: att.id, label: att.name }}
        />
      </div>
    </div>
  );
}
