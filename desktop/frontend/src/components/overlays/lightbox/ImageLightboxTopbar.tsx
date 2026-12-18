import { Button } from "../../ui/button";
import { useEffect } from "react";
import { useI18n } from "../../../i18n";
import { Icon } from "../../common/Icon";
import { Tooltip } from "../../common/Tooltip";
interface ImageLightboxTopbarProps {
  name: string;
  indexPill: string | null;
  onClose: () => void;
}
export function ImageLightboxTopbar({
  name,
  indexPill,
  onClose,
}: ImageLightboxTopbarProps) {
  const { t } = useI18n();
  return (
    <header className="lightbox-topbar" onClick={(e) => e.stopPropagation()}>
      <span className="lightbox-filename truncate" title={name}>
        {name}
      </span>
      {indexPill && (
        <span className="lightbox-index" aria-live="polite">
          {indexPill}
        </span>
      )}
      <Tooltip
        label={t("imageLightbox.closeAria")}
        shortcut="Esc"
        placement="bottom"
      >
        <Button
          variant="plain"
          className="lightbox-close-btn"
          aria-label={t("imageLightbox.closeAria")}
          onClick={onClose}
        >
          <Icon name="x" size={21} />
        </Button>
      </Tooltip>
    </header>
  );
}

export function ImageLightboxErrorCard({ onRetry }: { onRetry: () => void }) {
  const { t } = useI18n();
  return (
    <div className="lightbox-error-card" onClick={(e) => e.stopPropagation()}>
      <Icon name="alertCircle" size={28} />
      <div className="lightbox-error-title">
        {t("imageLightbox.loadFailedTitle")}
      </div>
      <div className="lightbox-error-detail">
        {t("imageLightbox.loadFailedDetail")}
      </div>
      <Button variant="plain" className="lightbox-retry-btn" onClick={onRetry}>
        <Icon name="refresh" size={14} />
        <span>{t("imageLightbox.inlineImageRetryBtn")}</span>
      </Button>
    </div>
  );
}

export function useLightboxKeyboard(handlers: {
  canNavigate: boolean;
  onClose: () => void;
  onPrev: () => void;
  onNext: () => void;
  onZoomIn: () => void;
  onZoomOut: () => void;
  onFit: () => void;
  onRotate: () => void;
}) {
  const {
    canNavigate,
    onClose,
    onPrev,
    onNext,
    onZoomIn,
    onZoomOut,
    onFit,
    onRotate,
  } = handlers;

  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        e.preventDefault();
        e.stopPropagation();
        onClose();
      } else if (e.key === "ArrowLeft" && canNavigate) {
        e.preventDefault();
        onPrev();
      } else if (e.key === "ArrowRight" && canNavigate) {
        e.preventDefault();
        onNext();
      } else if (e.key === "+" || e.key === "=") {
        e.preventDefault();
        onZoomIn();
      } else if (e.key === "-") {
        e.preventDefault();
        onZoomOut();
      } else if (e.key === "0") {
        e.preventDefault();
        onFit();
      } else if (e.key === "r" || e.key === "R") {
        e.preventDefault();
        onRotate();
      }
    };
    window.addEventListener("keydown", onKeyDown, true);
    return () => window.removeEventListener("keydown", onKeyDown, true);
  }, [
    canNavigate,
    onClose,
    onFit,
    onNext,
    onPrev,
    onRotate,
    onZoomIn,
    onZoomOut,
  ]);
}
