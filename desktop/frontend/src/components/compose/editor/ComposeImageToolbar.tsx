import { Button } from "../../ui/button";
import { useI18n } from "../../../i18n";
import { Icon } from "../../common/Icon";
import type { SelectedImageOverlay } from "./useComposeImageOverlay.ts";

const WIDTH_PRESETS: Array<{ label: string; value: string | null }> = [
  { label: "25%", value: "25%" },
  { label: "50%", value: "50%" },
  { label: "75%", value: "75%" },
  { label: "100%", value: "100%" },
];

interface ComposeImageToolbarProps {
  overlay: SelectedImageOverlay;
  onResize: (width: string | null) => void;
  onApplyAll: () => void;
  onRemove: () => void;
}

export function ComposeImageToolbar({
  overlay,
  onResize,
  onApplyAll,
  onRemove,
}: ComposeImageToolbarProps) {
  const { t } = useI18n();
  return (
    <div
      className="compose-img-action-bar"
      style={{ top: overlay.top, left: overlay.left }}
      role="toolbar"
      aria-label={t("compose.inlineImageActionsAria")}
      onMouseDown={(e) => e.preventDefault()}
    >
      <Button
        variant="plain"
        className="compose-img-size-btn"
        aria-pressed={!overlay.width}
        title={t("mailWorkflow.fitHint")}
        onClick={() => onResize(null)}
      >
        {t("mailWorkflow.fit")}
      </Button>
      {WIDTH_PRESETS.map((preset) => {
        const active = (overlay.width || null) === preset.value;
        return (
          <Button
            variant="plain"
            key={preset.label}
            aria-pressed={active}
            className={`compose-img-size-btn${active ? " active" : ""}`}
            onClick={() => onResize(preset.value)}
          >
            {preset.label}
          </Button>
        );
      })}
      {overlay.count > 1 && (
        <Button
          variant="plain"
          className="compose-img-size-btn"
          onClick={onApplyAll}
        >
          {t("mailWorkflow.applyAll", { count: overlay.count })}
        </Button>
      )}
      <span className="compose-img-bar-sep" aria-hidden="true" />
      <Button
        variant="plain"
        className="compose-img-del-btn"
        aria-label={t("compose.removeInlineImageAria")}
        onClick={onRemove}
      >
        <Icon name="x" size={12} />
      </Button>
    </div>
  );
}
