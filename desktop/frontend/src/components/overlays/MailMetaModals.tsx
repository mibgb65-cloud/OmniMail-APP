import { Badge } from "../ui/badge";
import { Button } from "../ui/button";
import { useEffect, useState } from "react";
import { useI18n } from "../../i18n";
import {
  diagnosticApi,
  mailApi,
  type RawSourceView,
} from "../../services/backendClient";
import { useApp } from "../../state/AppContext";
import { selectedThreadMessage } from "../../state/mailReadingPolicy";
import { isWailsDesktop } from "../../state/storageHelpers";
import { Icon } from "../common/Icon";
import { ModalShell } from "../common/ModalShell";
import { ScrollCodeBlock } from "../common/scroll-fade/FadeScroll";

export { PrintExportModal } from "./PrintExportModal";

export function MailSourceModal({ mailId }: { mailId: string }) {
  const { workspace, mailStore, toastStore } = useApp();
  const { t } = useI18n();
  const [sourceView, setSourceView] = useState<RawSourceView | null>(null);
  const mail =
    mailStore.mails.find((m) => m.id === mailId) ?? mailStore.selectedMail;

  useEffect(() => {
    if (!isWailsDesktop() || !mailId) return;
    let active = true;
    void diagnosticApi
      .getMessageRawSource(mailId)
      .then((res) => {
        if (active && res) setSourceView(res);
      })
      .catch(() => undefined);
    return () => {
      active = false;
    };
  }, [mailId]);

  const bodyTxt = mail
    ? (selectedThreadMessage(mail)?.bodyParagraphs.join("\n\n") ?? mail.snippet)
    : "";
  const fallbackRaw = mail?.rawHeaders
    ? `${mail.rawHeaders}\n\n${bodyTxt}`
    : `Subject: ${mail?.subject ?? ""}\nFrom: ${mail?.senderEmail ?? ""}\n\n${bodyTxt}`;
  const rawSource = sourceView?.rawSource || fallbackRaw;

  return (
    <ModalShell
      heading={t("overlays.sourceHeading")}
      maxWidth={680}
      onClose={() => workspace.setOverlay({ type: "none" })}
      footer={
        <>
          <span className="text-xs text-muted">
            {sourceView?.truncated
              ? t("overlays.sourceTruncatedHint")
              : t("overlays.sourceVerifyHint")}
          </span>
          <div className="row" style={{ gap: 8 }}>
            <Button
              variant="secondary"
              onClick={() => {
                void mailApi.exportMessageEML(mailId).then(
                  (p) =>
                    p &&
                    toastStore.pushToast({
                      tone: "success",
                      title: t("toasts.exportedRawEml"),
                      detail: p,
                    }),
                );
              }}
            >
              <Icon name="download" size={14} />{" "}
              {t("overlays.sourceExportEmlBtn")}
            </Button>
            <Button
              variant="secondary"
              onClick={() => {
                void navigator.clipboard?.writeText(rawSource);
                toastStore.pushToast({
                  tone: "success",
                  title: t("toasts.copiedRawSource"),
                });
              }}
            >
              <Icon name="copy" size={14} /> {t("overlays.sourceCopyAllBtn")}
            </Button>
            <Button onClick={() => workspace.setOverlay({ type: "none" })}>
              {t("common.close")}
            </Button>
          </div>
        </>
      }
    >
      {sourceView && (
        <div className="row" style={{ flexWrap: "wrap", gap: 6 }}>
          <Badge>SPF: {sourceView.spf}</Badge>
          <Badge>DKIM: {sourceView.dkim}</Badge>
          <Badge>DMARC: {sourceView.dmarc}</Badge>
          <Badge>
            {t("overlays.sourceHopsBadge", {
              count: sourceView.hops?.length ?? 0,
            })}
          </Badge>
        </div>
      )}
      <ScrollCodeBlock maxHeight={360} label={t("overlays.sourceScrollLabel")}>
        {rawSource}
      </ScrollCodeBlock>
    </ModalShell>
  );
}
