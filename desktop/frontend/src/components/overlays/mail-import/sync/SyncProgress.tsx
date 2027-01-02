import { useI18n } from "../../../../i18n";
import { useApp } from "../../../../state/AppContext";
import { syncTitle, importCount } from "../../../../state/mailImportResult";
import {
  computeMailImportPercent,
  isMailImportActive,
  type MailImportJobState,
} from "../../../../types/mailImport";
import { folderPath, isCloudId } from "../../../../state/cloudFolders";
import { Button } from "../../../ui/button";
import { Icon } from "../../../common/Icon";
import { SyncImports } from "./SyncImports";

export function SyncProgress({ job }: { job: MailImportJobState }) {
  const { workspace } = useApp();
  const { t } = useI18n();
  const email = workspace.accounts.find((a) => a.id === job.accountId)?.email;
  const folderId = isCloudId(job.targetFolder ?? "")
    ? job.targetFolder
    : undefined;
  const folder =
    folderId &&
    workspace.folders.find(
      (item) => item.accountId === job.accountId && item.id === folderId,
    );
  const destination = job.syncDestination || (folder && folderPath(folder));
  const active = isMailImportActive(job.status);
  const stopped = job.status === "cancelled";
  const issue = job.status === "failed" || job.uploadFailed > 0;
  const kept = Math.max(
    0,
    job.uploadTotal - job.alreadyRemote - job.uploadedCount,
  );
  const pct = computeMailImportPercent(job);
  const title = active ? t("mailImport.syncActive") : syncTitle(job);
  return (
    <section className="client-report">
      <div
        className="client-summary"
        role="status"
        data-tone={active || stopped ? "info" : issue ? "warning" : "success"}
      >
        <span className="client-summary-icon">
          <Icon
            name={
              active
                ? "upload"
                : stopped
                  ? "square"
                  : issue
                    ? "alertCircle"
                    : "checkCircle"
            }
            size={21}
          />
        </span>
        <div>
          <strong>{title}</strong>
          <p>
            {email}
            {destination && " · " + destination}
          </p>
        </div>
        {active && (
          <>
            <span>{pct}%</span>
            <div
              className="mail-import-progress-track"
              role="progressbar"
              aria-valuenow={pct}
              aria-label={title}
            >
              <div
                className="mail-import-progress-fill"
                style={{ width: pct + "%" }}
              />
            </div>
          </>
        )}
      </div>
      {(active || issue || stopped) && (
        <p className="client-note">
          {t("mailImport.syncSaved", {
            count: importCount(job.uploadedCount + job.alreadyRemote),
          })}
        </p>
      )}
      {!!job.alreadyRemote && (
        <p className="client-note">
          {t("mailImport.syncExistingMail", {
            count: importCount(job.alreadyRemote),
          })}
        </p>
      )}
      {!active && kept > 0 && (
        <p className="client-note">
          {t("mailImport.syncKept", { count: importCount(kept) })}
        </p>
      )}
      {issue && job.errorMessage && (
        <p className="client-warning" role="alert">
          {job.errorMessage}
        </p>
      )}
      {!active && folderId && (issue || stopped || kept > 0) && (
        <div className="import-sync-actions">
          <Button
            size="sm"
            variant="secondary"
            onClick={() =>
              workspace.setOverlay({
                type: "sync-folder",
                accountId: job.accountId,
                folderId,
              })
            }
          >
            {t("mailImport.syncRetry")}
          </Button>
        </div>
      )}
      {!active && !folderId && (
        <SyncImports
          jobId={job.syncSourceJob}
          initialAccountId={job.syncSourceJob ? undefined : job.accountId}
        />
      )}
    </section>
  );
}
