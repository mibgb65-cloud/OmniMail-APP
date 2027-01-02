import { useState } from "react";
import { Button } from "../../ui/button";
import { useI18n } from "../../../i18n";
import { composeApi, parseBackendError } from "../../../services/backendClient";
import { useApp } from "../../../state/AppContext";
import { isWailsDesktop } from "../../../state/storageHelpers";
import type { MailItem } from "../../../types/mail";
import { Icon } from "../../common/Icon";

export function ReaderOutboxBanners({ mail }: { mail: MailItem }) {
  const { t, lang, formatTime } = useI18n();
  const { workspace, mailStore, composeStore, toastStore } = useApp();
  const [copying, setCopying] = useState(false);
  const copyDraft =
    mail.folder === "drafts" && !mail.id.startsWith("draftmsg-");
  async function editDraft() {
    if (!copyDraft) return composeStore.openSavedDraft(mail.id);
    if (copying) return;
    setCopying(true);
    try {
      const result = await composeStore.openPrefilledCompose({
        copyDraftMailId: mail.id,
        accountId: mail.accountId,
        subject: mail.subject,
        body: mail.snippet,
      });
      if (result.status !== "opened") {
        toastStore.pushToast({
          tone: "danger",
          title: t("reader.draftCopyError"),
        });
      }
    } finally {
      setCopying(false);
    }
  }
  const outboxProxyErr = Boolean(
    mail.outboxError?.includes("ERR_PROXY_UNREACHABLE"),
  );

  return (
    <>
      {mail.folder === "drafts" && (
        <div className="security-banner warning" role="status">
          <div className="row" style={{ gap: 8 }}>
            <Icon name="edit" size={16} />
            <span>
              {t(copyDraft ? "reader.draftCopyHint" : "reader.draftBannerText")}
            </span>
          </div>
          <Button size="sm" disabled={copying} onClick={() => void editDraft()}>
            {t(copyDraft ? "reader.editDraftCopy" : "reader.continueEditDraft")}
          </Button>
        </div>
      )}

      {mail.folder === "scheduled" && (
        <div className="security-banner warning" role="status">
          <div className="row" style={{ gap: 8 }}>
            <Icon name="clock" size={16} />
            <span>
              {t("reader.scheduledBannerText")}
              {mail.scheduledAt
                ? t("reader.scheduledBannerTime", {
                    time: formatTime(mail.scheduledAt),
                  })
                : ""}
            </span>
          </div>
          <div className="row" style={{ gap: 6 }}>
            <Button
              size="sm"
              onClick={() => {
                void composeApi
                  .retryOutboxJob(mail.id)
                  .then(() => {
                    void mailStore.reloadMessages();
                    toastStore.pushToast({
                      tone: "info",
                      title: t("toasts.skippedScheduleSentNow"),
                    });
                  })
                  .catch((err) =>
                    toastStore.pushToast({
                      tone: "danger",
                      title: t("toasts.sendNowFailed"),
                      detail: parseBackendError(err).message,
                    }),
                  );
              }}
            >
              {t("reader.sendImmediately")}
            </Button>
            <Button
              variant="secondary"
              size="sm"
              onClick={() => {
                void composeApi
                  .cancelOutboxJob(mail.id)
                  .then(() => {
                    void mailStore.reloadMessages();
                    toastStore.pushToast({
                      tone: "info",
                      title: t("toasts.cancelledScheduleRestored"),
                    });
                  })
                  .catch((err) =>
                    toastStore.pushToast({
                      tone: "danger",
                      title: t("toasts.cancelScheduleFailed"),
                      detail: parseBackendError(err).message,
                    }),
                  );
              }}
            >
              {t("reader.cancelSchedule")}
            </Button>
          </div>
        </div>
      )}

      {mail.outboxError && (
        <div className="security-banner danger" role="alert">
          <div style={{ display: "flex", alignItems: "center", gap: 8 }}>
            <Icon name="alertCircle" size={16} />
            <span>
              <strong>{t("reader.outboxErrorPrefix")}</strong>
              {parseBackendError(mail.outboxError, lang).message}
            </span>
          </div>
          <div style={{ display: "flex", gap: 6 }}>
            <Button
              variant="destructive"
              size="sm"
              onClick={() => {
                if (!isWailsDesktop()) {
                  mailStore.moveMails([mail.id], "sent", {
                    outboxError: undefined,
                    statusBadge: undefined,
                  });
                  return;
                }
                void composeApi
                  .retryOutboxJob(mail.id)
                  .then(() => {
                    void mailStore.reloadMessages();
                    toastStore.pushToast({
                      tone: "info",
                      title: t("toasts.requeuedOutboxRetry"),
                    });
                  })
                  .catch((err) =>
                    toastStore.pushToast({
                      tone: "danger",
                      title: t("toasts.retrySendFailed"),
                      detail: parseBackendError(err).message,
                    }),
                  );
              }}
            >
              {t("reader.retrySendNow")}
            </Button>
            <Button
              variant="secondary"
              size="sm"
              onClick={() =>
                workspace.setOverlay(
                  outboxProxyErr
                    ? {
                        type: "settings",
                        tab: "accounts",
                        accountId: mail.accountId,
                        focusProxy: true,
                      }
                    : {
                        type: "diagnostics",
                        accountId: mail.accountId,
                      },
                )
              }
            >
              {t(
                outboxProxyErr
                  ? "networkProxy.configureAccountProxy"
                  : "reader.connDiagnostics",
              )}
            </Button>
          </div>
        </div>
      )}
    </>
  );
}
