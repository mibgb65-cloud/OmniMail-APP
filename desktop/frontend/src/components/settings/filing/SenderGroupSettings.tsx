import { useState } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import {
  senderKey,
  validSender,
  type SenderIdentity,
} from "../../../state/senderGroups";
import { Button } from "../../ui/button";
import { Input } from "../../ui/input";
import { SettingDescription } from "../SettingDescription";
import "./sender-groups.css";

export function SenderGroupSettings() {
  const { t } = useI18n();
  const {
    mailStore: { senderGroups: groups },
  } = useApp();
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [error, setError] = useState("");
  const { rules, busy } = groups;
  async function change(sender: SenderIdentity, add: boolean) {
    setError("");
    if (add && !validSender(sender)) return setError(t("folders.groupInvalid"));
    if (add && rules.some((item) => senderKey(item) === senderKey(sender)))
      return setError(t("folders.groupDuplicate"));
    try {
      if ((await groups.save(sender, add)) && add) {
        setName("");
        setEmail("");
      }
    } catch {
      setError(t("folders.notSaved"));
    }
  }
  if (groups.failed)
    return (
      <section className="settings-card">
        <h3 className="settings-section-title">{t("folders.senderGroups")}</h3>
        <div className="settings-row" role="alert">
          {t("folders.groupFailed")}
          <Button variant="secondary" size="sm" onClick={groups.retry}>
            {t("common.retry")}
          </Button>
        </div>
      </section>
    );
  return (
    <section className="settings-card" aria-busy={busy}>
      <div className="settings-row settings-section-head">
        <SettingDescription
          section
          heading={t("folders.groupedSenders", { count: rules.length })}
          desc={t("folders.groupHint")}
        />
      </div>
      <form
        className="sender-group-form"
        onChange={() => setError("")}
        onSubmit={(e) => {
          e.preventDefault();
          void change(
            { name: name.trim(), email: email.trim().toLowerCase() },
            true,
          );
        }}
      >
        <Input
          aria-label={t("folders.groupName")}
          placeholder={t("folders.groupName")}
          value={name}
          disabled={busy}
          maxLength={200}
          onChange={(e) => setName(e.target.value)}
        />
        <Input
          aria-label={t("folders.groupEmail")}
          placeholder={t("folders.groupEmail")}
          inputMode="email"
          value={email}
          maxLength={254}
          disabled={busy}
          onChange={(e) => setEmail(e.target.value)}
        />
        <Button type="submit" size="sm" disabled={busy || !email.trim()}>
          {t("common.add")}
        </Button>
      </form>
      {error && (
        <p className="settings-form-error" role="alert">
          {error}
        </p>
      )}
      {!busy && !rules.length && (
        <p className="sender-group-empty text-muted">
          {t("folders.groupEmpty")}
        </p>
      )}
      {rules.map((sender) => (
        <div
          key={senderKey(sender)}
          className="settings-row sender-group-setting"
        >
          <SettingDescription
            heading={sender.name || sender.email}
            desc={sender.name && sender.email}
          />
          <Button
            variant="ghost"
            size="sm"
            disabled={busy}
            aria-label={[
              t("folders.ungroupSender"),
              sender.name,
              sender.email,
            ].join(" ")}
            onClick={() => void change(sender, false)}
          >
            {t("folders.ungroupSender")}
          </Button>
        </div>
      ))}
    </section>
  );
}
