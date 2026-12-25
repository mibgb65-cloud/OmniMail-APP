import { Button } from "../ui/button";
import { Input } from "../ui/input";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { isWailsDesktop } from "../../state/storageHelpers";
import { Icon } from "../common/Icon";
import { supportsDirectory } from "./enterprise/mailbox";
import { useContactGroups } from "./contactViews";
import { ContactsToolbarActions } from "./ContactsToolbarActions";
import { useDuplicateCenter } from "./duplicates/DuplicateCenter";
import { DuplicateNotice } from "./duplicates/DuplicateNotice";

export function ContactsDirectoryHeader({
  title,
  blacklist,
  compact,
  query,
  groupFilter,
  onQuery,
  onGroup,
}: {
  title: string;
  blacklist: boolean;
  compact: boolean;
  query: string;
  groupFilter: string | null;
  onQuery: (value: string) => void;
  onGroup: (value: string | null) => void;
}) {
  const { workspace } = useApp();
  const { t, localizeGroup } = useI18n();
  const center = useDuplicateCenter();
  const groups = useContactGroups();
  return (
    <div className="contacts-dir-header">
      <div className="row-between contact-heading">
        <h1 className="modal-title truncate">{title}</h1>
        {!blacklist &&
          isWailsDesktop() &&
          workspace.accounts.some(supportsDirectory) && (
            <Button
              size="sm"
              variant="ghost"
              className="enterprise-open"
              onClick={() =>
                workspace.setOverlay({ type: "enterprise-directory" })
              }
            >
              <Icon name="workspace" size={14} /> {t("enterprise.title")}
            </Button>
          )}
        {!blacklist && (
          <Button
            size="sm"
            variant="ghost"
            onClick={() =>
              workspace.setOverlay({
                type: "contact-groups",
                group: groupFilter ?? undefined,
              })
            }
          >
            <Icon name="users" size={14} /> {t("contacts.manageGroups")}
          </Button>
        )}
      </div>
      {!blacklist && (
        <>
          <div
            className="contacts-directory-toolbar"
            role="toolbar"
            aria-label={t("contacts.toolbarAria")}
          >
            <ContactsToolbarActions
              group={groupFilter}
              groupCount={center.groups.length}
              onReview={() =>
                workspace.setOverlay({
                  type: "contact-duplicates",
                  mode: "review",
                })
              }
            />
            <div className="contacts-toolbar-end">
              <Input
                type="search"

                value={query}
                onChange={(e) => onQuery(e.target.value)}
                aria-label={t("contacts.searchAria")}
                placeholder={t("contacts.searchPlaceholder")}
              />
              <Button
                size="sm"
                title={t("contacts.newContact")}
                aria-label={t("contacts.newContact")}
                onClick={() =>
                  workspace.setOverlay({
                    type: "contact-edit",
                    group: groupFilter ?? undefined,
                  })
                }
              >
                <Icon name="plus" size={14} />
                <span>{t("contacts.newContact")}</span>
              </Button>
            </div>
          </div>
          <DuplicateNotice />
          {compact && (
            <div className="contacts-compact-groups">
              {[null, ...groups.map((group) => group.name)].map((group) => (
                <Button
                  variant="ghost"
                  aria-pressed={groupFilter === group}
                  size="sm"
                  key={group === null ? "all" : "group-" + group}
                  onClick={() => onGroup(groupFilter === group ? null : group)}
                >
                  {group ? localizeGroup(group) : t("contacts.allGroups")}
                </Button>
              ))}
            </div>
          )}
        </>
      )}
    </div>
  );
}
