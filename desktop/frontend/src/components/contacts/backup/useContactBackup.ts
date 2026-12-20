import { useEffect, useRef, useState } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { useProfileGuard } from "../../../state/useProfileGuard";
import { contactApi, parseBackendError } from "../../../services/backendClient";
import { listGroupNames } from "../../../services/contactGroups";
import {
  contactBackup,
  type BackupVersion,
} from "../../../services/contactBackup";

export function useContactBackup(account: string, restore: boolean) {
  const { workspace, toastStore } = useApp();
  const profile = workspace.activeProfileId;
  const current = useProfileGuard(profile);
  const { t, isEn } = useI18n();
  const [versions, setVersions] = useState<BackupVersion[]>([]);
  const [uid, setUid] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [loading, setLoading] = useState(restore);
  const running = useRef(false);
  const version = versions.find((v) => String(v.uid) === uid);
  useEffect(() => {
    if (!restore || !account) return;
    let active = true;
    void contactBackup
      .list(profile, account)
      .then((rows) => {
        if (!active) return;
        setVersions(rows ?? []);
        setUid(rows?.length ? String(rows[0].uid) : "");
      })
      .catch((err) => {
        if (active)
          setError(
            isEn ? t("enterprise.backupError") : parseBackendError(err).message,
          );
      })
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, [profile, account, restore, isEn, t]);
  async function run(password: string) {
    if (running.current || !account || (restore && !version)) return;
    running.current = true;
    setBusy(true);
    setError("");
    let merged = false;
    try {
      const result =
        restore && version
          ? await contactBackup.restore(profile, account, password, version)
          : await contactBackup.save(profile, account, password);
      if (!current()) return;
      if (restore) {
        merged = true;
        const [contacts, groups] = await Promise.all([
          contactApi.listContactsForProfile(profile),
          listGroupNames(profile),
        ]);
        if (!current()) return;
        workspace.setContacts(contacts);
        workspace.setContactGroupNames(groups);
      }
      toastStore.pushToast({
        tone: "success",
        title: t(restore ? "enterprise.restored" : "enterprise.saved", {
          ...result,
        }),
      });
      workspace.setOverlay({ type: "none" });
    } catch (err) {
      if (!current()) return;
      if (merged) {
        toastStore.pushToast({
          tone: "warning",
          title: t("contacts.groupRefreshError"),
        });
        workspace.setOverlay({ type: "none" });
      } else
        setError(
          isEn ? t("enterprise.backupError") : parseBackendError(err).message,
        );
    } finally {
      running.current = false;
      if (current()) setBusy(false);
    }
  }
  return { versions, uid, setUid, version, error, busy, loading, run };
}
