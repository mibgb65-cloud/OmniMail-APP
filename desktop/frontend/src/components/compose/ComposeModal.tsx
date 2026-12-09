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
import { ComposeFooterBar, ComposeModalHeader } from "./ComposeFooterBar";
import { ComposeHeaderFields } from "./ComposeHeaderFields";
import { ComposeInlineAiBar } from "./ComposeInlineAiBar";
import {
  ComposeRichEditor,
  type ComposeRichEditorHandle,
} from "./ComposeRichEditor";
import { ComposeToolbar } from "./ComposeToolbar";
import { EMPTY_ACTIVE_FORMATS } from "./editor/composeEditorTypes";
import { useComposeLinkPopoverState } from "./editor/useComposeLinkPopoverState";
import { useComposeDropZone } from "./useComposeDropZone";
import { useInlineComposeAi } from "./useInlineComposeAi";

export function ComposeModal() {
  const { viewport, workspace, composeStore, toastStore, sendMailWithUndo } =
    useApp();
  const { t, formatTime } = useI18n();
  const activeDraft =
    composeStore.draft && !composeStore.draft.minimized
      ? composeStore.draft
      : null;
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
    draft,
    aiBusy,
    appendAttachments: composeStore.appendDraftAttachments,
    pushToast: toastStore.pushToast,
    onInsertInlineImage: handleInsertInlineImage,
  });
  if (!draft) return null;
  const receiveOnly =
    workspace.accounts.find((a) => a.id === draft.accountId)?.sendMode ===
    "receive-only";
  const minimizeDraft = () => {
    inlineAi.clearPreview();
    composeStore.updateDraft({ minimized: true });
  };
  const handleSend = () => {
    if (aiBusy || receiveOnly) return;
    const issue = composeRecipientOrCalendarIssue(draft);
    if (issue)
      return toastStore.pushToast({ tone: "warning", title: t(issue) });
    if (!draft.subject.trim())
      return workspace.setOverlay({
        type: "danger-confirm",
        kind: "no-subject-send",
      });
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
  const modeTitle = t(
    draft.mode === "new"
      ? "compose.newMailTitle"
      : draft.mode === "forward"
        ? "compose.forwardMailTitle"
        : "compose.replyMailTitle",
  );

  return (
    <div
      className="overlay-motion-root"
      data-closing={closing ? "true" : "false"}
    >
      <div
        className="modal-backdrop"
        onMouseDown={(e) => {
          if (e.target === e.currentTarget) minimizeDraft();
        }}
      >
        <div
          className="modal-card compose-modal-card"
          role="dialog"
          aria-modal="true"
          aria-label={t("compose.modalAria")}
          {...drop.dropZoneProps}
        >
          <ComposeDropOverlay
            visible={drop.dragging}
            inlineMode={drop.shiftInline}
          />

          <div className="compose-top-fixed">
            <ComposeModalHeader
              modeTitle={modeTitle}
              aiBusy={aiBusy}
              savedAtText={t("compose.autoSaved", {
                time: formatTime(draft.savedAt),
              })}
              onMinimize={minimizeDraft}
            />
            <ComposeHeaderFields />
            <ComposeToolbar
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
            <ComposeRichEditor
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
            isCompact={viewport === "compact"}
            aiBusy={aiBusy}
            receiveOnly={receiveOnly}
            onSend={handleSend}
            onSchedule={() => {
              if (!aiBusy && !receiveOnly) {
                workspace.setOverlay({
                  type: "schedule-send",
                  draftId: draft.id,
                });
              }
            }}
            onDiscard={() => {
              inlineAi.stopAssist();
              workspace.setOverlay({
                type: "danger-confirm",
                kind: "discard-draft",
              });
            }}
          />
        </div>
      </div>
    </div>
  );
}
