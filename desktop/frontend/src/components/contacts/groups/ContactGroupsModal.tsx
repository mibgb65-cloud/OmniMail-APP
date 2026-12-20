import { useState } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { ModalShell } from "../../common/ModalShell";
import { Icon } from "../../common/Icon";
import { Button } from "../../ui/button";
import { Input } from "../../ui/input";
import { useContactGroups } from "../contactViews";
import { GroupMembers } from "./GroupMembers";
import { useGroupActions } from "./useGroupActions";

export function ContactGroupsModal({ group }: { group?: string }) {
  const { workspace } = useApp();
  const { t, localizeGroup } = useI18n();
  const { busy, changeGroup, importCards } = useGroupActions();
  const groups = useContactGroups();
  const [selected, setSelected] = useState(group ?? "");
  const [mode, setMode] = useState<"create" | "rename" | "delete" | null>(null);
  const [draft, setDraft] = useState("");
  const current =
    groups.find((g) => g.name === selected)?.name ?? groups[0]?.name;
  const target = draft.trim();
  const duplicate = groups.some(
    ({ name }) =>
      name !== (mode === "rename" ? current : undefined) &&
      [name, localizeGroup(name)].some(
        (label) => label.toLowerCase() === target.toLowerCase(),
      ),
  );
  const invalid =
    mode !== "delete" &&
    (!target ||
      duplicate ||
      (mode === "rename" && target === localizeGroup(current)));
  const submit = async () => {
    if (!mode || invalid || busy) return;
    const result = await changeGroup({
      action: mode,
      source: mode === "create" ? undefined : current,
      target: mode === "delete" ? undefined : target,
    });
    if (result) {
      setSelected(mode === "delete" ? "" : target);
      setMode(null);
    }
  };
  return (
    <ModalShell
      heading={t("contacts.manageGroups")}
      maxWidth={770}
      cardClassName="contact-groups-modal"
      onClose={() => {
        if (!busy) workspace.setOverlay({ type: "none" });
      }}
    >
      <div className="group-manager">
        <div className="group-nav">
          <Button
            variant="secondary"
            size="sm"
            disabled={busy}
            onClick={() => {
              setDraft("");
              setMode("create");
            }}
          >
            <Icon name="plus" size={14} />
            {t("contacts.newGroup")}
          </Button>
          <div className="group-nav-list">
            {groups.map(({ name, count }) => (
              <Button
                variant="plain"
                key={name}
                disabled={busy}
                aria-pressed={current === name && mode !== "create"}
                className="nav-item"
                onClick={() => {
                  setSelected(name);
                  setMode(null);
                }}
              >
                <span className="nav-item-label" title={localizeGroup(name)}>
                  {localizeGroup(name)}
                </span>
                <span className="nav-count">{count}</span>
              </Button>
            ))}
          </div>
        </div>
        <div className="group-content">
          {workspace.groupLoadFailed && (
            <div role="alert">{t("contacts.groupLoadError")}</div>
          )}
          {mode ? (
            <form
              className="group-name-form"
              onSubmit={(event) => {
                event.preventDefault();
                void submit();
              }}
            >
              {mode === "delete" ? (
                <strong>
                  {t("contacts.deleteGroupPrompt", {
                    name: localizeGroup(current),
                  })}
                </strong>
              ) : (
                <>
                  <strong>
                    {mode === "create"
                      ? t("contacts.newGroup")
                      : t("contacts.renameGroup")}
                  </strong>
                  <Input
                    autoFocus
                    aria-label={t("contacts.groupName")}
                    placeholder={t("contacts.groupPlaceholder")}
                    value={draft}
                    disabled={busy}
                    maxLength={80}
                    onChange={(event) => setDraft(event.target.value)}
                  />
                  {duplicate && (
                    <span role="alert">{t("contacts.existingGroup")}</span>
                  )}
                </>
              )}
              <div className="group-member-actions">
                <Button
                  size="sm"
                  variant="secondary"
                  disabled={busy}
                  onClick={() => setMode(null)}
                >
                  {t("common.cancel")}
                </Button>
                <Button
                  size="sm"
                  type="submit"
                  variant={mode === "delete" ? "destructive" : "default"}
                  disabled={busy || invalid}
                >
                  {mode === "delete" ? t("common.delete") : t("common.save")}
                </Button>
              </div>
            </form>
          ) : current ? (
            <>
              <div className="group-title">
                <strong className="truncate" title={localizeGroup(current)}>
                  {localizeGroup(current)}
                </strong>
                <Button
                  size="sm"
                  variant="ghost"
                  disabled={busy}
                  onClick={() => {
                    setDraft(localizeGroup(current));
                    setMode("rename");
                  }}
                >
                  {t("contacts.renameGroup")}
                </Button>
                <Button
                  variant="icon"
                  disabled={busy}
                  aria-label={t("contacts.deleteGroup")}
                  title={t("contacts.deleteGroup")}
                  onClick={() => setMode("delete")}
                >
                  <Icon name="trash" size={15} />
                </Button>
              </div>
              <GroupMembers
                key={current}
                group={current}
                busy={busy}
                apply={changeGroup}
                importCards={importCards}
                destinations={groups
                  .map((g) => g.name)
                  .filter((name) => name !== current)}
              />
            </>
          ) : (
            <span className="group-empty">{t("contacts.noGroups")}</span>
          )}
        </div>
      </div>
    </ModalShell>
  );
}
