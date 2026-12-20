import { SidebarAccountSection } from "./SidebarAccountSection";
import { SidebarLabelSection } from "./SidebarLabelSection";
import { SidebarMuseSection } from "./SidebarMuseSection";
import { SidebarPendingSection } from "./SidebarPendingSection";
import { SidebarWorkBuddySection } from "./SidebarWorkBuddySection";

export function SidebarAccountsAndLabels({
  onNavigate,
}: {
  onNavigate?: () => void;
}) {
  return (
    <>
      <SidebarPendingSection
        compact={Boolean(onNavigate)}
        onNavigate={onNavigate}
      />

      <SidebarAccountSection onNavigate={onNavigate} />

      <div className="sidebar-divider" />

      <SidebarLabelSection onNavigate={onNavigate} />

      <SidebarWorkBuddySection onNavigate={onNavigate} />
      <SidebarMuseSection onNavigate={onNavigate} />
    </>
  );
}
