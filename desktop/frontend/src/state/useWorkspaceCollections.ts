import { useCallback, useState } from "react";
import { useGroupDirectory } from "./useGroupDirectory";
import { useContactSyncEvents } from "./useContactSyncEvents";
import { useProfileGuard } from "./useProfileGuard";
import { useCloudFolders } from "./useCloudFolders";
import { INITIAL_ACCOUNTS } from "../data/accounts";
import { INITIAL_BLACKLIST, INITIAL_CONTACTS } from "../data/contacts";
import { INITIAL_RULES } from "../data/rulesAndDiagnostics";
import {
  contactApi,
  ruleApi,
  type ProfileSummary,
} from "../services/backendClient";
import type { EmailAccount } from "../types/account";
import type {
  BlacklistEntry,
  ContactItem,
  InboxRule,
} from "../types/workspace";
import { isWailsDesktop } from "./storageHelpers";

export function useWorkspaceCollections() {
  const desktop = isWailsDesktop();
  const [profiles, setProfiles] = useState<ProfileSummary[]>([]);
  const [activeProfileId, setActiveProfileId] = useState("personal");
  const isCurrentProfile = useProfileGuard(activeProfileId);
  const [launchBehavior, setLaunchBehavior] = useState<
    "last-profile" | "ask-on-launch"
  >("last-profile");

  const [accounts, setAccounts] = useState<EmailAccount[]>(() =>
    desktop ? [] : INITIAL_ACCOUNTS,
  );
  const [contacts, setContacts] = useState<ContactItem[]>(() =>
    desktop ? [] : INITIAL_CONTACTS,
  );
  const [blacklist, setBlacklist] = useState<BlacklistEntry[]>(() =>
    desktop ? [] : INITIAL_BLACKLIST,
  );
  const [rules, setRules] = useState<InboxRule[]>(() =>
    desktop ? [] : INITIAL_RULES,
  );

  const addAccount = useCallback((acc: EmailAccount) => {
    setAccounts((prev) =>
      prev.some((a) => a.id === acc.id)
        ? prev.map((a) => (a.id === acc.id ? acc : a))
        : [...prev, acc],
    );
  }, []);

  const updateAccount = useCallback(
    (id: string, patch: Partial<EmailAccount>) => {
      setAccounts((prev) =>
        prev.map((a) => (a.id === id ? { ...a, ...patch } : a)),
      );
    },
    [],
  );

  const removeAccount = useCallback((id: string) => {
    setAccounts((prev) => prev.filter((a) => a.id !== id));
  }, []);

  const upsertContact = useCallback(async (contact: ContactItem) => {
    const saved = await contactApi.saveContact(contact);
    setContacts((previous) =>
      previous.some((item) => item.id === contact.id || item.id === saved.id)
        ? previous.map((item) =>
            item.id === contact.id || item.id === saved.id ? saved : item,
          )
        : [saved, ...previous],
    );
  }, []);

  const deleteContact = useCallback((id: string) => {
    setContacts((prev) => prev.filter((c) => c.id !== id));
    void contactApi.deleteContact(id).catch(() => undefined);
  }, []);

  const toggleContactVip = useCallback((id: string) => {
    setContacts((prev) => {
      const target = prev.find((c) => c.id === id);
      if (target) {
        void contactApi
          .saveContact({ ...target, vip: !target.vip })
          .catch(() => undefined);
      }
      return prev.map((c) => (c.id === id ? { ...c, vip: !c.vip } : c));
    });
  }, []);

  const removeBlacklist = useCallback((id: string) => {
    setBlacklist((prev) => prev.filter((b) => b.id !== id));
    void contactApi.removeBlacklist(id).catch(() => undefined);
  }, []);

  const addBlacklist = useCallback((entry: Omit<BlacklistEntry, "id">) => {
    void contactApi
      .addBlacklist(entry.target, entry.kind, entry.reason)
      .then((saved) =>
        setBlacklist((prev) => [
          saved,
          ...prev.filter((b) => b.target !== saved.target),
        ]),
      )
      .catch(() => undefined);
  }, []);

  const upsertRule = useCallback(
    async (rule: InboxRule) => {
      const saved = await ruleApi.saveRule(rule);
      if (!isCurrentProfile()) return;
      setRules((prev) =>
        prev.some((r) => r.id === saved.id)
          ? prev.map((r) => (r.id === saved.id ? saved : r))
          : [...prev, saved],
      );
      return saved;
    },
    [isCurrentProfile],
  );
  const toggleRule = useCallback(
    async (id: string) => {
      const target = rules.find((r) => r.id === id);
      if (target) await upsertRule({ ...target, enabled: !target.enabled });
    },
    [rules, upsertRule],
  );
  const deleteRule = useCallback(
    async (id: string) => {
      await ruleApi.deleteRule(id);
      if (!isCurrentProfile()) return;
      setRules((prev) => prev.filter((r) => r.id !== id));
    },
    [isCurrentProfile],
  );

  const clearCollections = useCallback(() => {
    setAccounts([]);
    setContacts([]);
    setBlacklist([]);
    setRules([]);
  }, []);

  const activeProfile =
    profiles.find((p) => p.id === activeProfileId) ?? profiles[0] ?? null;

  const directory = useGroupDirectory(
    activeProfileId,
    Boolean(activeProfile?.locked),
  );
  useContactSyncEvents(
    activeProfileId,
    Boolean(activeProfile?.locked),
    setContacts,
    directory,
  );
  return {
    ...useCloudFolders(activeProfileId, accounts),
    ...directory,
    isDesktop: desktop,
    profiles,
    setProfiles,
    activeProfileId,
    setActiveProfileId,
    activeProfile,
    launchBehavior,
    setLaunchBehavior,
    accounts,
    setAccounts,
    addAccount,
    updateAccount,
    removeAccount,
    contacts,
    setContacts,
    upsertContact,
    deleteContact,
    toggleContactVip,
    blacklist,
    setBlacklist,
    addBlacklist,
    removeBlacklist,
    rules,
    setRules,
    upsertRule,
    toggleRule,
    deleteRule,
    clearCollections,
  };
}
