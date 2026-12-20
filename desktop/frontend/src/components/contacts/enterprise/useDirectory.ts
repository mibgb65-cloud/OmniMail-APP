import { useEffect, useState } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { parseBackendError } from "../../../services/backendClient";
import {
  enterpriseDirectory,
  type Directory,
} from "../../../services/enterpriseDirectory";

// 263 企业通讯录联网同步已因凭据安全停用，这里只读取本机缓存，不再触发自动同步。
export function useDirectory(accountId: string) {
  const { workspace } = useApp();
  const profileId = workspace.activeProfileId;
  const { t, isEn } = useI18n();
  const [directory, setDirectory] = useState<Directory>();
  const [busy, setBusy] = useState(!!accountId);
  const [error, setError] = useState("");
  const [reload, setReload] = useState(0);
  useEffect(() => {
    if (!accountId) return;
    let active = true;
    async function loadCached() {
      try {
        const cached = await enterpriseDirectory.load(profileId, accountId);
        if (active) setDirectory(cached ?? undefined);
      } catch (err) {
        if (!active) return;
        const message = parseBackendError(err).message;
        setError(isEn || !message ? t("enterprise.failed") : message);
      } finally {
        if (active) setBusy(false);
      }
    }
    void loadCached();
    return () => {
      active = false;
    };
  }, [accountId, profileId, reload, t, isEn]);
  function refresh() {
    if (busy) return;
    setError("");
    setReload((n) => n + 1);
  }
  return { directory, busy, error, refresh, disabled: true };
}
