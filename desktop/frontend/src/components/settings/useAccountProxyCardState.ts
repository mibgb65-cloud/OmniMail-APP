import { useEffect, useState } from "react";
import { useI18n } from "../../i18n";
import {
  accountProxyApi,
  sameProxyDraft,
  validProxyDraft,
  type AccountProxy,
} from "../../services/accountProxyApi";
import {
  parseBackendError,
  type ConnectionTestReport,
} from "../../services/backendClient";
import { useApp } from "../../state/AppContext";
import type { EmailAccount } from "../../types/account";

export type CardAccount = Pick<EmailAccount, "id" | "status"> &
  Partial<
    Pick<
      EmailAccount,
      "lastError" | "protocol" | "proxyMode" | "proxyProtocol" | "proxyAddress"
    >
  >;

function initialFromAccount(account: CardAccount): AccountProxy {
  return {
    mode: account.proxyMode ?? "inherit",
    protocol: account.proxyProtocol ?? "",
    address: account.proxyAddress ?? "",
  };
}

function useSafeApp() {
  try {
    return useApp();
  } catch {
    return null;
  }
}

export function useAccountProxyCardState(account: CardAccount) {
  const { id: accountId } = account;
  const app = useSafeApp();
  const { t, lang } = useI18n();
  const [draft, setDraft] = useState<AccountProxy>(() =>
    initialFromAccount(account),
  );
  const [saved, setSaved] = useState<AccountProxy>(() =>
    initialFromAccount(account),
  );
  const [busy, setBusy] = useState<"test" | "save" | "retry" | null>(null);
  const [message, setMessage] = useState("");
  const [error, setError] = useState("");
  const [report, setReport] = useState<ConnectionTestReport | null>(null);

  useEffect(() => {
    if (!accountProxyApi.enabled()) return;
    let current = true;
    void accountProxyApi.get(accountId).then(
      (value) => {
        if (!current) return;
        setDraft(value);
        setSaved(value);
      },
      (err) => {
        if (current) setError(parseBackendError(err, lang).message);
      },
    );
    return () => {
      current = false;
    };
  }, [accountId, lang]);

  const dirty = !sameProxyDraft(draft, saved);
  const valid = validProxyDraft(draft);

  const edit = (next: AccountProxy) => {
    setDraft(next);
    setReport(null);
    setMessage("");
    setError("");
  };

  const run = async (action: "test" | "save" | "retry") => {
    if (
      busy ||
      (action !== "retry" && !valid) ||
      (action === "retry" && dirty && !valid)
    ) {
      return;
    }
    if (!accountProxyApi.enabled()) {
      setError(t("networkProxy.desktopOnly"));
      return;
    }
    setBusy(action);
    setMessage("");
    setError("");
    if (action !== "save") setReport(null);
    try {
      if (action === "save" || (action === "retry" && dirty)) {
        await accountProxyApi.save(accountId, draft);
        const normalized = await accountProxyApi.get(accountId);
        setDraft(normalized);
        setSaved(normalized);
        await app?.workspace?.refreshProfilesAndAccounts?.();
        const doneText = t(
          action === "retry"
            ? "networkProxy.accountRetryStarted"
            : "networkProxy.saved",
        );
        setMessage(doneText);
        app?.toastStore?.pushToast?.({ tone: "success", title: doneText });
      } else if (action === "test") {
        setReport(await accountProxyApi.test(accountId, draft));
      } else {
        await accountProxyApi.retry(accountId);
        await app?.workspace?.refreshProfilesAndAccounts?.();
        setMessage(t("networkProxy.accountRetryStarted"));
      }
    } catch (err) {
      setError(parseBackendError(err, lang).message);
    } finally {
      setBusy(null);
    }
  };

  return {
    draft,
    saved,
    busy,
    message,
    error,
    report,
    dirty,
    valid,
    edit,
    run,
  };
}
