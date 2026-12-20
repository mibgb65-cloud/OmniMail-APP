import { useEffect, useMemo, useState } from "react";
import { contactApi } from "../../../services/backendClient";
import {
  enterpriseDirectory,
  type Member,
} from "../../../services/enterpriseDirectory";
import { isWailsDesktop } from "../../../state/storageHelpers";
import type { ContactItem, BlacklistEntry } from "../../../types/workspace";
import {
  blockedRecipient,
  groupSuggestions,
  localDirectory,
} from "./localDirectory";
import { combineSuggestions, recipientEmails } from "./recipients";

export function useRecipientSuggestions(
  profileId: string,
  accountId: string,
  query: string,
  contacts: ContactItem[],
  values: string[],
  blacklist?: BlacklistEntry[],
) {
  const [result, setResult] = useState<{
    key: string;
    local: ContactItem[];
    members: Member[];
  }>();
  const key = JSON.stringify([profileId, accountId, query]);
  useEffect(() => {
    if (!query || !isWailsDesktop()) return;
    let active = true;
    const timer = window.setTimeout(() => {
      void Promise.all([
        contactApi.suggestRecipients(query).catch(() => []),
        accountId
          ? enterpriseDirectory
              .suggest(profileId, accountId, query)
              .catch(() => [])
          : [],
      ]).then(([local, members]) => {
        if (active) setResult({ key, local, members: members ?? [] });
      });
    }, 120);
    return () => {
      active = false;
      window.clearTimeout(timer);
    };
  }, [profileId, accountId, query, key]);
  if (!query) return [];
  const used = recipientEmails(values);
  const blocked = blockedRecipient(blacklist);
  if (isWailsDesktop())
    return result?.key === key
      ? combineSuggestions(
          result.local.filter((c) => !blocked(c.email)),
          result.members,
          used,
        )
      : [];
  const matched = contacts.filter(
    (c) =>
      !blocked(c.email) &&
      (c.name.toLowerCase().includes(query) ||
        c.email.toLowerCase().includes(query)),
  );
  return combineSuggestions(matched, [], used);
}

export function useRecipientOptions(
  profileId: string,
  accountId: string,
  query: string,
  contacts: ContactItem[],
  values: string[],
  blacklist: BlacklistEntry[] | undefined,
  localizeGroup: (name: string) => string,
) {
  const people = useRecipientSuggestions(
    profileId,
    accountId,
    query,
    contacts,
    values,
    blacklist,
  );
  const searching = !!query;
  const local = useMemo(
    () => (searching ? localDirectory(contacts, blacklist) : []),
    [searching, contacts, blacklist],
  );
  const groups = groupSuggestions(
    local,
    query,
    recipientEmails(values),
    localizeGroup,
  );
  return { people, suggestions: [...groups, ...people] };
}
