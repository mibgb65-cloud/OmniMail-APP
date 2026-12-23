import { useEffect, useState } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { parseBackendError } from "../../../services/backendClient";
import {
  enterpriseDirectory,
  type Directory,
} from "../../../services/enterpriseDirectory";

const maxCacheAge = 60 * 60 * 1000;

// 先重读本机名单和拦截状态，缓存为空或超过一小时时使用邮箱授权自动同步。
export function useDirectory(accountId: string) {
  const { workspace } = useApp();
  const profileId = workspace.activeProfileId;
  const { t } = useI18n();
  const [reload, setReload] = useState(0);
  const [result, setResult] = useState<{
    profileId: string;
    accountId: string;
    reload: number;
    directory?: Directory;
    failure?: string;
    syncing?: boolean;
  }>();
  const current =
    result?.accountId === accountId && result.profileId === profileId
      ? result
      : undefined;
  const busy = !!accountId && (current?.reload !== reload || !!current.syncing);
  useEffect(() => {
    if (!accountId) return;
    let active = true;
    async function update() {
      const request = { profileId, accountId, reload };
      let directory: Directory | undefined;
      try {
        directory = await enterpriseDirectory.load(profileId, accountId);
      } catch {
        if (!active) return;
        setResult((last) => ({
          ...request,
          failure: t("enterprise.readFailed"),
          directory:
            last?.profileId === profileId && last.accountId === accountId
              ? last.directory
              : undefined,
        }));
        return;
      }
      if (!active) return;
      const age = Date.now() - (directory?.updatedAt ?? 0);
      const fresh = directory?.members?.length && age >= 0 && age < maxCacheAge;
      if (!reload && fresh) {
        setResult({ ...request, directory });
        return;
      }
      setResult({ ...request, directory, syncing: true });
      try {
        const updated = await enterpriseDirectory.sync(
          profileId,
          accountId,
          reload > 0,
        );
        if (active) setResult({ ...request, directory: updated });
      } catch (err) {
        if (active)
          setResult({
            ...request,
            directory,
            failure:
              parseBackendError(err).message || t("enterprise.refreshFailed"),
          });
      }
    }
    void update();
    return () => {
      active = false;
    };
  }, [accountId, profileId, reload, t]);
  function refresh() {
    if (!accountId || busy) return;
    setReload((n) => n + 1);
  }
  return {
    directory: current?.directory,
    busy,
    syncing: current?.syncing,
    error: !busy && current?.failure ? current.failure : "",
    refresh,
  };
}
