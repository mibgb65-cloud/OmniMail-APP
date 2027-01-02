import { type KeyboardEvent, useLayoutEffect, useRef, useState } from "react";
import type { ImportSyncFolder } from "../../../../../bindings/omnimail/internal/syncer/models";
import { useI18n } from "../../../../i18n";
import { folderPath } from "../../../../state/cloudFolders";
import { Icon } from "../../../common/Icon";
import { Button } from "../../../ui/button";
import { Input } from "../../../ui/input";

export function FolderChoices({
  folders,
  create,
  selected,
  onChange,
}: {
  folders: ImportSyncFolder[];
  create: boolean;
  selected: string;
  onChange: (id: string) => void;
}) {
  const { t } = useI18n();

  const [query, setQuery] = useState("");
  const list = useRef<HTMLDivElement>(null);
  const label = create ? t("folders.parent") : t("folders.to");
  const roles: Record<string, string> = {
    inbox: t("mailImport.folderInbox"),
    sent: t("mailImport.folderSent"),
    drafts: t("sidebar.drafts"),
    archive: t("mailImport.folderArchive"),
    spam: t("sidebar.spam"),
    trash: t("sidebar.trash"),
  };
  const options = folders
    .filter((f) => (create ? f.canCreate : f.selectable))
    .map((f) => ({ id: f.id, path: folderPath(f), role: roles[f.role] }));
  if (create) options.unshift({ id: "", path: t("folders.root"), role: "" });
  const search = query.trim().toLowerCase();
  const filtered = options.filter((o) =>
    (o.path + " " + (o.role || "")).toLowerCase().includes(search),
  );
  const current = options.find((o) => o.id === selected);
  const focusId =
    current && filtered.includes(current) ? selected : filtered[0]?.id;
  useLayoutEffect(() => {
    const el = list.current;
    if (!el) return;
    const row = el.querySelector<HTMLElement>('[aria-checked="true"]');
    el.scrollTop = row
      ? row.offsetTop - (el.clientHeight - row.offsetHeight) / 2
      : 0;
  }, [search]);
  return (
    <div className="sync-field">
      <span>{label}</span>
      <div className="sync-options">
        {options.length > 6 && (
          <div className="sync-find">
            <Icon name="search" size={14} />
            <Input
              type="search"
              aria-label={t("folders.find")}
              placeholder={t("folders.find")}
              value={query}
              onChange={(e) => setQuery(e.target.value)}
            />
          </div>
        )}
        <div
          ref={list}
          onKeyDown={chooseWithKeys}
          className="sync-rows"
          role="radiogroup"
          aria-label={label}
        >
          {filtered.map((o) => (
            <Button
              key={o.id}
              variant="plain"
              role="radio"
              aria-checked={selected === o.id}
              tabIndex={focusId === o.id ? 0 : -1}
              onClick={() => onChange(o.id)}
            >
              <Icon name="folder" size={15} />
              <span>
                {o.path}
                {o.role && o.role !== o.path && <small>{o.role}</small>}
              </span>
              {selected === o.id && <Icon name="check" size={16} />}
            </Button>
          ))}
          {!filtered.length && <p>{t("folders.emptySearch")}</p>}
        </div>
      </div>
      {search && current && !filtered.includes(current) && (
        <p>{t("mailImport.syncSelected", { path: current.path })}</p>
      )}
    </div>
  );
}

export function chooseWithKeys(e: KeyboardEvent<HTMLDivElement>) {
  if (e.nativeEvent.isComposing || !(e.target instanceof HTMLButtonElement))
    return;
  const options = Array.from(
    e.currentTarget.querySelectorAll<HTMLButtonElement>('button[role="radio"]'),
  );
  const count = options.length;
  const index = options.indexOf(e.target);
  const next: Record<string, number> = {
    ArrowLeft: (index + count - 1) % count,
    ArrowUp: (index + count - 1) % count,
    ArrowDown: (index + 1) % count,
    ArrowRight: (index + 1) % count,
    Home: 0,
    End: count - 1,
  };
  const button = options[next[e.key]];
  if (!button) return;
  e.preventDefault();
  button.focus();
  button.click();
}
