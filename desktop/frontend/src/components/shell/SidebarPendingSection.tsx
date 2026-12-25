import { Button } from "../ui/button";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { useOptionalChatView } from "../../state/ChatViewContext";
import { Icon } from "../common/Icon";
import { countForFolder } from "./sidebarFolders";

export function SidebarPendingSection({
  compact = false,
  onNavigate,
}: {
  compact?: boolean;
  onNavigate?: () => void;
}) {
  const { workspace, mailStore } = useApp();
  const chatView = useOptionalChatView();
  const { t } = useI18n();
  const { mails, folderCounts, activeFolder, activeLabelId, searchQuery } =
    mailStore;

  const outboxCount = countForFolder(mails, "outbox", folderCounts);
  const scheduledCount = countForFolder(mails, "scheduled", folderCounts);
  if (outboxCount <= 0 && scheduledCount <= 0) {
    return null;
  }

  const inMail = workspace.screen === "mail";
  const isChatMode = chatView?.viewMode === "chat";
  const canHighlight = inMail && !isChatMode && !activeLabelId && !searchQuery;
  const outboxActive = canHighlight && activeFolder === "outbox";
  const scheduledActive = canHighlight && activeFolder === "scheduled";
  const itemClass = compact ? "nav-item nav-item-drawer" : "nav-item";
  const iconSize = compact ? 13 : 14;
  const openFolder = (folder: "outbox" | "scheduled") => {
    chatView?.setViewMode("list");
    workspace.setScreen("mail");
    mailStore.selectFolder(folder);
    onNavigate?.();
  };

  return (
    <div className="nav-section">
      <Button
        variant="plain"
        className={`${itemClass}${outboxActive ? " active" : ""}`}
        data-nav-current={outboxActive}
        aria-current={outboxActive ? "page" : undefined}
        onClick={() => openFolder("outbox")}
      >
        <span className="nav-item-main">
          <Icon name="upload" size={iconSize} />
          <span className="nav-item-label">{t("sidebar.outbox")}</span>
        </span>
        <span className="nav-count">{outboxCount}</span>
      </Button>
      <Button
        variant="plain"
        className={`${itemClass}${scheduledActive ? " active" : ""}`}
        data-nav-current={scheduledActive}
        aria-current={scheduledActive ? "page" : undefined}
        onClick={() => openFolder("scheduled")}
      >
        <span className="nav-item-main">
          <Icon name="calendar" size={iconSize} />
          <span className="nav-item-label">{t("sidebar.scheduled")}</span>
        </span>
        <span className="nav-count">{scheduledCount}</span>
      </Button>
    </div>
  );
}
