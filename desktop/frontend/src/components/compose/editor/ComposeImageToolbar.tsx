import { useI18n } from "../../../i18n";
import { Icon } from "../../common/Icon";
import type { SelectedImageOverlay } from "./useComposeImageOverlay.ts";

const WIDTH_PRESETS: Array<{ label: string; value: string | null }> = [
  { label: "25%", value: "25%" },
  { label: "50%", value: "50%" },
  { label: "75%", value: "75%" },
  { label: "100%", value: null },
];

interface ComposeImageToolbarProps {
  overlay: SelectedImageOverlay;
  onResize: (width: string | null) => void;
  onRemove: () => void;
}

export function ComposeImageToolbar({
  overlay,
  onResize,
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
      {WIDTH_PRESETS.map((preset) => {
        const active = (overlay.width || null) === preset.value;
        return (
          <button
            key={preset.label}
            type="button"
            className={`compose-img-size-btn${active ? " active" : ""}`}
            onClick={() => onResize(preset.value)}
          >
            {preset.label}
          </button>
        );
      })}
      <span className="compose-img-bar-sep" aria-hidden="true" />
      <button
        type="button"
        className="compose-img-del-btn"
        aria-label={t("compose.removeInlineImageAria")}
        onClick={onRemove}
      >
        <Icon name="x" size={12} />
      </button>
    </div>
  );
}
