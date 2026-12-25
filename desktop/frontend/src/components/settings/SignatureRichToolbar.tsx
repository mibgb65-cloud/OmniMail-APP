import { Button } from "../ui/button";
import { useState } from "react";
import { useI18n } from "../../i18n";
import { Icon } from "../common/Icon";
import { Tooltip } from "../common/Tooltip";
import { ComposeLinkPopover } from "../compose/ComposeLinkPopover";
import { FormatGlyph } from "../compose/ComposeToolbarIcons";
import { BASIC_FORMAT_BUTTONS } from "../compose/toolbar/ComposeToolbarDefs";
import { SignatureImageUrlPopover } from "./SignatureImageUrlPopover";
import type {
  SignatureActiveFormats,
  SignatureFormatCommand,
} from "./signatureEditorCommands";

const COLOR_SWATCHES = [
  "#0f172a",
  "#475569",
  "#2563eb",
  "#059669",
  "#d97706",
  "#dc2626",
];

const SIZE_OPTIONS = [
  ["2", "settings.signatureSizeSmall", "S"],
  ["3", "settings.signatureSizeNormal", "M"],
  ["4", "settings.signatureSizeLarge", "L"],
] as const;

interface SignatureToolbarProps {
  activeFormats: SignatureActiveFormats;
  linkOpen: boolean;
  linkInitialText: string;
  onFormat: (cmd: SignatureFormatCommand) => void;
  onTextColor: (hex: string) => void;
  onFontSize: (size: "2" | "3" | "4") => void;
  onOpenLink: () => void;
  onCloseLink: () => void;
  onConfirmLink: (url: string, text: string) => void;
  onOpenImage: () => void;
  onImageFile: (file: File) => void;
  onInsertImageUrl: (url: string) => void;
}

export function SignatureRichToolbar(props: SignatureToolbarProps) {
  const { t } = useI18n();
  const [imgOpen, setImgOpen] = useState(false);

  return (
    <div className="sig-rich-toolbar">
      <div className="compose-toolbar-group">
        {BASIC_FORMAT_BUTTONS.map((btn) => {
          const cmd = btn.cmd as SignatureFormatCommand;
          const activeKey = btn.activeKey as
            keyof SignatureActiveFormats | undefined;
          const isActive = activeKey ? props.activeFormats[activeKey] : false;
          const label = t(btn.labelKey);
          return (
            <Tooltip key={btn.cmd} label={label} shortcut={btn.shortcut}>
              <Button
                variant="plain"
                className={`compose-fmt-btn${isActive ? " active" : ""}`}
                aria-label={label}
                aria-pressed={activeKey ? isActive : undefined}
                onMouseDown={(e) => e.preventDefault()}
                onClick={() => props.onFormat(cmd)}
              >
                <FormatGlyph name={btn.glyph} />
              </Button>
            </Tooltip>
          );
        })}
      </div>

      <span className="compose-toolbar-divider" aria-hidden="true" />

      <div
        className="sig-color-group"
        role="group"
        aria-label={t("settings.signatureColorLabel")}
      >
        {COLOR_SWATCHES.map((hex) => (
          <Button
            variant="plain"
            key={hex}
            className="sig-color-dot"
            style={{ backgroundColor: hex }}
            aria-label={`${t("settings.signatureColorLabel")} ${hex}`}
            onMouseDown={(e) => e.preventDefault()}
            onClick={() => props.onTextColor(hex)}
          />
        ))}
      </div>

      <span className="compose-toolbar-divider" aria-hidden="true" />

      <div
        className="compose-toolbar-group"
        role="group"
        aria-label={t("settings.signatureSizeLabel")}
      >
        {SIZE_OPTIONS.map(([size, key, glyph]) => (
          <Tooltip key={size} label={t(key)}>
            <Button
              variant="plain"
              className="compose-fmt-btn sig-size-btn"
              aria-label={t(key)}
              onMouseDown={(e) => e.preventDefault()}
              onClick={() => props.onFontSize(size)}
            >
              {glyph}
            </Button>
          </Tooltip>
        ))}
      </div>

      <span className="compose-toolbar-divider" aria-hidden="true" />

      <div className="compose-toolbar-group compose-link-anchor">
        <Tooltip label={t("compose.fmtLink")}>
          <Button
            variant="plain"
            className={`compose-fmt-btn${props.linkOpen ? " active" : ""}`}
            aria-label={t("compose.fmtLink")}
            onMouseDown={(e) => e.preventDefault()}
            onClick={() => {
              setImgOpen(false);
              props.onOpenLink();
            }}
          >
            <FormatGlyph name="link" />
          </Button>
        </Tooltip>
        {props.linkOpen && (
          <ComposeLinkPopover
            initialText={props.linkInitialText}
            onConfirm={props.onConfirmLink}
            onClose={props.onCloseLink}
          />
        )}

        <Tooltip label={t("settings.signatureInsertImage")}>
          <Button
            variant="plain"
            className={`compose-fmt-btn${imgOpen ? " active" : ""}`}
            aria-label={t("settings.signatureInsertImage")}
            aria-expanded={imgOpen}
            onMouseDown={(e) => e.preventDefault()}
            onClick={() => {
              props.onCloseLink();
              if (!imgOpen) props.onOpenImage();
              setImgOpen((prev) => !prev);
            }}
          >
            <Icon name="image" size={14} />
          </Button>
        </Tooltip>
        {imgOpen && (
          <SignatureImageUrlPopover
            onConfirm={props.onInsertImageUrl}
            onFile={props.onImageFile}
            onClose={() => setImgOpen(false)}
          />
        )}

        <Tooltip label={t("compose.fmtClear")}>
          <Button
            variant="plain"
            className="compose-fmt-btn"
            aria-label={t("compose.fmtClear")}
            onMouseDown={(e) => e.preventDefault()}
            onClick={() => props.onFormat("removeFormat")}
          >
            <FormatGlyph name="clear" />
          </Button>
        </Tooltip>
      </div>
    </div>
  );
}
