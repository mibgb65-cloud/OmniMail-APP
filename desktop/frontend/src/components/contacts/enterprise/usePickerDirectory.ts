import { useMemo, useState } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { sameGroup, useContactGroups } from "../contactViews";
import {
  departmentTree,
  hasDepartment,
  matchingMembers,
  type Department,
} from "./departments";
import { localDirectory } from "./localDirectory";
import { linkAddresses } from "./selection";
import { useDirectory } from "./useDirectory";

type Source = "local" | "groups" | "enterprise";

export function usePickerDirectory(account: string, compose: boolean) {
  const { workspace } = useApp();
  const { t, localizeGroup } = useI18n();
  const { contacts, blacklist } = workspace;
  const groups = useContactGroups();
  const [source, setSource] = useState<Source>(
    account && (!compose || !contacts?.length) ? "enterprise" : "local",
  );
  const [query, setQuery] = useState("");
  const [path, setPath] = useState("");
  const remote = useDirectory(account);
  const { local, enterprise, members } = useMemo(
    () =>
      linkAddresses(
        compose ? localDirectory(contacts ?? [], blacklist) : [],
        remote.directory?.members ?? [],
      ),
    [compose, contacts, blacklist, remote.directory],
  );
  const byGroup = source === "groups";
  const company = source === "enterprise";
  const tree = useMemo(() => {
    if (company) return departmentTree(enterprise);
    const nodes = new Map<string, Department>();
    for (const { name, count } of groups) {
      nodes.set(name, {
        path: name,
        name: localizeGroup(name),
        count,
        children: new Map(),
      });
    }
    return nodes;
  }, [company, enterprise, groups, localizeGroup]);
  const current = byGroup
    ? (groups.find((g) => sameGroup(g.name, path))?.name ??
      groups.find((g) => g.count)?.name ??
      groups[0]?.name ??
      "")
    : company && path && hasDepartment(tree, path)
      ? path
      : "";
  const filtered = useMemo(() => {
    if (company) return matchingMembers(enterprise, current, query);
    const rows = byGroup
      ? local.filter((p) => p.groups.some((name) => sameGroup(name, current)))
      : local;
    return matchingMembers(rows, "", query);
  }, [company, byGroup, enterprise, local, current, query]);
  const sources = [
    { id: "local", label: t("enterprise.local") },
    { id: "groups", label: t("contacts.groupsSection") },
    { id: "enterprise", label: t("enterprise.title") },
  ] as const;
  function switchSource(next: Source) {
    setSource(next);
    setPath("");
    setQuery("");
  }
  function emptyText() {
    if (byGroup && !tree.size) return t("contacts.noGroups");
    if (byGroup && !tree.get(current)?.count) return t("contacts.noMembers");
    if (company && !enterprise.length) {
      return remote.busy || remote.error ? "" : t("enterprise.emptyDirectory");
    }
    if (!company && !local.length) return t("enterprise.emptyLocal");
    return t("contacts.noMatches");
  }
  return {
    remote,
    members,
    filtered,
    current,
    tree,
    total: enterprise.length,
    query,
    setQuery,
    source,
    switchSource,
    sources: sources.filter((item) => item.id !== "enterprise" || account),
    choose: setPath,
    empty: emptyText(),
  };
}
