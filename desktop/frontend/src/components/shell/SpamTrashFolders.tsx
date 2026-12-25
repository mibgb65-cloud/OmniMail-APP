import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { useOptionalChatView } from "../../state/ChatViewContext";
import { Icon } from "../common/Icon";
import { Tooltip } from "../common/Tooltip";
import { Button } from "../ui/button";
import { Separator } from "../ui/separator";
import { useFolderReadMenu } from "./useFolderReadMenu";

interface FolderProps {
  placement: "archive" | "bottom";
  layout?: "wide" | "drawer" | "rail";
}

export function SpamTrashFolders({ placement, layout = "wide" }: FolderProps) {
  const { workspace, mailStore } = useApp();
  const { t } = useI18n();
  const chat = useOptionalChatView();
  const menu = useFolderReadMenu();
  const position = workspace.settings?.spamTrashPosition ?? "archive";
  if (position !== placement) return null;
  const rail = layout === "rail";
  const bottom = placement === "bottom";
  const drawer = layout === "drawer";
  const items = (["spam", "trash"] as const).map((folder) => {
    const label = t(folder === "spam" ? "sidebar.spam" : "sidebar.trash");
    const active =
      (!rail || !workspace.leftNavOpen) &&
      workspace.screen === "mail" &&
      chat?.viewMode !== "chat" &&
      !mailStore.activeLabelId &&
      !mailStore.searchQuery &&
      mailStore.activeFolder === folder;
    const style = rail
      ? "icon-rail-btn"
      : bottom
        ? "sidebar-mini-btn"
        : drawer
          ? "nav-item nav-item-drawer"
          : "nav-item";
    const button = (
      <Button
        key={folder}
        variant="plain"
        className={style + (active ? " active" : "")}
        aria-label={label}
        data-nav-current={active}
        aria-current={active ? "page" : undefined}
        onContextMenu={(event) => menu.open(event, folder, label)}
        onClick={() => {
          chat?.setViewMode("list");
          workspace.setScreen("mail");
          mailStore.selectFolder(folder);
          if (drawer) workspace.setLeftNavOpen(false);
        }}
      >
        {rail ? (
          <Icon name={folder} size={15} />
        ) : (
          <span className="nav-item-main">
            <Icon name={folder} size={bottom || drawer ? 13 : 14} />
            <span className="nav-item-label">{label}</span>
          </span>
        )}
      </Button>
    );
    return rail ? (
      <Tooltip key={folder} label={label} placement="right">
        {button}
      </Tooltip>
    ) : (
      button
    );
  });
  return (
    <>
      {menu.popup}
      {(!bottom || rail) && (
        <Separator className={rail ? "icon-rail-divider" : "sidebar-divider"} />
      )}
      {bottom && !rail ? (
        <div className="sidebar-footer-pair">{items}</div>
      ) : (
        items
      )}
    </>
  );
}
