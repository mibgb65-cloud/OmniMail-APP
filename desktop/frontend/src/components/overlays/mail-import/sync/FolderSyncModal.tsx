import { useEffect, useLayoutEffect, useState } from "react";
import { useI18n } from "../../../../i18n";
import { mailImportApi } from "../../../../services/backendClient";
import { useApp } from "../../../../state/AppContext";
import { folderPath } from "../../../../state/cloudFolders";
import { ModalShell } from "../../../common/ModalShell";
import { Button } from "../../../ui/button";
import { SyncReview, type SyncChoice, type SyncPlan } from "./SyncReview";
import "./sync.css";

export function FolderSyncModal({
  accountId,
  folderId,
}: {
  accountId: string;
  folderId: string;
}) {
  const { t } = useI18n();
  const { workspace, mailImportStore } = useApp();
  const { watchReport } = mailImportStore;
  useLayoutEffect(() => watchReport(), [watchReport]);
  const [plan, setPlan] = useState<SyncPlan>();
  const [error, setError] = useState(false);
  const [starting, setStarting] = useState(false);
  const [attempt, setAttempt] = useState(0);
  const folder = workspace.folders.find(
    (f) => f.accountId === accountId && f.id === folderId,
  );
  const close = () => workspace.setOverlay({ type: "none" });
  useEffect(() => {
    const ctl = new AbortController();
    const start = window.setTimeout(() => {
      void mailImportApi
        .previewSync(accountId, "", ctl.signal, folderId)
        .then((next) => {
          if (!ctl.signal.aborted) setPlan(next);
        })
        .catch(() => {
          if (!ctl.signal.aborted) setError(true);
        });
    }, 0);
    return () => {
      window.clearTimeout(start);
      ctl.abort();
    };
  }, [accountId, folderId, attempt]);
  async function sync(choice: SyncChoice) {
    if (!plan || starting) return;
    setStarting(true);
    if (await mailImportStore.syncImported(plan.id, choice)) {
      workspace.setOverlay({ type: "mail-import", accountId });
    } else {
      setStarting(false);
      setError(true);
      setPlan(undefined);
    }
  }
  return (
    <ModalShell
      heading={t("mailImport.syncToMailbox")}
      subtitle={folder ? folderPath(folder) : undefined}
      maxWidth={510}
      onClose={() => {
        if (!starting) close();
      }}
    >
      <section className="import-sync import-sync-review">
        {plan ? (
          <SyncReview
            key={plan.id}
            plan={plan}
            busy={starting}
            onCancel={close}
            onSync={(choice) => void sync(choice)}
          />
        ) : error ? (
          <>
            <p role="alert">{t("mailImport.syncError")}</p>
            <div className="import-sync-actions">
              <Button variant="ghost" size="sm" onClick={close}>
                {t("common.cancel")}
              </Button>
              <Button
                size="sm"
                onClick={() => {
                  setError(false);
                  setAttempt((n) => n + 1);
                }}
              >
                {t("mailImport.syncRetry")}
              </Button>
            </div>
          </>
        ) : (
          <p role="status">{t("mailImport.syncReview")}</p>
        )}
      </section>
    </ModalShell>
  );
}
