import { useEffect, useRef, useState } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { contactApi, parseBackendError } from "../../../services/backendClient";
import {
  editGroup,
  listGroupNames,
  type GroupChange,
} from "../../../services/contactGroups";
import { isWailsDesktop } from "../../../state/storageHelpers";
import { sameGroup } from "../contactViews";

export function useGroupActions() {
  const { workspace, toastStore } = useApp();
  const { t } = useI18n();
  const { activeProfileId: profileId } = workspace;
  const [busy, setBusy] = useState(false);
  const pending = useRef(false);
  const active = useRef(profileId);
  useEffect(() => {
    active.current = profileId;
    return () => {
      active.current = "";
    };
  }, [profileId]);

  async function refresh() {
    const [names, contacts] = await Promise.all([
      listGroupNames(profileId),
      contactApi.listContactsForProfile(profileId),
    ]);
    return { names, contacts };
  }
  async function run(
    change: GroupChange | { action: "import"; target: string },
  ) {
    if (pending.current) return false;
    pending.current = true;
    setBusy(true);
    let saved = false;
    try {
      let result;
      let message;
      if (change.action === "import") {
        const summary = await contactApi.importVCard(profileId, change.target);
        if (
          !summary.filePath &&
          !summary.imported &&
          !summary.updated &&
          !summary.skipped
        )
          return false;
        message = t("contacts.vcardSummary", {
          imported: summary.imported,
          updated: summary.updated,
          skipped: summary.skipped,
        });
        if (!isWailsDesktop())
          result = {
            names: workspace.contactGroupNames,
            contacts: workspace.contacts,
          };
      } else {
        result = await editGroup(
          profileId,
          change,
          workspace.contactGroupNames,
          workspace.contacts,
        );
        if (change.ids)
          message = t("contacts.membershipUpdated", {
            count: change.ids.length,
          });
      }
      saved = true;
      const data = result ?? (await refresh());
      if (active.current !== profileId) return false;
      workspace.setContacts(data.contacts);
      workspace.setContactGroupNames(data.names);
      if (
        (change.action === "rename" || change.action === "delete") &&
        workspace.groupFilter &&
        change.source &&
        sameGroup(workspace.groupFilter, change.source)
      ) {
        workspace.setGroupFilter(change.target ?? null);
      }
      if (message) toastStore.pushToast({ tone: "success", title: message });
      return true;
    } catch (err) {
      if (active.current === profileId)
        toastStore.pushToast({
          tone: saved ? "warning" : "danger",
          title: saved
            ? t("contacts.groupRefreshError")
            : parseBackendError(err).message,
        });
      return false;
    } finally {
      pending.current = false;
      setBusy(false);
    }
  }
  return {
    busy,
    changeGroup: (change: GroupChange) => run(change),
    importCards: (target: string) => run({ action: "import", target }),
  };
}
