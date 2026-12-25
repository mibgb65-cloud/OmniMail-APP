import { useEffect, useState } from "react";
import { SearchReferences } from "../../../../bindings/omnimail/services/agentservice";
import { useApp } from "../../../state/AppContext";
import { isWailsDesktop } from "../../../state/storageHelpers";
import { useI18n } from "../../../i18n";
import {
  windows,
  windowLabel,
  referenceKey,
  kindLabel,
  type ReferenceOption,
} from "./targets";

export function useReferenceOptions(term?: string) {
  const {
    workspace,
    mailStore,
    mailViewMode,
    agentBridge,
    agentStore,
    composeStore,
  } = useApp();
  const { t } = useI18n();
  const profile = workspace.activeProfileId;
  const query = term?.trim().toLowerCase();
  const [result, setResult] = useState<{
    key: string;
    items: ReferenceOption[];
    failed?: boolean;
  }>();
  const key = JSON.stringify([profile, query]);
  useEffect(() => {
    if (query === undefined || !isWailsDesktop()) return;
    let stale = false;
    let request: ReturnType<typeof SearchReferences> | undefined;
    const timer = window.setTimeout(
      () => {
        request = SearchReferences(profile, query);
        void request
          .then((list) => {
            if (!stale) setResult({ key, items: list ?? [] });
          })
          .catch(() => {
            if (!stale) setResult({ key, items: [], failed: true });
          });
      },
      query ? 140 : 0,
    );
    return () => {
      stale = true;
      window.clearTimeout(timer);
      request?.cancel?.();
    };
  }, [key, query, profile]);
  const screen =
    workspace.screen === "mail" && mailViewMode === "chat"
      ? "chat"
      : workspace.screen;
  const mail = mailStore?.selectedMail;
  const peer = agentBridge?.selectedPeerEmail;
  const date = agentBridge?.selectedCalendarDate;
  const draft = composeStore?.draft;
  let current: ReferenceOption = {
    kind: "window",
    id: screen,
    label: windowLabel(screen),
  };
  if (screen === "mail" && mail)
    current = {
      kind: "mail",
      id: mail.id,
      accountId: mail.accountId,
      label: mail.subject || t("common.noSubject"),
      detail: mail.senderName,
    };
  if (screen === "chat" && peer)
    current = { kind: "peer", id: peer, label: peer };
  if (screen === "calendar" && date)
    current = { kind: "date", id: date, label: date };
  if (agentStore?.windowSource?.current)
    current = agentStore.windowSource.current;
  if (draft?.id && !draft.minimized)
    current = {
      kind: "draft",
      id: draft.id,
      label: draft.subject || t("common.noSubject"),
    };
  const items: ReferenceOption[] = [];
  const seen = new Set(agentStore?.references?.selected.map(referenceKey));
  const add = (item: ReferenceOption, matched = false) => {
    const id = referenceKey(item);
    if (seen.has(id) || !item.id) return;
    const label = item.label || t("common.noSubject");
    if (
      !matched &&
      query &&
      ![label, item.detail, kindLabel(item)].some((v) =>
        v?.toLowerCase().includes(query),
      )
    )
      return;
    seen.add(id);
    items.push({ ...item, label });
  };
  if (term !== undefined) {
    add({ ...current, detail: t("collab.current") });
    if (mail && screen === "mail")
      for (const file of mail.attachments ?? [])
        add({
          kind: "attachment",
          id: file.id,
          label: file.name,
          detail: mail.subject,
        });
    if (draft?.id) add({ kind: "draft", id: draft.id, label: draft.subject });
    if (screen === "calendar" && date)
      add({ kind: "date", id: date, label: date });
    if (!isWailsDesktop())
      for (const contact of workspace.contacts ?? [])
        add({
          kind: "contact",
          id: contact.id,
          label: contact.name,
          detail: contact.email,
        });
    for (const id of windows)
      add({ kind: "window", id, label: windowLabel(id) });
    if (result?.key === key) for (const row of result.items) add(row, true);
    if (!isWailsDesktop())
      for (const row of mailStore?.filteredMails ?? [])
        add({
          kind: "mail",
          id: row.id,
          label: row.subject,
          detail: row.senderName,
        });
  }
  return {
    items,
    source:
      agentStore?.activeEngine === "omni" && agentStore.references?.excluded
        ? { kind: "none", id: "", label: t("omni.noSource") }
        : current,
    pending: isWailsDesktop() && result?.key !== key,
    failed: result?.key === key && result.failed,
  };
}
