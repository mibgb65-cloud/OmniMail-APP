import { Button } from "../../ui/button";
import { Input } from "../../ui/input";
import { useRef } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { newInvite } from "../../calendar/calendarDates";
import { Icon } from "../../common/Icon";
import { Tooltip } from "../../common/Tooltip";
import { ComposeLinkPopover } from "../ComposeLinkPopover";
import { ComposeSignatureButton } from "../ComposeSignatureButton";
import { FormatGlyph } from "../ComposeToolbarIcons";
import type { ComposeLinkDraft } from "../editor/composeEditorTypes";
import { useComposePickers } from "../useComposePickers";

interface ComposeInsertGroupProps {
  linkActive: boolean;
  linkPopoverOpen: boolean;
  linkDraft: ComposeLinkDraft;
  aiBusy?: boolean;
  onBeforeOpenLink: () => void;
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

export function ComposeInsertGroup(props: ComposeInsertGroupProps) {
  const { workspace, composeStore } = useApp();
  const { t } = useI18n();
  const fileInputRef = useRef<HTMLInputElement>(null);
  const { handlePickAttachments, handlePickImages, handleBrowserImageFiles } =
    useComposePickers(
      fileInputRef,
      props.onSaveSelection,
      props.onInsertInlineImage,
    );
  const draft = composeStore.draft;
  if (!draft) return null;

  return (
    <div className="compose-toolbar-group compose-link-anchor">
      <Tooltip label={t("compose.fmtLink")} shortcut="Ctrl+K">
        <Button
          variant="plain"
          disabled={props.aiBusy}
          className={`compose-fmt-btn${props.linkPopoverOpen || props.linkActive ? " active" : ""}`}
          aria-label={t("compose.fmtLink")}
          onMouseDown={(e) => e.preventDefault()}
          onClick={props.onBeforeOpenLink}
        >
          <FormatGlyph name="link" />
        </Button>
      </Tooltip>
      {props.linkPopoverOpen && !props.aiBusy && (
        <ComposeLinkPopover
          initialText={props.linkDraft.text}
          initialUrl={props.linkDraft.href}
          editingExisting={props.linkDraft.editingExisting}
          onConfirm={props.onConfirmLink}
          onRemove={props.onRemoveLink}
          onClose={props.onCloseLinkPopover}
        />
      )}
      <Tooltip label={t("compose.fmtImage")}>
        <Button
          variant="plain"
          disabled={props.aiBusy}
          className="compose-fmt-btn"
          aria-label={t("compose.fmtImage")}
          onMouseDown={(e) => e.preventDefault()}
          onClick={handlePickImages}
        >
          <Icon name="image" size={14} />
        </Button>
      </Tooltip>
      <Input
        variant="plain"
        ref={fileInputRef}
        type="file"
        accept="image/*"
        multiple
        hidden
        onChange={(e) => {
          handleBrowserImageFiles(e.target.files);
          e.target.value = "";
        }}
      />
      <Tooltip label={t("compose.addAttachment")}>
        <Button
          variant="plain"
          disabled={props.aiBusy}
          className="compose-fmt-btn"
          aria-label={t("compose.addAttachment")}
          onMouseDown={(e) => e.preventDefault()}
          onClick={handlePickAttachments}
        >
          <Icon name="paperclip" size={14} />
        </Button>
      </Tooltip>
      <ComposeSignatureButton aiBusy={props.aiBusy} />
      <Button
        variant="secondary"
        size="sm"
        className="cal-toolbar-invite"
        aria-pressed={Boolean(draft.calendarInvite?.enabled)}
        onClick={() =>
          composeStore.updateDraft({
            calendarInvite: draft.calendarInvite?.enabled
              ? undefined
              : newInvite(),
          })
        }
      >
        <Icon name="calendar" size={13} /> {t("calendar.invite")}
      </Button>
      <Button
        variant="ghost"
        size="sm"
        style={{ height: 26, padding: "0 8px", fontSize: 12 }}
        onClick={() =>
          workspace.setOverlay({
            type: "attachment-transfer",
            mode: "transfer",
          })
        }
      >
        {t("compose.transferQueue")}
      </Button>
    </div>
  );
}
