import { Button } from "../../ui/button";
import { useEffect, useRef } from "react";
import { useI18n } from "../../../i18n";
import { Tooltip } from "../../common/Tooltip";
import { FormatGlyph } from "../ComposeToolbarIcons";
import type {
  ComposeHeadingLevel,
  ComposeTextAlign,
} from "../editor/composeEditorTypes";
import { ColorAndAlignMenus } from "./ComposeColorAlignMenus";
import { FONT_SIZE_OPTIONS, HEADING_OPTIONS } from "./ComposeToolbarDefs";

export type ToolbarPopoverKind =
  "heading" | "fontSize" | "textColor" | "highlight" | "align" | null;

interface ComposeToolbarMenusProps {
  openMenu: ToolbarPopoverKind;
  disabled?: boolean;
  heading: ComposeHeadingLevel;
  fontSize: string;
  textColor: string;
  backgroundColor: string;
  textAlign: ComposeTextAlign;
  onToggleMenu: (kind: Exclude<ToolbarPopoverKind, null>) => void;
  onCloseMenus: () => void;
  onSetHeading: (level: ComposeHeadingLevel) => void;
  onSetFontSize: (size: string | null) => void;
  onSetTextColor: (color: string | null) => void;
  onSetBackgroundColor: (color: string | null) => void;
  onSetTextAlign: (align: ComposeTextAlign) => void;
}

export function ComposeToolbarMenus(props: ComposeToolbarMenusProps) {
  const { t } = useI18n();
  const rootRef = useRef<HTMLDivElement>(null);
  const { openMenu, onCloseMenus } = props;

  useEffect(() => {
    if (!openMenu) return;
    const onPointerDown = (e: MouseEvent) => {
      if (rootRef.current && !rootRef.current.contains(e.target as Node)) {
        onCloseMenus();
      }
    };
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        e.stopPropagation();
        onCloseMenus();
      }
    };
    document.addEventListener("mousedown", onPointerDown);
    document.addEventListener("keydown", onKeyDown);
    return () => {
      document.removeEventListener("mousedown", onPointerDown);
      document.removeEventListener("keydown", onKeyDown);
    };
  }, [onCloseMenus, openMenu]);

  const headingLabel =
    props.heading === 0 ? t("compose.headingShortP") : `H${props.heading}`;
  const sizeLabel = props.fontSize || t("compose.fontSizeDefault");

  return (
    <div ref={rootRef} className="compose-toolbar-group compose-menu-anchor">
      <div className="compose-menu-slot">
        <Tooltip label={t("compose.fmtHeading")}>
          <Button
            variant="plain"
            disabled={props.disabled}
            className={`compose-fmt-pill${openMenu === "heading" || props.heading > 0 ? " active" : ""}`}
            aria-label={t("compose.fmtHeading")}
            aria-expanded={openMenu === "heading"}
            onMouseDown={(e) => e.preventDefault()}
            onClick={() => props.onToggleMenu("heading")}
          >
            <span>{headingLabel}</span>
            <FormatGlyph name="chevronDown" />
          </Button>
        </Tooltip>
        {openMenu === "heading" && !props.disabled && (
          <div className="compose-fmt-popover" role="menu">
            {HEADING_OPTIONS.map((opt) => (
              <Button
                variant="plain"
                key={opt.level}
                role="menuitemradio"
                aria-checked={props.heading === opt.level}
                className={`compose-fmt-menu-item${props.heading === opt.level ? " active" : ""}`}
                onMouseDown={(e) => e.preventDefault()}
                onClick={() => {
                  props.onSetHeading(opt.level);
                  onCloseMenus();
                }}
              >
                <span className={`compose-heading-preview-h${opt.level}`}>
                  {t(opt.labelKey)}
                </span>
              </Button>
            ))}
          </div>
        )}
      </div>

      <div className="compose-menu-slot">
        <Tooltip label={t("compose.fmtFontSize")}>
          <Button
            variant="plain"
            disabled={props.disabled}
            className={`compose-fmt-pill${openMenu === "fontSize" || Boolean(props.fontSize) ? " active" : ""}`}
            aria-label={t("compose.fmtFontSize")}
            aria-expanded={openMenu === "fontSize"}
            onMouseDown={(e) => e.preventDefault()}
            onClick={() => props.onToggleMenu("fontSize")}
          >
            <span>{sizeLabel}</span>
            <FormatGlyph name="chevronDown" />
          </Button>
        </Tooltip>
        {openMenu === "fontSize" && !props.disabled && (
          <div className="compose-fmt-popover" role="menu">
            <Button
              variant="plain"
              role="menuitemradio"
              aria-checked={!props.fontSize}
              className={`compose-fmt-menu-item${!props.fontSize ? " active" : ""}`}
              onMouseDown={(e) => e.preventDefault()}
              onClick={() => {
                props.onSetFontSize(null);
                onCloseMenus();
              }}
            >
              {t("compose.fontSizeDefault")}
            </Button>
            {FONT_SIZE_OPTIONS.map((opt) => (
              <Button
                variant="plain"
                key={opt.label}
                role="menuitemradio"
                aria-checked={props.fontSize === opt.value}
                className={`compose-fmt-menu-item${props.fontSize === opt.value ? " active" : ""}`}
                onMouseDown={(e) => e.preventDefault()}
                onClick={() => {
                  props.onSetFontSize(opt.value);
                  onCloseMenus();
                }}
              >
                {opt.label}
              </Button>
            ))}
          </div>
        )}
      </div>

      <ColorAndAlignMenus
        openMenu={openMenu}
        disabled={props.disabled}
        textColor={props.textColor}
        backgroundColor={props.backgroundColor}
        textAlign={props.textAlign}
        onToggleMenu={props.onToggleMenu}
        onCloseMenus={onCloseMenus}
        onSetTextColor={props.onSetTextColor}
        onSetBackgroundColor={props.onSetBackgroundColor}
        onSetTextAlign={props.onSetTextAlign}
      />
    </div>
  );
}
