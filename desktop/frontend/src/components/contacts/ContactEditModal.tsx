import { Button } from "../ui/button";
import { Input } from "../ui/input";
import { Label } from "../ui/label";
import { useState } from "react";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { Checkbox } from "../common/Checkbox";
import { GroupCheckboxes } from "./groups/GroupCheckboxes";
import { parseBackendError } from "../../services/backendClient";
import { ModalShell } from "../common/ModalShell";
import { FadeTextarea } from "../common/scroll-fade/FadeTextarea";

export function ContactEditModal({
  contactId,
  group,
}: {
  contactId?: string;
  group?: string;
}) {
  const { workspace, toastStore } = useApp();
  const { t } = useI18n();
  const existing = workspace.contacts.find((c) => c.id === contactId);

  const [name, setName] = useState(existing?.name ?? "");
  const [email, setEmail] = useState(existing?.email ?? "");
  const [company, setCompany] = useState(existing?.company ?? "");
  const [roleTitle, setRoleTitle] = useState(existing?.title ?? "");
  const [groups, setGroups] = useState(
    existing?.groups ?? (group ? [group] : []),
  );
  const [saving, setSaving] = useState(false);
  const [vip, setVip] = useState(existing?.vip ?? false);
  const [note, setNote] = useState(existing?.note ?? "");
  const canSave =
    Boolean(name.trim()) &&
    (email.includes("@") || (!!email && email === existing?.email));

  const handleSave = async () => {
    const cleanName = name.trim();
    if (saving || !canSave) return;
    setSaving(true);
    try {
      await workspace.upsertContact({
        id: existing?.id ?? `ct-${Date.now()}`,
        name: name === existing?.name ? name : cleanName,
        email: email === existing?.email ? email : email.trim(),
        alternateEmails: existing?.alternateEmails,
        avatarText: cleanName.slice(0, 1),
        avatarTone: existing?.avatarTone ?? "blue",
        company:
          company === existing?.company
            ? company
            : company.trim() || t("contacts.defaultNoCompany"),
        title:
          roleTitle === existing?.title
            ? roleTitle
            : roleTitle.trim() || t("contacts.defaultRoleContact"),
        sourceAccountId:
          existing?.sourceAccountId ?? workspace.accounts[0]?.id ?? "acc-gmail",
        sourceTag:
          existing?.sourceTag ??
          workspace.accounts[0]?.shortTag ??
          t("contacts.defaultSourceTag"),
        groups,
        vip,
        blocked: existing?.blocked ?? false,
        phone: existing?.phone,
        mailCount: existing?.mailCount ?? 1,
        lastContactAt: existing?.lastContactAt ?? Date.now(),
        lastContactText: existing?.lastContactText ?? "刚刚",
        note: note === existing?.note ? note : note.trim() || undefined,
      });
      workspace.setOverlay({ type: "none" });
      toastStore.pushToast({
        tone: "success",
        title: existing
          ? t("toasts.updatedContact", { name: cleanName })
          : t("toasts.createdContact", { name: cleanName }),
      });
    } catch (error) {
      toastStore.pushToast({
        tone: "danger",
        title: parseBackendError(error).message,
      });
    } finally {
      setSaving(false);
    }
  };

  return (
    <ModalShell
      heading={
        existing ? t("contacts.editHeading") : t("contacts.createHeading")
      }
      maxWidth={500}
      onClose={() => !saving && workspace.setOverlay({ type: "none" })}
      footer={
        <>
          <span />
          <div className="row">
            <Button
              variant="secondary"
              disabled={saving}
              onClick={() => workspace.setOverlay({ type: "none" })}
            >
              {t("common.cancel")}
            </Button>
            <Button disabled={saving || !canSave} onClick={handleSave}>
              {t("contacts.saveContactBtn")}
            </Button>
          </div>
        </>
      }
    >
      <div style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: 10 }}>
        <div>
          <Label className="text-xs text-muted">
            {t("contacts.fieldName")}
          </Label>
          <Input
            style={{ marginTop: 4 }}
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder={t("contacts.fieldNamePlaceholder")}
          />
        </div>
        <div>
          <Label className="text-xs text-muted">
            {t("contacts.fieldEmail")}
          </Label>
          <Input
            type="email"

            style={{ marginTop: 4 }}
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            placeholder="name@example.com"
          />
        </div>
      </div>

      <div style={{ display: "grid", gridTemplateColumns: "1fr 1fr", gap: 10 }}>
        <div>
          <Label className="text-xs text-muted">
            {t("contacts.fieldCompany")}
          </Label>
          <Input
            style={{ marginTop: 4 }}
            value={company}
            onChange={(e) => setCompany(e.target.value)}
          />
        </div>
        <div>
          <Label className="text-xs text-muted">
            {t("contacts.fieldRole")}
          </Label>
          <Input
            style={{ marginTop: 4 }}
            value={roleTitle}
            onChange={(e) => setRoleTitle(e.target.value)}
          />
        </div>
      </div>

      <div>
        <GroupCheckboxes selected={groups} onChange={setGroups} />
        <Checkbox
          checked={vip}
          onChange={setVip}
          style={{ height: 36 }}
          ariaLabel={t("contacts.markAsVip")}
        >
          {t("contacts.markAsVip")}
        </Checkbox>
      </div>

      <div>
        <Label className="text-xs text-muted">{t("contacts.fieldNote")}</Label>
        <FadeTextarea
          aria-label={t("contacts.fieldNoteAria")}
          className="textarea"
          rows={3}
          style={{ marginTop: 4 }}
          value={note}
          onChange={(e) => setNote(e.target.value)}
          placeholder={t("contacts.fieldNotePlaceholder")}
        />
      </div>
    </ModalShell>
  );
}
