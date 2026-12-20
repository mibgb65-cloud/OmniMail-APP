import { createPortal } from "react-dom";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { Icon } from "../common/Icon";
import { Button } from "../ui/button";
import { Separator } from "../ui/separator";
import { SpaceChoice, SpaceMark } from "./SpaceChoice";
import { WorkspaceMenuActions } from "./WorkspaceMenuActions";
import { useProfileActions } from "./useProfileActions";
import { useSidebarPopover } from "./useSidebarPopover";

export function ProfileSwitcherCard({
  compact = false,
  rail = false,
}: {
  compact?: boolean;
  rail?: boolean;
}) {
  const { workspace } = useApp();
  const { t, localizeText } = useI18n();
  const active = workspace.activeProfile;
  const name = localizeText(active?.name || t("common.personalWorkspace"));
  const badge = localizeText(active?.badge || t("common.personalBadge"));
  const available =
    !active?.locked &&
    (!workspace.overlay || workspace.overlay.type === "none") &&
    (!rail || !workspace.leftNavOpen);
  const {
    id,
    trigger: triggerRef,
    menu: menuRef,
    geometry: geo,
    close,
    onTriggerKeyDown,
    onMenuKeyDown,
    activate,
  } = useSidebarPopover(available, rail ? "right-end" : "vertical");
  const dismiss = () => {
    close();
    if (compact) workspace.setLeftNavOpen(false);
  };
  const { busy, choose, manage, lock } = useProfileActions(dismiss);
  return (
    <>
      <Button
        variant="plain"
        className={
          rail
            ? "icon-rail-btn space-trigger rail-space-trigger"
            : "space-trigger"
        }
        ref={triggerRef}
        aria-label={t("sidebar.railSwitchProfileTip", { name })}
        aria-haspopup="menu"
        aria-expanded={!!geo}
        aria-controls={geo ? id : undefined}
        disabled={busy}
        onKeyDown={onTriggerKeyDown}
        onClick={(e) => activate(e.detail === 0)}
      >
        <SpaceMark label={name} color={active?.color} badge={badge} />
        {!rail && (
          <>
            <span className="truncate">{name}</span>
            <Icon name="chevronUp" size={14} className="space-chevron" />
          </>
        )}
      </Button>
      {geo &&
        createPortal(
          <div
            className="sidebar-popup space-popup"
            id={id}
            ref={menuRef}
            role="menu"
            aria-label={t("sidebar.switchProfileAria")}
            style={{
              left: geo.left,
              top: geo.top,
              bottom: geo.bottom,
              width: geo.width,
              maxHeight: geo.maxHeight,
            }}
            data-side={geo.side}
            onKeyDown={onMenuKeyDown}
          >
            <div className="space-popup-list" role="group">
              {workspace.profiles.map((profile) => {
                const current = profile.id === workspace.activeProfileId;
                const label = localizeText(profile.name);
                return (
                  <Button
                    key={profile.id}
                    variant="plain"
                    className="space-option"
                    role="menuitemradio"
                    aria-checked={current}
                    onClick={() => void choose(profile)}
                  >
                    <SpaceChoice
                      name={label}
                      color={profile.color}
                      badge={localizeText(profile.badge)}
                      accounts={
                        current
                          ? workspace.accounts.length
                          : profile.accountCount
                      }
                      current={current}
                      locked={profile.locked}
                    />
                  </Button>
                );
              })}
            </div>
            <Separator className="space-divider" />
            <WorkspaceMenuActions
              dismiss={dismiss}
              manage={manage}
              lock={lock}
            />
          </div>,
          document.body,
        )}
    </>
  );
}
