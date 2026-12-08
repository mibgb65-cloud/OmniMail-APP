import { useCallback, useState } from "react";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { Icon } from "../common/Icon";
import { Tooltip } from "../common/Tooltip";
import { FormatGlyph } from "./ComposeToolbarIcons";
import type {
  ComposeActiveFormats,
  ComposeFormatCommand,
  ComposeHeadingLevel,
  ComposeLinkDraft,
  ComposeTextAlign,
} from "./editor/composeEditorTypes";
import { ComposeInsertGroup } from "./toolbar/ComposeInsertGroup";
import {
  BASIC_FORMAT_BUTTONS,
  LIST_BLOCK_BUTTONS,
  type FormatBtnDef,
} from "./toolbar/ComposeToolbarDefs";
import {
  ComposeToolbarMenus,
  type ToolbarPopoverKind,
} from "./toolbar/ComposeToolbarMenus";

interface ComposeToolbarProps {
  activeFormats: ComposeActiveFormats;
  linkPopoverOpen: boolean;
  linkDraft: ComposeLinkDraft;
  aiBusy?: boolean;
  onFormat: (cmd: ComposeFormatCommand) => void;
  onSetHeading: (level: ComposeHeadingLevel) => void;
  onSetFontSize: (size: string | null) => void;
  onSetTextColor: (color: string | null) => void;
  onSetBackgroundColor: (color: string | null) => void;
  onSetTextAlign: (align: ComposeTextAlign) => void;
  onOpenLinkPopover: () => void;
  onCloseLinkPopover: () => void;
  onConfirmLink: (url: string, displayText: string) => void;
  onRemoveLink: () => void;
  onInsertInlineImage: (
    url: string,
    contentId: string,
    filename: string,
  ) => void;
  onSaveSelection: () => void;
}

export function ComposeToolbar(props: ComposeToolbarProps) {
  const { composeStore } = useApp();
  const { t } = useI18n();
  const [openMenu, setOpenMenu] = useState<ToolbarPopoverKind>(null);
  const { onCloseLinkPopover, onOpenLinkPopover } = props;

  const closeMenus = useCallback(() => setOpenMenu(null), []);
  const toggleMenu = useCallback(
    (kind: Exclude<ToolbarPopoverKind, null>) => {
      onCloseLinkPopover();
      setOpenMenu((prev) => (prev === kind ? null : kind));
    },
    [onCloseLinkPopover],
  );

  const draft = composeStore.draft;
  if (!draft) return null;

  const renderGroup = (items: FormatBtnDef[]) =>
    items.map((btn) => {
      const isActive = btn.activeKey
        ? Boolean(props.activeFormats[btn.activeKey])
        : false;
      const label = t(btn.labelKey);
      return (
        <Tooltip key={btn.cmd} label={label} shortcut={btn.shortcut}>
          <button
            type="button"
            disabled={props.aiBusy}
            className={`compose-fmt-btn${isActive ? " active" : ""}`}
            aria-label={label}
            aria-pressed={btn.activeKey ? isActive : undefined}
            onMouseDown={(e) => e.preventDefault()}
            onClick={() => props.onFormat(btn.cmd)}
          >
            <FormatGlyph name={btn.glyph} />
          </button>
        </Tooltip>
      );
    });

  return (
    <div className="compose-toolbar">
      <div className="compose-toolbar-left">
        <div className="compose-toolbar-group">
          <Tooltip label={t("compose.fmtUndo")} shortcut="Ctrl+Z">
            <button
              type="button"
              disabled={props.aiBusy || !props.activeFormats.canUndo}
              className="compose-fmt-btn"
              aria-label={t("compose.fmtUndo")}
              onMouseDown={(e) => e.preventDefault()}
              onClick={() => props.onFormat("undo")}
            >
              <FormatGlyph name="undo" />
            </button>
          </Tooltip>
          <Tooltip label={t("compose.fmtRedo")} shortcut="Ctrl+Y">
            <button
              type="button"
              disabled={props.aiBusy || !props.activeFormats.canRedo}
              className="compose-fmt-btn"
              aria-label={t("compose.fmtRedo")}
              onMouseDown={(e) => e.preventDefault()}
              onClick={() => props.onFormat("redo")}
            >
              <FormatGlyph name="redo" />
            </button>
          </Tooltip>
        </div>
        <span className="compose-toolbar-divider" aria-hidden="true" />
        <ComposeToolbarMenus
          openMenu={openMenu}
          disabled={props.aiBusy}
          heading={props.activeFormats.heading}
          fontSize={props.activeFormats.fontSize}
          textColor={props.activeFormats.color}
          backgroundColor={props.activeFormats.backgroundColor}
          textAlign={props.activeFormats.textAlign}
          onToggleMenu={toggleMenu}
          onCloseMenus={closeMenus}
          onSetHeading={props.onSetHeading}
          onSetFontSize={props.onSetFontSize}
          onSetTextColor={props.onSetTextColor}
          onSetBackgroundColor={props.onSetBackgroundColor}
          onSetTextAlign={props.onSetTextAlign}
        />
        <span className="compose-toolbar-divider" aria-hidden="true" />
        <div className="compose-toolbar-group">
          {renderGroup(BASIC_FORMAT_BUTTONS)}
        </div>
        <span className="compose-toolbar-divider" aria-hidden="true" />
        <div className="compose-toolbar-group">
          {renderGroup(LIST_BLOCK_BUTTONS)}
        </div>
        <span className="compose-toolbar-divider" aria-hidden="true" />
        <ComposeInsertGroup
          linkActive={props.activeFormats.link}
          linkPopoverOpen={props.linkPopoverOpen}
          linkDraft={props.linkDraft}
          aiBusy={props.aiBusy}
          onBeforeOpenLink={() => {
            closeMenus();
            onOpenLinkPopover();
          }}
          onCloseLinkPopover={onCloseLinkPopover}
          onConfirmLink={props.onConfirmLink}
          onRemoveLink={props.onRemoveLink}
          onInsertInlineImage={props.onInsertInlineImage}
          onSaveSelection={props.onSaveSelection}
        />
      </div>

      <button
        type="button"
        className="btn btn-ai btn-sm"
        style={{ flexShrink: 0 }}
        onClick={() =>
          composeStore.updateDraft({ inlineAiOpen: !draft.inlineAiOpen })
        }
      >
        <Icon name="sparkle" size={13} />
        {t(draft.inlineAiOpen ? "compose.hideInlineAi" : "compose.inlineAiCta")}
      </button>
    </div>
  );
}
