import { DialogOverlay, DialogContent } from "../ui/dialog";
import { createPortal } from "react-dom";
import { LazyComposeEditor } from "./LazyComposeEditor";
import { useCallback, useRef, useState } from "react";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { useValuePresence } from "../../state/usePresence";
import { FadeScroll } from "../common/scroll-fade/FadeScroll";
import { ComposeAttachmentsBar } from "./ComposeAttachmentsBar";
import {
  ComposeCalendarCard,
  composeRecipientOrCalendarIssue,
} from "./ComposeCalendarCard";
import { ComposeDropOverlay } from "./ComposeDropOverlay";
import { ComposeFooterBar, ComposeHeader } from "./ComposeFooterBar";
import { ComposeHeaderFields } from "./ComposeHeaderFields";
import { ComposeInlineAiBar } from "./ComposeInlineAiBar";
import type { ComposeRichEditorHandle } from "./ComposeRichEditor";
import { ComposeToolbar } from "./ComposeToolbar";
import { EMPTY_ACTIVE_FORMATS } from "./editor/composeEditorTypes";
import { useComposeLinkPopoverState } from "./editor/useComposeLinkPopoverState";
import { useComposeDropZone } from "./useComposeDropZone";
import { useInlineComposeAi } from "./useInlineComposeAi";
import { useDraftSchedule } from "./useDraftSchedule";

export function ComposeEditor({ popup }: { popup: boolean }) {
  const { viewport, workspace, composeStore, toastStore, sendMailWithUndo } =
    useApp();
  const { t, formatTime } = useI18n();
  const setSchedule = useDraftSchedule();
  const activeDraft = composeStore.draft?.minimized ? null : composeStore.draft;
  const { rendered: draft, closing } = useValuePresence(activeDraft, 140);
  const editorHandleRef = useRef<ComposeRichEditorHandle | null>(null);
  const [activeFormats, setActiveFormats] = useState(EMPTY_ACTIVE_FORMATS);
  const linkPopover = useComposeLinkPopoverState(editorHandleRef);
  const inlineAi = useInlineComposeAi(
    activeDraft,
    () => workspace.setOverlay({ type: "settings", tab: "ai" }),
    toastStore.pushToast,
  );
  const aiBusy = inlineAi.busy;
  const handleInsertInlineImage = useCallback(
    (url: string, cid: string, name: string) =>
      editorHandleRef.current?.insertInlineImage(url, cid, name),
    [],
  );
  const drop = useComposeDropZone({
    draft: activeDraft,
    aiBusy,
    appendAttachments: composeStore.appendDraftAttachments,
    pushToast: toastStore.pushToast,
    onInsertInlineImage: handleInsertInlineImage,
  });

  if (!draft || (!popup && closing)) return null;
  const receiveOnly =
    workspace.accounts.find((a) => a.id === draft.accountId)?.sendMode ===
    "receive-only";
  const isCompact = viewport === "compact";
  const openSchedule = () => {
    if (!aiBusy && !receiveOnly && !closing)
      workspace.setOverlay({ type: "schedule-send", draftId: draft.id });
  };
  const minimizeDraft = () => {
    inlineAi.clearPreview();
    composeStore.updateDraft({ minimized: true });
  };

  const handleSend = () => {
    if (closing || aiBusy || receiveOnly) return;
    const issue = composeRecipientOrCalendarIssue(draft);
    if (issue) {
      toastStore.pushToast({ tone: "warning", title: t(issue) });
      return;
    }
    if (!draft.subject.trim()) {
      workspace.setOverlay({ type: "danger-confirm", kind: "no-subject-send" });
      return;
    }
    sendMailWithUndo({
      accountId: draft.accountId,
      to: draft.to,
      subject: draft.subject,
      body: draft.body,
      scheduledAt: draft.scheduledAt,
      draft,
    });
    composeStore.closeDraft();
  };

  const content = (
    <>
      <ComposeDropOverlay
        visible={drop.dragging}
        inlineMode={drop.shiftInline}
      />

      <div className="compose-top-fixed">
        <ComposeHeader
          mode={draft.mode}
          aiBusy={aiBusy}
          savedAtText={t("compose.autoSaved", {
            time: formatTime(draft.savedAt),
          })}
          onMinimize={minimizeDraft}
        />
        <ComposeHeaderFields onEditSchedule={openSchedule} />
        <ComposeToolbar
          onStopAssist={inlineAi.stopAssist}
          activeFormats={activeFormats}
          linkPopoverOpen={linkPopover.open}
          linkDraft={linkPopover.draft}
          aiBusy={aiBusy}
          onFormat={(cmd) => editorHandleRef.current?.execFormat(cmd)}
          onSetHeading={(lvl) => editorHandleRef.current?.setHeading(lvl)}
          onSetFontSize={(sz) => editorHandleRef.current?.setFontSize(sz)}
          onSetTextColor={(c) => editorHandleRef.current?.setTextColor(c)}
          onSetBackgroundColor={(c) =>
            editorHandleRef.current?.setBackgroundColor(c)
          }
          onSetTextAlign={(a) => editorHandleRef.current?.setTextAlign(a)}
          onOpenLinkPopover={linkPopover.openPopover}
          onCloseLinkPopover={linkPopover.closePopover}
          onConfirmLink={linkPopover.confirmLink}
          onRemoveLink={linkPopover.removeLink}
          onInsertInlineImage={handleInsertInlineImage}
          onSaveSelection={() => editorHandleRef.current?.saveSelection()}
        />
      </div>

      <FadeScroll label={t("compose.bodyScrollLabel")}>
        <ComposeInlineAiBar ai={inlineAi} />
        <ComposeCalendarCard />
        <LazyComposeEditor
          draftId={draft.id}
          body={draft.body}
          bodyHtml={draft.bodyHtml}
          readOnly={aiBusy}
          ariaLabel={t("compose.bodyAria")}
          placeholder={t("compose.bodyPlaceholder")}
          editorHandleRef={editorHandleRef}
          onChange={(body, bodyHtml) =>
            composeStore.updateDraft({ body, bodyHtml })
          }
          onActiveFormatsChange={setActiveFormats}
          onRequestSend={handleSend}
          onRequestLink={linkPopover.openPopover}
          onPasteImageFile={drop.uploadInlineImageFile}
          onPasteAttachmentFiles={drop.uploadAttachmentFiles}
        />
        <ComposeAttachmentsBar />
      </FadeScroll>

      <ComposeFooterBar
        calendarInvite={Boolean(draft.calendarInvite?.enabled)}
        scheduledAt={draft.scheduledAt}
        isCompact={isCompact}
        aiBusy={aiBusy}
        receiveOnly={receiveOnly}
        onSend={handleSend}
        onSchedule={openSchedule}
        onCancelSchedule={() => setSchedule(draft.id, null)}
        onDiscard={() => {
          inlineAi.stopAssist();
          workspace.setOverlay({
            type: "danger-confirm",
            kind: "discard-draft",
          });
        }}
      />
    </>
  );
  const label = t("compose.modalAria");
  if (!popup) {
    return (
      <section
        className="panel-card compose-pane sheet-pane"
        aria-label={label}
        {...drop.dropZoneProps}
      >
        {content}
      </section>
    );
  }
  return createPortal(
    <div className="overlay-motion-root" data-closing={closing}>
      <DialogOverlay onDismiss={minimizeDraft}>
        <DialogContent
          className="compose-modal-card"
          aria-label={label}
          {...drop.dropZoneProps}
        >
          {content}
        </DialogContent>
      </DialogOverlay>
    </div>,
    document.body,
  );
}
