import { Button } from "../../ui/button";
import { useI18n } from "../../../i18n";
import { Icon } from "../../common/Icon";
import { Tooltip } from "../../common/Tooltip";

interface ImageLightboxControlsProps {
  zoomPct: number;
  fitMode: boolean;
  busyCopy: boolean;
  busySave: boolean;
  onZoomOut: () => void;
  onZoomIn: () => void;
  onFit: () => void;
  onRotate: () => void;
  onCopy: () => void;
  onSave: () => void;
}

export function LightboxNavButton({
  dir,
  ariaLabel,
  onTrigger,
}: {
  dir: "prev" | "next";
  ariaLabel: string;
  onTrigger: () => void;
}) {
  return (
    <Button
      variant="plain"
      className={`lightbox-nav-btn ${dir}`}
      aria-label={ariaLabel}
      onClick={(e) => {
        e.stopPropagation();
        onTrigger();
      }}
    >
      <Icon name={dir === "prev" ? "chevronLeft" : "chevronRight"} size={20} />
    </Button>
  );
}

export function ImageLightboxControls({
  zoomPct,
  fitMode,
  busyCopy,
  busySave,
  onZoomOut,
  onZoomIn,
  onFit,
  onRotate,
  onCopy,
  onSave,
}: ImageLightboxControlsProps) {
  const { t } = useI18n();
  return (
    <div
      className="lightbox-bottom-dock"
      onClick={(e) => e.stopPropagation()}
      onMouseDown={(e) => e.stopPropagation()}
    >
      <div className="lightbox-control-capsule" role="toolbar">
        <Tooltip
          label={t("imageLightbox.zoomOutTip")}
          shortcut="-"
          placement="top"
        >
          <Button
            variant="plain"
            className="lightbox-ctrl-btn"
            aria-label={t("imageLightbox.zoomOutTip")}
            onClick={onZoomOut}
          >
            <Icon name="minus" size={14} />
          </Button>
        </Tooltip>

        <span className="lightbox-zoom-pct">{zoomPct}%</span>

        <Tooltip
          label={t("imageLightbox.zoomInTip")}
          shortcut="+"
          placement="top"
        >
          <Button
            variant="plain"
            className="lightbox-ctrl-btn"
            aria-label={t("imageLightbox.zoomInTip")}
            onClick={onZoomIn}
          >
            <Icon name="plus" size={14} />
          </Button>
        </Tooltip>

        <span className="lightbox-ctrl-sep" aria-hidden="true" />

        <Tooltip
          label={t("imageLightbox.fitWindowTip")}
          shortcut="0"
          placement="top"
        >
          <Button
            variant="plain"
            className={`lightbox-ctrl-text-btn${fitMode ? " active" : ""}`}
            onClick={onFit}
          >
            {t("imageLightbox.fitWindowTip")}
          </Button>
        </Tooltip>

        <Tooltip
          label={t("imageLightbox.rotateRightTip")}
          shortcut="R"
          placement="top"
        >
          <Button
            variant="plain"
            className="lightbox-ctrl-btn"
            aria-label={t("imageLightbox.rotateRightTip")}
            onClick={onRotate}
          >
            <Icon name="refresh" size={14} />
          </Button>
        </Tooltip>

        <span className="lightbox-ctrl-sep" aria-hidden="true" />

        <Button
          variant="plain"
          className="lightbox-ctrl-text-btn"
          disabled={busyCopy}
          onClick={onCopy}
        >
          <Icon name="copy" size={13} />
          <span>{t("imageLightbox.copyImageBtn")}</span>
        </Button>

        <Button
          variant="plain"
          className="lightbox-ctrl-text-btn primary"
          disabled={busySave}
          onClick={onSave}
        >
          <Icon name="download" size={13} />
          <span>{t("imageLightbox.saveOriginalBtn")}</span>
        </Button>
      </div>
    </div>
  );
}
