import { useI18n } from "../../../i18n";
import { Tooltip } from "../../common/Tooltip";
import { FormatGlyph } from "../ComposeToolbarIcons";
import type { ComposeTextAlign } from "../editor/composeEditorTypes";
import {
  ALIGN_OPTIONS,
  HIGHLIGHT_COLOR_SWATCHES,
  TEXT_COLOR_SWATCHES,
} from "./ComposeToolbarDefs";
import type { ToolbarPopoverKind } from "./ComposeToolbarMenus";

interface ColorAndAlignMenusProps {
  openMenu: ToolbarPopoverKind;
  disabled?: boolean;
  textColor: string;
  backgroundColor: string;
  textAlign: ComposeTextAlign;
  onToggleMenu: (kind: Exclude<ToolbarPopoverKind, null>) => void;
  onCloseMenus: () => void;
  onSetTextColor: (color: string | null) => void;
  onSetBackgroundColor: (color: string | null) => void;
  onSetTextAlign: (align: ComposeTextAlign) => void;
}

export function ColorAndAlignMenus(props: ColorAndAlignMenusProps) {
  const { t } = useI18n();
  const { openMenu, onCloseMenus } = props;
  const currentAlign =
    ALIGN_OPTIONS.find((item) => item.align === props.textAlign) ??
    ALIGN_OPTIONS[0];

  return (
    <>
      <div className="compose-menu-slot">
        <Tooltip label={t("compose.fmtTextColor")}>
          <button
            type="button"
            disabled={props.disabled}
            className={`compose-fmt-btn${openMenu === "textColor" || Boolean(props.textColor) ? " active" : ""}`}
            aria-label={t("compose.fmtTextColor")}
            aria-expanded={openMenu === "textColor"}
            onMouseDown={(e) => e.preventDefault()}
            onClick={() => props.onToggleMenu("textColor")}
          >
            <FormatGlyph name="textColor" accentColor={props.textColor} />
          </button>
        </Tooltip>
        {openMenu === "textColor" && !props.disabled && (
          <div
            className="compose-fmt-popover compose-color-popover"
            role="menu"
          >
            <div className="compose-color-grid">
              {TEXT_COLOR_SWATCHES.map((hex) => (
                <button
                  key={hex}
                  type="button"
                  className={`compose-color-swatch${props.textColor.toLowerCase() === hex ? " active" : ""}`}
                  style={{ backgroundColor: hex }}
                  aria-label={hex}
                  onMouseDown={(e) => e.preventDefault()}
                  onClick={() => {
                    props.onSetTextColor(hex);
                    onCloseMenus();
                  }}
                />
              ))}
            </div>
            <button
              type="button"
              className="compose-fmt-menu-item compose-color-reset"
              onMouseDown={(e) => e.preventDefault()}
              onClick={() => {
                props.onSetTextColor(null);
                onCloseMenus();
              }}
            >
              {t("compose.colorReset")}
            </button>
          </div>
        )}
      </div>

      <div className="compose-menu-slot">
        <Tooltip label={t("compose.fmtHighlight")}>
          <button
            type="button"
            disabled={props.disabled}
            className={`compose-fmt-btn${openMenu === "highlight" || Boolean(props.backgroundColor) ? " active" : ""}`}
            aria-label={t("compose.fmtHighlight")}
            aria-expanded={openMenu === "highlight"}
            onMouseDown={(e) => e.preventDefault()}
            onClick={() => props.onToggleMenu("highlight")}
          >
            <FormatGlyph
              name="highlight"
              accentColor={props.backgroundColor || undefined}
            />
          </button>
        </Tooltip>
        {openMenu === "highlight" && !props.disabled && (
          <div
            className="compose-fmt-popover compose-color-popover"
            role="menu"
          >
            <div className="compose-color-grid">
              {HIGHLIGHT_COLOR_SWATCHES.map((hex) => (
                <button
                  key={hex}
                  type="button"
                  className={`compose-color-swatch${props.backgroundColor.toLowerCase() === hex ? " active" : ""}`}
                  style={{ backgroundColor: hex }}
                  aria-label={hex}
                  onMouseDown={(e) => e.preventDefault()}
                  onClick={() => {
                    props.onSetBackgroundColor(hex);
                    onCloseMenus();
                  }}
                />
              ))}
            </div>
            <button
              type="button"
              className="compose-fmt-menu-item compose-color-reset"
              onMouseDown={(e) => e.preventDefault()}
              onClick={() => {
                props.onSetBackgroundColor(null);
                onCloseMenus();
              }}
            >
              {t("compose.highlightReset")}
            </button>
          </div>
        )}
      </div>

      <div className="compose-menu-slot">
        <Tooltip label={t("compose.fmtAlign")}>
          <button
            type="button"
            disabled={props.disabled}
            className={`compose-fmt-btn${openMenu === "align" || props.textAlign !== "left" ? " active" : ""}`}
            aria-label={t("compose.fmtAlign")}
            aria-expanded={openMenu === "align"}
            onMouseDown={(e) => e.preventDefault()}
            onClick={() => props.onToggleMenu("align")}
          >
            <FormatGlyph name={currentAlign.glyph} />
          </button>
        </Tooltip>
        {openMenu === "align" && !props.disabled && (
          <div className="compose-fmt-popover" role="menu">
            {ALIGN_OPTIONS.map((opt) => (
              <button
                key={opt.align}
                type="button"
                role="menuitemradio"
                aria-checked={props.textAlign === opt.align}
                className={`compose-fmt-menu-item${props.textAlign === opt.align ? " active" : ""}`}
                onMouseDown={(e) => e.preventDefault()}
                onClick={() => {
                  props.onSetTextAlign(opt.align);
                  onCloseMenus();
                }}
              >
                <FormatGlyph name={opt.glyph} />
                <span>{t(opt.labelKey)}</span>
              </button>
            ))}
          </div>
        )}
      </div>
    </>
  );
}
