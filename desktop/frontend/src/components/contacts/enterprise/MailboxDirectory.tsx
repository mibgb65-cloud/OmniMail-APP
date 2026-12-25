import { useMemo, useState } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { DirectoryToolbar } from "./DirectoryToolbar";
import { Button } from "../../ui/button";
import { DepartmentTree } from "./DepartmentTree";
import { DirectoryMembers } from "./DirectoryMembers";
import type { DirectoryProps } from "./EnterpriseDirectoryModal";
import { alreadyIncluded } from "./recipients";
import { RecipientTargets } from "./RecipientTargets";
import {
  appendAddresses,
  selectedPeople,
  usedAddresses,
  type Selection,
} from "./selection";
import { usePickerDirectory } from "./usePickerDirectory";

export function MailboxDirectory({
  accountId,
  enterprise,
  draftId,
  field = "to",
  close,
}: DirectoryProps & {
  accountId: string;
  enterprise: boolean;
  close: () => void;
}) {
  const { t } = useI18n();
  const { workspace, composeStore, toastStore } = useApp();
  const picker = usePickerDirectory(enterprise ? accountId : "", !!draftId);
  const { query, setQuery, source, members, filtered, remote } = picker;
  const [destination, setDestination] = useState(field);
  const [selection, setSelection] = useState<Selection>(new Map());
  const [opening, setOpening] = useState(false);
  const reloading = remote.busy && !!remote.directory;
  const draft = draftId ? composeStore.draft : null;
  const { people, included } = useMemo(
    () => selectedPeople(members, selection, draft),
    [members, selection, draft],
  );
  // 重读后清掉已移除、被拦截或草稿已有的地址，避免它们在下一次重读时自行选中。
  if (included.size !== selection.size) setSelection(included);
  const used = usedAddresses(draft);
  for (const address of included.keys()) used.add(address);
  const remove = (address: string) => {
    const next = new Map(included);
    next.delete(address);
    setSelection(next);
  };
  const add = async () => {
    if (!included.size || opening || reloading) return;
    if (draftId) {
      composeStore.setDraft((prev) => {
        if (!prev || prev.id !== draftId || prev.accountId !== accountId)
          return prev;
        const addresses = appendAddresses(members, included, prev);
        return {
          ...prev,
          ...addresses,
          showCcBcc:
            prev.showCcBcc || !!(addresses.cc.length || addresses.bcc.length),
        };
      });
    } else {
      setOpening(true);
      const result = await composeStore.openPrefilledCompose({
        accountId,
        ...appendAddresses(members, included),
      });
      setOpening(false);
      if (result.status !== "opened") {
        toastStore.pushToast({
          tone: "danger",
          title: t("enterprise.writeFailed"),
        });
        return;
      }
      workspace.setScreen("mail");
    }
    close();
  };
  return (
    <>
      {draftId && (
        <div
          className="ed-sources"
          role="group"
          aria-label={t("contacts.directoryAria")}
        >
          {picker.sources.map(({ id, label }) => (
            <Button
              key={id}
              variant="plain"
              aria-pressed={source === id}
              onClick={() => picker.switchSource(id)}
            >
              {label}
            </Button>
          ))}
        </div>
      )}
      <DirectoryToolbar
        local={source !== "enterprise"}
        query={query}
        setQuery={setQuery}
        busy={remote.busy}
        syncing={remote.syncing}
        error={remote.error}
        updatedAt={remote.directory?.updatedAt}
        refresh={remote.refresh}
        onEnter={() => {
          const person = filtered.find(
            (member) =>
              !member.blocked &&
              !included.has(member.email) &&
              !alreadyIncluded(member, used),
          );
          if (person) {
            setSelection(new Map(included).set(person.email, destination));
            setQuery("");
          }
        }}
      />
      <div className="ed-grid" data-source={source}>
        {source !== "local" && (
          <DepartmentTree
            groups={source === "groups"}
            tree={picker.tree}
            total={picker.total}
            value={picker.current}
            choose={picker.choose}
          />
        )}
        <DirectoryMembers
          key={JSON.stringify([source, picker.current, query])}
          members={filtered}
          used={used}
          selected={included}
          target={destination}
          change={setSelection}
          empty={picker.empty}
        />
        <RecipientTargets
          people={people}
          draft={draft}
          active={destination}
          activate={setDestination}
          remove={remove}
        />
      </div>
      <div className="ed-footer">
        <span aria-live="polite">
          {t("enterprise.selected", { count: included.size })}
        </span>
        {!!included.size && (
          <Button
            variant="ghost"
            size="sm"
            onClick={() => setSelection(new Map())}
          >
            {t("enterprise.clear")}
          </Button>
        )}
        <Button variant="secondary" onClick={close}>
          {t("common.cancel")}
        </Button>
        <Button
          disabled={!included.size || opening || reloading}
          onClick={() => void add()}
        >
          {t(draftId ? "enterprise.add" : "enterprise.newDraft")}
        </Button>
      </div>
    </>
  );
}
