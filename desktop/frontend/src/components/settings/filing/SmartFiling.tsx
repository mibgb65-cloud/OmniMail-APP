import { useState, useEffect } from "react";
import {
  GetSmartFiling,
  SetSmartFiling,
  PreviewSmartFiling,
} from "../../../../bindings/omnimail/services/mailservice";
import type {
  Example,
  Preference,
} from "../../../../bindings/omnimail/internal/mailfolders/models";
import { useI18n } from "../../../i18n";
import { parseBackendError } from "../../../services/backendClient";
import { useApp } from "../../../state/AppContext";
import { canUseFolders } from "../../../state/cloudFolders";
import { isWailsDesktop } from "../../../state/storageHelpers";
import { ProviderIcon } from "../../common/ProviderIcon";
import { Button } from "../../ui/button";
import { Switch } from "../../ui/switch";
import { Icon } from "../../common/Icon";
import { SettingsGroup } from "../SettingsGroup";
import { FilingPreview } from "./FilingPreview";
import "./filing.css";

export function SmartFiling() {
  const { t } = useI18n();
  const { workspace } = useApp();
  const profile = workspace.activeProfileId;
  const [prefs, setPrefs] = useState<Preference[]>();
  const [error, setError] = useState("");
  const [attempt, setAttempt] = useState(0);
  useEffect(() => {
    let stale = false;
    const request = isWailsDesktop()
      ? GetSmartFiling(profile)
      : Promise.resolve(
          workspace.accounts.filter(canUseFolders).map((a) => ({
            accountId: a.id,
            incoming: false,
            outgoing: false,
            count:
              workspace.folders?.filter(
                (f) => f.accountId === a.id && f.selectable && f.present,
              ).length ?? 0,
          })),
        );
    void request
      .then((data) => {
        if (!stale) {
          setPrefs(data ?? []);
          setError("");
        }
      })
      .catch((err) => {
        if (!stale) setError(parseBackendError(err).message);
      });
    return () => {
      stale = true;
    };
  }, [profile, attempt, workspace.accounts, workspace.folders]);
  return (
    <SettingsGroup
      title={t("mailWorkflow.filing")}
      summary={t("mailWorkflow.filingDesc")}
      icon="folder"
    >
      <div className="filing-panel">
        <p>{t("mailWorkflow.filingScope")}</p>
        {error && (
          <div role="alert">
            {error}{" "}
            <Button
              size="sm"
              variant="ghost"
              onClick={() => setAttempt((a) => a + 1)}
            >
              {t("common.retry")}
            </Button>
          </div>
        )}
        {prefs?.length === 0 && <p>{t("mailWorkflow.noImap")}</p>}
        {prefs?.map((item) => (
          <FilingAccount
            key={item.accountId}
            item={item}
            onChange={(value) =>
              setPrefs((prev) =>
                prev?.map((p) => (p.accountId === value.accountId ? value : p)),
              )
            }
          />
        ))}
      </div>
    </SettingsGroup>
  );
}

function FilingAccount({
  item,
  onChange,
}: {
  item: Preference;
  onChange: (value: Preference) => void;
}) {
  const { workspace } = useApp();
  const { t } = useI18n();
  const [examples, setExamples] = useState<Example[]>();
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const account = workspace.accounts.find(
    (account) => account.id === item.accountId,
  );
  if (!account) return null;
  const profile = workspace.activeProfileId;
  async function act(next?: Preference) {
    if (busy) return;
    setBusy(true);
    setError("");
    try {
      if (!isWailsDesktop()) throw Error(t("codexUi.demo"));
      if (next) {
        await SetSmartFiling(
          profile,
          item.accountId,
          next.incoming,
          next.outgoing,
        );
        onChange(next);
      } else
        setExamples((await PreviewSmartFiling(profile, item.accountId)) ?? []);
    } catch (err) {
      setError(parseBackendError(err).message);
    } finally {
      setBusy(false);
    }
  }
  return (
    <div className="filing-account">
      <div className="filing-line">
        <ProviderIcon provider={account.provider} size={20} />
        <div className="filing-address">
          <span className="truncate" title={account.email}>
            {account.email}
          </span>
          <p>
            {item.count
              ? t("mailWorkflow.folderCount", { count: item.count })
              : t("mailWorkflow.noFolders")}
          </p>
        </div>
        {item.count > 0 || item.incoming || item.outgoing ? (
          <div className="filing-choices">
            {(["incoming", "outgoing"] as const).map((field) => (
              <div key={field}>
                {t(`mailWorkflow.${field}`)}
                <Switch
                  aria-label={
                    account.email + " · " + t(`mailWorkflow.${field}`)
                  }
                  checked={item[field]}
                  disabled={busy || (!item.count && !item[field])}
                  onCheckedChange={(checked) =>
                    void act({ ...item, [field]: checked })
                  }
                />
              </div>
            ))}
            <Button
              variant="ghost"
              size="sm"
              disabled={busy}
              aria-expanded={Boolean(examples)}
              onClick={() => (examples ? setExamples(undefined) : void act())}
            >
              {t("mailWorkflow.preview")}
              <Icon name={examples ? "chevronUp" : "chevronDown"} size={13} />
            </Button>
          </div>
        ) : (
          <Button
            size="sm"
            variant="secondary"
            onClick={() =>
              workspace.setOverlay({
                type: "create-folder",
                accountId: account.id,
              })
            }
          >
            {t("mailWorkflow.created")}
          </Button>
        )}
      </div>
      {error && <div role="alert">{error}</div>}
      {examples && <FilingPreview examples={examples} />}
    </div>
  );
}
