import { MemberList } from "./MemberList";
import { useMemo, useState } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { Checkbox } from "../../common/Checkbox";
import { CustomSelect } from "../../common/CustomSelect";
import { Button } from "../../ui/button";
import { Input } from "../../ui/input";
import type { GroupChange } from "../../../services/contactGroups";
import { sameGroup } from "../contactViews";

interface Props {
  group: string;
  destinations: string[];
  busy: boolean;
  apply: (change: GroupChange) => Promise<boolean>;
  importCards: (group: string) => Promise<boolean>;
}

export function GroupMembers({
  group,
  destinations,
  busy,
  apply,
  importCards,
}: Props) {
  const { workspace } = useApp();
  const { t, localizeGroup } = useI18n();
  const [adding, setAdding] = useState(false);
  const [query, setQuery] = useState("");
  const [selected, setSelected] = useState<string[]>([]);
  const [moving, setMoving] = useState(false);
  const [target, setTarget] = useState("");
  const search = query.trim().toLowerCase();
  const people = useMemo(() => {
    const candidates = workspace.contacts.filter(
      (contact) =>
        contact.groups.some((name) => sameGroup(name, group)) !== adding,
    );
    if (!search) return candidates;
    return candidates.filter((contact) =>
      [contact.name, contact.email, ...(contact.alternateEmails ?? [])].some(
        (value) => value.toLowerCase().includes(search),
      ),
    );
  }, [workspace.contacts, group, adding, search]);
  const checked = new Set(selected);
  const selectedVisible = people.filter((p) => checked.has(p.id)).length;
  const destination =
    destinations.find((name) => sameGroup(name, target)) ?? destinations[0];
  const switchMode = (next: boolean) => {
    setAdding(next);
    setQuery("");
    setSelected([]);
    setMoving(false);
    setTarget("");
  };
  const submit = async () => {
    const change: GroupChange = adding
      ? { action: "add", target: group }
      : moving
        ? { action: "move", source: group, target: destination }
        : { action: "remove", source: group };
    if (await apply({ ...change, ids: selected })) switchMode(false);
  };
  const checkAll = (value: boolean) => {
    const next = new Set(selected);
    for (const person of people) {
      if (value) next.add(person.id);
      else next.delete(person.id);
    }
    setSelected([...next]);
  };
  const empty = search
    ? t("contacts.noMatches")
    : adding
      ? t("contacts.noMoreMembers")
      : t("contacts.noMembers");
  return (
    <div className="group-members">
      <div className="group-actions">
        {adding ? (
          <Button
            variant="ghost"
            size="sm"
            disabled={busy}
            onClick={() => switchMode(false)}
          >
            {t("common.back")}
          </Button>
        ) : (
          <>
            <Button size="sm" disabled={busy} onClick={() => switchMode(true)}>
              {t("contacts.addMembers")}
            </Button>
            <Button
              variant="secondary"
              size="sm"
              disabled={busy}
              onClick={() => void importCards(group)}
            >
              {t("contacts.importVCard")}
            </Button>
          </>
        )}
        <Input
          type="search"
          aria-label={t("contacts.memberSearch")}
          placeholder={t("contacts.memberSearch")}
          value={query}
          disabled={busy || moving}
          onChange={(event) => setQuery(event.target.value)}
        />
      </div>
      <div className="group-toggle-all">
        <Checkbox
          checked={people.length > 0 && selectedVisible === people.length}
          indeterminate={selectedVisible > 0 && selectedVisible < people.length}
          disabled={busy || moving || !people.length}
          onChange={checkAll}
          ariaLabel={t("contacts.selectContacts")}
        >
          {search ? t("contacts.selectResults") : t("contacts.selectContacts")}
        </Checkbox>
        <span aria-live="polite">
          {t("contacts.selectedCount", { count: selected.length })}
        </span>
      </div>
      <MemberList
        people={people}
        checked={checked}
        disabled={busy || moving}
        empty={empty}
        onCheck={(id, value) =>
          setSelected((ids) =>
            value ? [...ids, id] : ids.filter((item) => item !== id),
          )
        }
      />
      <div className="group-member-actions">
        {adding ? (
          <Button
            size="sm"
            disabled={busy || !selected.length}
            onClick={() => void submit()}
          >
            {t("common.add")}
          </Button>
        ) : moving ? (
          <>
            <CustomSelect
              ariaLabel={t("contacts.targetGroup")}
              disabled={busy}
              value={destination}
              options={destinations.map((name) => ({
                value: name,
                label: localizeGroup(name),
              }))}
              onChange={setTarget}
            />
            <Button
              variant="ghost"
              size="sm"
              disabled={busy}
              onClick={() => setMoving(false)}
            >
              {t("common.cancel")}
            </Button>
            <Button
              size="sm"
              disabled={busy || !destination}
              onClick={() => void submit()}
            >
              {t("common.confirm")}
            </Button>
          </>
        ) : (
          <>
            <Button
              size="sm"
              variant="secondary"
              disabled={busy || !selected.length}
              onClick={() => void submit()}
            >
              {t("contacts.removeMembers")}
            </Button>
            <Button
              size="sm"
              disabled={busy || !selected.length || !destinations.length}
              onClick={() => setMoving(true)}
            >
              {t("contacts.moveTo")}…
            </Button>
          </>
        )}
      </div>
    </div>
  );
}
