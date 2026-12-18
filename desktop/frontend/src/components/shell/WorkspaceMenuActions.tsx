import { useApp } from "../../state/AppContext";
import { useI18n } from "../../i18n";
import { isMacClient } from "../../utils/platform";
import { Icon } from "../common/Icon";
import { Kbd } from "../ui/kbd";
import { Button } from "../ui/button";
import type { useProfileActions } from "./useProfileActions";

type Props = Pick<ReturnType<typeof useProfileActions>, "manage" | "lock"> & {
  dismiss: () => void;
};

export function WorkspaceMenuActions({ dismiss, manage, lock }: Props) {
  const { t } = useI18n();
  const { workspace, updateStore } = useApp();
  const isMac = isMacClient(updateStore?.buildInfo?.platform);
  const settings = (tab: "about" | "general") => {
    dismiss();
    workspace.setOverlay({ type: "settings", tab });
  };
  return (
    <div className="space-menu-actions" role="group">
      <Button
        role="menuitem"
        variant="plain"
        className="space-option"
        onClick={() => manage("create")}
      >
        <Icon name="plus" size={16} />
        {t("overlays.profNewWorkspaceBtn")}
      </Button>
      <Button
        role="menuitem"
        variant="plain"
        className="space-option"
        onClick={() => manage("switch")}
      >
        <Icon name="workspace" size={16} />
        {t("overlays.profManageHeading")}
      </Button>
      <Button
        role="menuitem"
        variant="plain"
        className="space-option space-settings"
        onClick={() => settings("general")}
      >
        <Icon name="settings" size={16} />
        {t("sidebar.settings")}
        <Kbd className="space-shortcut">{isMac ? "⌘," : "Ctrl+,"}</Kbd>
      </Button>
      {updateStore?.chipVisible && window.innerWidth < 860 && (
        <Button
          role="menuitem"
          variant="plain"
          className="space-option space-update"
          onClick={() => settings("about")}
        >
          <Icon name="download" size={16} />
          {t("updater.aboutFooterHasUpdate")}
        </Button>
      )}
      {workspace.activeProfile?.pinEnabled && (
        <Button
          role="menuitem"
          variant="plain"
          className="space-option"
          onClick={() => void lock()}
        >
          <Icon name="lock" size={16} />
          {t("sidebar.lockWorkspaceAria")}
        </Button>
      )}
    </div>
  );
}
