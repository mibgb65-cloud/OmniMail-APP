import { Events } from "@wailsio/runtime";
import { useEffect, useState } from "react";
import {
  DisableContactSync,
  EnableContactSync,
  GetContactSync,
} from "../../../../bindings/omnimail/services/contactservice";
import type { ContactSyncStatus } from "../../../../bindings/omnimail/services/models";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { useProfileGuard } from "../../../state/useProfileGuard";
import { contactSyncEvent } from "../../../state/useContactSyncEvents";
import { CustomSelect } from "../../common/CustomSelect";
import { Button } from "../../ui/button";
import { Input } from "../../ui/input";
import { Label } from "../../ui/label";

interface Props {
  account: string;
  options: { value: string; label: string }[];
  choose: (id: string) => void;
  setBusy: (busy: boolean) => void;
  busy: boolean;
}
export function ContactSyncForm({
  account,
  options,
  choose,
  busy,
  setBusy,
}: Props) {
  const { workspace } = useApp();
  const profile = workspace.activeProfileId;
  const current = useProfileGuard(profile);
  const { t, lang } = useI18n();
  const [status, setStatus] = useState<ContactSyncStatus>();
  const [error, setError] = useState(false);
  const [password, setPassword] = useState("");
  const [repeat, setRepeat] = useState("");
  useEffect(() => {
    let active = true;
    let generation = 0;
    async function refresh() {
      const stamp = ++generation;
      try {
        const next = await GetContactSync(profile);
        if (active && stamp === generation) {
          setStatus(next);
          setError(false);
        }
      } catch {
        if (active && stamp === generation) setError(true);
      }
    }
    const off = Events.On(contactSyncEvent, (ev) => {
      if ((ev.data as { profileId?: string })?.profileId === profile)
        void refresh();
    });
    void refresh();
    return () => {
      active = false;
      off();
    };
  }, [profile]);
  const enabled = !!status?.accountId;
  const valid =
    !!account && Array.from(password.trim()).length >= 8 && password === repeat;
  async function toggle() {
    if (!status || busy || (!enabled && !valid)) return;
    setBusy(true);
    setError(false);
    try {
      if (enabled) await DisableContactSync(profile, status.accountId);
      else await EnableContactSync(profile, account, password);
      if (!current()) return;
      setPassword("");
      setRepeat("");
      const next = await GetContactSync(profile);
      if (current()) setStatus(next);
    } catch {
      if (current()) setError(true);
    } finally {
      if (current()) setBusy(false);
    }
  }
  const problem = status?.problem;
  return (
    <>
      <p>{t("enterprise.syncScope")}</p>
      {status && (
        <>
          <div>
            <span>{t("enterprise.target")}</span>
            <CustomSelect
              fullWidth
              ariaLabel={t("enterprise.target")}
              options={options}
              disabled={busy || enabled}
              value={status.accountId || account}
              onChange={choose}
            />
          </div>
          {enabled ? (
            <div role="status">
              {problem ? (
                <span role="alert">
                  {t(
                    problem === "password"
                      ? "enterprise.syncWrongPassword"
                      : problem === "history"
                        ? "enterprise.syncHistory"
                        : "enterprise.syncRetry",
                  )}
                </span>
              ) : status.busy || status.pending ? (
                t("enterprise.syncing")
              ) : (
                t("enterprise.syncOn")
              )}
              {!!status.lastSuccess && (
                <p>
                  {t("enterprise.lastSynced", {
                    date: new Date(status.lastSuccess).toLocaleString(lang),
                  })}
                </p>
              )}
            </div>
          ) : (
            <>
              <Label>
                {t("enterprise.syncPassword")}
                <Input
                  type="password"
                  autoComplete="new-password"
                  disabled={busy}
                  maxLength={128}
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                />
              </Label>
              <Label>
                {t("enterprise.syncRepeat")}
                <Input
                  type="password"
                  autoComplete="new-password"
                  disabled={busy}
                  maxLength={128}
                  value={repeat}
                  onChange={(e) => setRepeat(e.target.value)}
                />
              </Label>
              <p>{t("enterprise.syncHint")}</p>
              {repeat && repeat !== password && (
                <span role="alert">{t("enterprise.mismatch")}</span>
              )}
            </>
          )}
          <Button
            variant={enabled ? "secondary" : "default"}
            disabled={busy || (!enabled && !valid)}
            onClick={() => void toggle()}
          >
            {t(
              busy
                ? "enterprise.working"
                : enabled
                  ? "enterprise.disableSync"
                  : "enterprise.enableSync",
            )}
          </Button>
        </>
      )}
      {error && <span role="alert">{t("enterprise.syncFailed")}</span>}
    </>
  );
}
