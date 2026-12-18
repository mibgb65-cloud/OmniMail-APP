import { useEffect, useState } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { parseBackendError } from "../../../services/backendClient";
import {
  enterpriseDirectory,
  type Directory,
} from "../../../services/enterpriseDirectory";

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
    async function update() {
      if (!reload) {
        const cached = await enterpriseDirectory
          .load(profileId, accountId)
          .catch(() => undefined);
        if (!active) return;
        if (cached) setDirectory(cached);
        const age = Date.now() - (cached?.updatedAt ?? 0);
        if (cached?.members?.length && age >= 0 && age < 3600000) return;
      }
      const result = await enterpriseDirectory.sync(
        profileId,
        accountId,
        reload > 0,
      );
      if (active) setDirectory(result);
    }
    void update()
      .catch((err: unknown) => {
        if (!active) return;
        const message = parseBackendError(err).message;
        setError(isEn || !message ? t("enterprise.failed") : message);
      })
      .finally(() => {
        if (active) setBusy(false);
      });
    return () => {
      active = false;
    };
  }, [accountId, profileId, reload, t, isEn]);
  function refresh() {
    if (busy) return;
    setBusy(true);
    setError("");
    setReload((n) => n + 1);
  }
  return { directory, busy, error, refresh };
}
