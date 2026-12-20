import { useState } from "react";
import { useI18n } from "../../../i18n";
import { canBackUp } from "../../../services/contactBackup";
import { useApp } from "../../../state/AppContext";
import { CustomSelect } from "../../common/CustomSelect";
import { ModalShell } from "../../common/ModalShell";
import { Button } from "../../ui/button";
import { Input } from "../../ui/input";
import { Label } from "../../ui/label";
import { ContactSyncForm } from "./ContactSyncForm";
import { useContactBackup } from "./useContactBackup";

type Mode = "autoSync" | "save" | "restore";
export function ContactBackupModal() {
  const { workspace } = useApp();
  const accounts = workspace.accounts.filter(canBackUp);
  const [account, choose] = useState(
    accounts.find((a) => a.isDefault)?.id ?? accounts[0]?.id ?? "",
  );
  const [mode, setMode] = useState<Mode>("autoSync");
  const options = accounts.map((a) => ({ label: a.email, value: a.id }));
  return (
    <BackupForm
      key={JSON.stringify([workspace.activeProfileId, account, mode])}
      account={accounts.some((a) => a.id === account) ? account : ""}
      options={options}
      choose={choose}
      mode={mode}
      setMode={setMode}
    />
  );
}

interface Props {
  account: string;
  options: { label: string; value: string }[];
  choose: (account: string) => void;
  mode: Mode;
  setMode: (mode: Mode) => void;
}

function BackupForm({ account, options, choose, mode, setMode }: Props) {
  const restore = mode === "restore";
  const [syncBusy, setSyncBusy] = useState(false);
  const { workspace } = useApp();
  const { t, lang } = useI18n();
  const [password, setPassword] = useState("");
  const [repeat, setRepeat] = useState("");
  const { busy, loading, versions, uid, setUid, version, error, run } =
    useContactBackup(account, restore);
  const close = () => {
    if (!busy && !syncBusy) workspace.setOverlay({ type: "none" });
  };
  const valid =
    !!account &&
    Array.from(password.trim()).length >= 8 &&
    (restore ? !!version : password === repeat);
  return (
    <ModalShell
      heading={t("enterprise.cloudTitle")}
      onClose={close}
      maxWidth={490}
      footer={
        mode !== "autoSync" && (
          <>
            <Button variant="secondary" disabled={busy} onClick={close}>
              {t("common.cancel")}
            </Button>
            <Button
              disabled={!valid || busy}
              onClick={() => void run(password)}
            >
              {t(
                busy
                  ? "enterprise.working"
                  : restore
                    ? "enterprise.merge"
                    : "enterprise.upload",
              )}
            </Button>
          </>
        )
      }
    >
      <div className="contact-backup">
        <div className="row">
          {(["autoSync", "save", "restore"] as const).map((tab) => (
            <Button
              key={tab}
              size="sm"
              variant={tab === mode ? "default" : "secondary"}
              disabled={busy || syncBusy}
              aria-pressed={tab === mode}
              onClick={() => setMode(tab)}
            >
              {t(`enterprise.${tab}`)}
            </Button>
          ))}
        </div>
        {mode === "autoSync" ? (
          <ContactSyncForm
            account={account}
            options={options}
            choose={choose}
            busy={syncBusy}
            setBusy={setSyncBusy}
          />
        ) : (
          <>
            <p>{t(restore ? "enterprise.restoreHint" : "enterprise.scope")}</p>
            {account ? (
              <>
                <div>
                  <span>{t("enterprise.target")}</span>
                  <CustomSelect
                    fullWidth
                    ariaLabel={t("enterprise.target")}
                    disabled={busy}
                    value={account}
                    options={options}
                    onChange={choose}
                  />
                </div>
                {restore &&
                  (loading ? (
                    <p role="status">{t("enterprise.loading")}</p>
                  ) : versions.length ? (
                    <div>
                      <span>{t("enterprise.version")}</span>
                      <CustomSelect
                        fullWidth
                        ariaLabel={t("enterprise.version")}
                        disabled={busy}
                        value={uid}
                        onChange={setUid}
                        options={versions.map((v) => ({
                          value: String(v.uid),
                          label: new Date(v.savedAt).toLocaleString(lang),
                        }))}
                      />
                    </div>
                  ) : (
                    !error && <p>{t("enterprise.emptyBackups")}</p>
                  ))}
                {(!restore || version) && (
                  <>
                    <Label>
                      {t("enterprise.password")}
                      <Input
                        type="password"
                        autoComplete="new-password"
                        disabled={busy}
                        value={password}
                        maxLength={128}
                        onChange={(e) => setPassword(e.target.value)}
                      />
                    </Label>
                    {!restore && (
                      <>
                        <Label>
                          {t("enterprise.repeat")}
                          <Input
                            type="password"
                            autoComplete="new-password"
                            disabled={busy}
                            value={repeat}
                            maxLength={128}
                            onChange={(e) => setRepeat(e.target.value)}
                          />
                        </Label>
                        <p>{t("enterprise.passwordHint")}</p>
                        {repeat && password !== repeat && (
                          <span role="alert">{t("enterprise.mismatch")}</span>
                        )}
                      </>
                    )}
                  </>
                )}
              </>
            ) : (
              <span role="alert">{t("enterprise.stale")}</span>
            )}
            {error && <span role="alert">{error}</span>}
          </>
        )}
      </div>
    </ModalShell>
  );
}
