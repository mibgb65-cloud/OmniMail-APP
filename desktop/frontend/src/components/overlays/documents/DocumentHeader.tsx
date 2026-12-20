import { useState } from "react";
import { useI18n } from "../../../i18n";
import { mailApi, parseBackendError } from "../../../services/backendClient";
import { useApp } from "../../../state/AppContext";
import type { AttachmentItem } from "../../../types/mail";
import { Button } from "../../ui/button";
import { Icon } from "../../common/Icon";
import { AsyncStateGlyph } from "../../common/AsyncStateGlyph";
import { IconAction } from "./IconAction";
import { fileExtension, fileTone } from "./model";

interface Props {
  file: AttachmentItem;
  subject: string;
  list: boolean;
  toggleList?: () => void;
  expanded: boolean;
  expand: () => void;
  close: () => void;
}
export function DocumentHeader({
  file,
  subject,
  list,
  toggleList,
  expanded,
  expand,
  close,
}: Props) {
  const { toastStore } = useApp();
  const { t, localizeText } = useI18n();
  const [busy, setBusy] = useState<"save" | "open" | null>(null);
  async function run(action: "save" | "open") {
    if (busy) return;
    setBusy(action);
    try {
      if (action === "open") {
        await mailApi.openAttachment(file.id);
        return;
      }
      const dst = await mailApi.saveAttachmentAs(file.id);
      if (dst)
        toastStore.pushToast({
          tone: "success",
          title: t("toasts.savedAttAsTitle"),
          detail: dst,
        });
    } catch (err) {
      toastStore.pushToast({
        tone: "danger",
        title: t(
          action === "open" ? "toasts.openAttFailed" : "toasts.saveAttAsFailed",
        ),
        detail: parseBackendError(err).message,
      });
    } finally {
      setBusy(null);
    }
  }
  return (
    <header className="doc-header">
      {toggleList && (
        <IconAction
          icon="sidebar"
          label={t("documentPreview.toggleFiles")}
          pressed={list}
          onClick={toggleList}
        />
      )}
      <span className="doc-badge" data-tone={fileTone(file)}>
        {fileExtension(file).slice(0, 5)}
      </span>
      <div className="doc-title">
        <h2 className="truncate" title={file.name}>
          {file.name}
        </h2>
        <div className="truncate">
          {subject
            ? t("overlays.attFromMailSub", {
                size: file.sizeText,
                subject: localizeText(subject),
              })
            : file.sizeText}
        </div>
      </div>
      <IconAction
        icon="external"
        label={t("overlays.attOpenSystemAppBtn")}
        disabled={!!busy}
        onClick={() => void run("open")}
      />
      <Button
        size="sm"
        aria-label={t("overlays.attSaveAsBtn")}
        disabled={!!busy}
        onClick={() => void run("save")}
      >
        {busy === "save" ? (
          <AsyncStateGlyph status="loading" size={15} />
        ) : (
          <Icon name="download" size={15} />
        )}
        <span>{t("overlays.attSaveAsBtn")}</span>
      </Button>
      <IconAction
        icon={expanded ? "minimize" : "maximize"}
        label={t(
          expanded ? "documentPreview.restore" : "documentPreview.expand",
        )}
        onClick={expand}
      />
      <IconAction
        icon="x"
        label={t("common.closeModal")}
        shortcut="Esc"
        onClick={close}
      />
    </header>
  );
}
