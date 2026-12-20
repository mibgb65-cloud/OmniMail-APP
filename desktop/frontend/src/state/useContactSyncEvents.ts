import { Events } from "@wailsio/runtime";
import { useEffect, type Dispatch, type SetStateAction } from "react";
import { contactApi } from "../services/backendClient";
import { listGroupNames } from "../services/contactGroups";
import type { ContactItem } from "../types/workspace";
import { isWailsDesktop } from "./storageHelpers";
import type { useGroupDirectory } from "./useGroupDirectory";

export const contactSyncEvent = "omnimail:contacts:sync";

export function useContactSyncEvents(
  profile: string,
  locked: boolean,
  setContacts: Dispatch<SetStateAction<ContactItem[]>>,
  {
    setContactGroupNames,
    setGroupFilter,
  }: ReturnType<typeof useGroupDirectory>,
) {
  useEffect(() => {
    if (!profile || locked || !isWailsDesktop()) return;
    let active = true;
    let revision = 0;
    let retry: number | undefined;
    async function reload() {
      const stamp = ++revision;
      try {
        const [contacts, names] = await Promise.all([
          contactApi.listContactsForProfile(profile),
          listGroupNames(profile),
        ]);
        if (!active || stamp !== revision) return;
        setContacts(contacts);
        setContactGroupNames(names);
        setGroupFilter((prev) => (prev && !names.includes(prev) ? null : prev));
      } catch {
        if (active && stamp === revision)
          retry = window.setTimeout(() => void reload(), 5000);
      }
    }
    const off = Events.On(contactSyncEvent, (ev) => {
      const event = ev.data as { profileId?: string; changed?: boolean };
      if (event?.profileId !== profile || !event.changed) return;
      window.clearTimeout(retry);
      void reload();
    });
    return () => {
      active = false;
      window.clearTimeout(retry);
      off();
    };
  }, [profile, locked, setContacts, setContactGroupNames, setGroupFilter]);
}
