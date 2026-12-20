import { useEffect, useRef, useState } from "react";
import { Button } from "../ui/button";
import { DialogContent, DialogOverlay } from "../ui/dialog";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import type { AttachmentItem } from "../../types/mail";
import { Icon } from "../common/Icon";
import { AsyncStateGlyph } from "../common/AsyncStateGlyph";
import { FadeScroll } from "../common/scroll-fade/FadeScroll";
import { DocumentViewer } from "./documents/DocumentViewer";
import { DocumentHeader } from "./documents/DocumentHeader";
import { fileTone, fileExtension } from "./documents/model";
import { useDocument } from "./documents/useDocument";

export { AttachmentTransferModal } from "./AttachmentTransferModal";

interface Props {
  attachment: AttachmentItem;
  attachments: AttachmentItem[];
  mailSubject: string;
  profileId: string;
}

export function AttachmentPreviewModal({
  attachment,
  attachments,
  mailSubject,
  profileId,
}: Props) {
  const { workspace } = useApp();
  const { t } = useI18n();
  const [selected, select] = useState(attachment.id);
  const [expanded, expand] = useState(false);
  const [list, showList] = useState(() => window.innerWidth >= 980);
  const [retry, setRetry] = useState(0);
  const files = attachments.filter(
    (item) => item.kind !== "image" && item.status !== "oversized",
  );
  const index = files.findIndex((f) => f.id === selected);
  const file = files[index] ?? attachment;
  const dialog = useRef<HTMLDivElement>(null);
  const multiple = files.length > 1;
  const active = workspace.activeProfileId === profileId;
  useEffect(() => {
    const before = document.activeElement;
    dialog.current?.focus({ preventScroll: true });
    return () => {
      if (before instanceof HTMLElement && before.isConnected)
        before.focus({ preventScroll: true });
    };
  }, []);
  useEffect(() => {
    dialog.current
      ?.querySelector('.doc-file[aria-current="true"]')
      ?.scrollIntoView?.({ block: "nearest" });
  }, [selected, list]);
  if (!active) return null;
  const close = () => workspace.setOverlay({ type: "none" });
  function choose(id: string) {
    select(id);
    if (window.innerWidth < 800) showList(false);
  }
  return (
    <DialogOverlay
      className="doc-backdrop"
      onDismiss={close}
      data-expanded={expanded}
    >
      <DialogContent
        ref={dialog}
        className="doc-dialog"
        tabIndex={-1}
        aria-label={file.name}
        onKeyDown={(event) => {
          if (event.nativeEvent.isComposing) return;
          if (
            event.altKey &&
            (event.key === "ArrowRight" || event.key === "ArrowLeft")
          ) {
            event.preventDefault();
            const next = files[index + (event.key === "ArrowRight" ? 1 : -1)];
            if (next) choose(next.id);
          }
          if (event.key === "Tab") {
            const buttons = Array.from(
              event.currentTarget.querySelectorAll<HTMLElement>(
                'button:enabled,input,[tabindex="0"]',
              ),
            );
            const first = buttons[0],
              last = buttons.at(-1);
            if (
              event.shiftKey &&
              (event.target === first || event.target === event.currentTarget)
            ) {
              event.preventDefault();
              last?.focus();
            }
            if (!event.shiftKey && event.target === last) {
              event.preventDefault();
              first?.focus();
            }
          }
        }}
      >
        <DocumentHeader
          key={file.id}
          file={file}
          subject={mailSubject}
          expanded={expanded}
          expand={() => expand(!expanded)}
          close={close}
          list={multiple && list}
          toggleList={multiple ? () => showList(!list) : undefined}
        />
        <div className="doc-layout">
          {multiple && list && (
            <aside className="doc-files">
              <h3>{t("documentPreview.files", { n: files.length })}</h3>
              <FadeScroll
                label={t("documentPreview.toggleFiles")}
                surface="--bg-surface"
              >
                {files.map((item) => (
                  <Button
                    variant="plain"
                    className="doc-file"
                    key={item.id}
                    aria-current={item.id === file.id}
                    onClick={() => choose(item.id)}
                    title={item.name}
                  >
                    <span className="doc-badge" data-tone={fileTone(item)}>
                      {fileExtension(item).slice(0, 5)}
                    </span>
                    <span>
                      <strong className="truncate">{item.name}</strong>
                      <small>{item.sizeText}</small>
                    </span>
                  </Button>
                ))}
              </FadeScroll>
            </aside>
          )}
          <div className="doc-main">
            <DocumentStage
              key={file.id + ":" + retry}
              file={file}
              profile={profileId}
              retry={() => setRetry(retry + 1)}
            />
          </div>
        </div>
      </DialogContent>
    </DialogOverlay>
  );
}

function DocumentStage({
  file,
  profile,
  retry,
}: {
  file: AttachmentItem;
  profile: string;
  retry: () => void;
}) {
  const { t } = useI18n();
  const { state, progress } = useDocument(file, profile);
  if (state.status === "ready")
    return <DocumentViewer content={state.content} />;
  if (state.status === "failed")
    return (
      <div className="doc-message" role="status">
        <Icon name="documentText" size={35} />
        <strong>{t(`documentPreview.${state.problem}`)}</strong>
        <span>{t("documentPreview.original")}</span>
        {state.problem !== "unsupported" && state.problem !== "limit" && (
          <Button variant="secondary" size="sm" onClick={retry}>
            {t("imageLightbox.inlineImageRetryBtn")}
          </Button>
        )}
      </div>
    );
  return (
    <div className="doc-message" role="status">
      <AsyncStateGlyph status="loading" progress={progress} size={30} />
      {state.status === "loading"
        ? t("documentPreview.loading")
        : t("documentPreview.downloading", {
            progress: progress ? progress + "%" : "",
          })}
    </div>
  );
}
