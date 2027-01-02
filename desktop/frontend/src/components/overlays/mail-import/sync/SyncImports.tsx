import { useEffect, useRef, useState } from "react";
import { useI18n } from "../../../../i18n";
import { mailImportApi } from "../../../../services/backendClient";
import { useApp } from "../../../../state/AppContext";
import { Button } from "../../../ui/button";
import { Icon } from "../../../common/Icon";
import { ProviderIcon } from "../../../common/ProviderIcon";
import { SyncConfirmation, type SyncChoice, type SyncPlan } from "./SyncReview";
import "./sync.css";

interface Props {
  jobId?: string;
  initialAccountId?: string;
  reviewAccount?: string;
}

export function SyncImports({
  jobId = "",
  initialAccountId,
  reviewAccount,
}: Props) {
  const { workspace, mailImportStore } = useApp();
  const { t } = useI18n();
  const [ids, setIds] = useState<string[]>([]);
  const [busy, setBusy] = useState("");
  const [error, setError] = useState(false);
  const retryId = useRef("");
  const [plan, setPlan] = useState<SyncPlan>();
  const request = useRef<AbortController | null>(null);
  const [attempt, retry] = useState(0);
  const eligible = workspace.accounts.filter(
    (a) =>
      a.protocol === "imap" && (!initialAccountId || a.id === initialAccountId),
  );
  const candidates = eligible.map((a) => a.id).join("|");
  const accounts = eligible.filter((a) => ids.includes(a.id));
  useEffect(() => {
    if (!candidates) return;
    const control = new AbortController();
    request.current = control;
    void mailImportApi
      .pendingAccounts(jobId)
      .then(async (pending) => {
        if (control.signal.aborted) return;
        setIds(pending);
        setPlan(undefined);
        setBusy("");
        setError(false);
        const id = retryId.current || reviewAccount;
        if (id && pending.includes(id)) {
          setBusy(id);
          const scope = await mailImportApi.previewSync(
            id,
            jobId,
            control.signal,
          );
          if (!control.signal.aborted) {
            setPlan(scope);
            setBusy("");
          }
        }
      })
      .catch(() => {
        if (!control.signal.aborted) {
          setError(true);
          setBusy("");
        }
      });
    return () => {
      control.abort();
      request.current?.abort();
    };
  }, [attempt, candidates, jobId, reviewAccount]);
  async function sync(which: SyncPlan, choice: SyncChoice) {
    setBusy(which.accountId);
    const result = await mailImportStore.syncImported(which.id, choice);
    if (!result) {
      setPlan(undefined);
      setBusy("");
      setError(true);
    }
  }
  async function review(id: string) {
    if (busy) return;
    const control = new AbortController();
    request.current = control;
    retryId.current = id;
    setBusy(id);
    setError(false);
    try {
      const scope = await mailImportApi.previewSync(id, jobId, control.signal);
      if (control.signal.aborted) return;
      setPlan(scope);
    } catch {
      if (!control.signal.aborted) setError(true);
    } finally {
      if (!control.signal.aborted) setBusy("");
    }
  }
  if (!accounts.length && !error) return null;
  return (
    <section className="import-sync" aria-label={t("mailImport.syncImports")}>
      {plan && (
        <SyncConfirmation
          plan={plan}
          busy={!!busy}
          onCancel={() => {
            retryId.current = "";
            setPlan(undefined);
          }}
          onSync={(choice) => void sync(plan, choice)}
        />
      )}
      {accounts.length > 0 && (
        <strong>
          {t(jobId ? "mailImport.syncImports" : "mailImport.pendingSync")}
        </strong>
      )}
      {accounts.map((account) => (
        <div className="import-sync-account" key={account.id}>
          <ProviderIcon provider={account.provider} size={17} />
          <span className="truncate" title={account.email}>
            {account.email}
          </span>
          <Button
            size="sm"
            variant="secondary"
            disabled={!!busy}
            aria-label={t("mailImport.syncEmail", { email: account.email })}
            onClick={() => void review(account.id)}
          >
            <Icon name={busy === account.id ? "refresh" : "upload"} size={14} />
            {t(
              busy === account.id
                ? "mailImport.syncReview"
                : "mailImport.syncToMailbox",
            )}
          </Button>
        </div>
      ))}
      {error && (
        <div className="import-sync-actions" role="alert">
          <p>{t("mailImport.syncError")}</p>
          <Button variant="ghost" size="sm" onClick={() => retry((n) => n + 1)}>
            {t("mailImport.syncRetry")}
          </Button>
        </div>
      )}
    </section>
  );
}
