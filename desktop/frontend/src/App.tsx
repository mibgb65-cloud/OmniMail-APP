import { AgentCompanion } from "./components/ai/collaboration/AgentCompanion";
import { useRef, type CSSProperties, type MouseEvent } from "react";
import { MailAiSidebar } from "./components/ai/MailAiSidebar";
import { ToastStack } from "./components/common/ToastStack";
import { OtpFloatingOverlay } from "./components/common/OtpFloatingCard";
import { ComposeDock } from "./components/compose/ComposeDock";
import { ContactsSidebar } from "./components/contacts/ContactsSidebar";
import { DuplicateCenter } from "./components/contacts/duplicates/DuplicateCenter";
import { useContactsNavState } from "./components/contacts/ContactsWorkspace";
import { TranslationProvider } from "./components/mail/translation/TranslationContext";
import { McpSendApprovalDock } from "./components/mcp/McpSendApprovalDock";
import { ConnectSyncDock } from "./components/onboarding/ConnectSyncDock";
import { OnboardingScreen } from "./components/onboarding/OnboardingScreen";
import { OverlayRouter } from "./components/overlays/OverlayRouter";
import { LaunchSplash } from "./components/shell/LaunchSplash";
import { LeftNavDrawer } from "./components/shell/LeftNavDrawer";
import { Sidebar } from "./components/shell/Sidebar";
import { MailListResizeContext } from "./components/shell/useMailListLayout";
import { useWorkspaceStageLayout } from "./components/shell/useWorkspaceStageLayout";
import { StatusBanner } from "./components/shell/StatusBanner";
import { TopBar } from "./components/shell/TopBar";
import {
  resolveStageRoute,
  WorkspaceStageSlot,
} from "./components/shell/WorkspaceStageSlot";
import { useI18n } from "./i18n";
import { AppProvider, useApp } from "./state/AppContext";
import { ChatViewProvider, useOptionalChatView } from "./state/ChatViewContext";
import { useLaunchSplash } from "./state/useLaunchSplash";
import { useAutomationNotices } from "./state/useAutomationNotices";
import { usePlatformDomSync } from "./state/usePlatformDomSync";
import { usePresence } from "./state/usePresence";
function blockChromeContextMenu(e: MouseEvent<HTMLElement>) {
  const el = e.target as HTMLElement | null;
  if (el?.closest("input, textarea, [contenteditable='true']")) return;
  e.preventDefault();
}
function OmniMailShell() {
  const app = useApp();
  useAutomationNotices();
  const { viewport, workspace, aiStore, toastStore, updateStore } = app;
  const chatView = useOptionalChatView();
  const { t } = useI18n();
  const { isMac, dataPlatform, isFullscreen } = usePlatformDomSync(
    updateStore.buildInfo.platform,
  );
  const nav = useContactsNavState();
  const isLockedBoot =
    Boolean(workspace.activeProfile?.locked) ||
    (workspace.overlay.type === "profile-manage" &&
      workspace.overlay.mode === "unlock");
  const primaryListReady =
    workspace.screen !== "mail" ||
    isLockedBoot ||
    workspace.accounts.length === 0 ||
    (app.mailViewMode === "chat"
      ? Boolean(chatView?.listLoadedOnce)
      : !app.mailStore.isInitialLoading);
  const splash = useLaunchSplash({
    accountCount:
      workspace.accounts.length || (workspace.activeProfile?.accountCount ?? 0),
    workspaceReady:
      (app.desktopBridge.bootstrapReady ?? true) &&
      (workspace.accountsHydrated ?? true) &&
      primaryListReady,
  });
  const activeRoute = resolveStageRoute(workspace.screen);
  const isOnboarding = workspace.screen === "onboarding";
  const dockAi = !isOnboarding && viewport === "wide";
  const stageRef = useRef<HTMLDivElement>(null);
  const { sidebar, mailList, aiPanel, gridStyle } = useWorkspaceStageLayout(
    stageRef,
    viewport,
    !isOnboarding,
    dockAi,
    aiStore.aiOpen,
  );
  const leftDrawer = usePresence(
    !isOnboarding && viewport === "compact" && workspace.leftNavOpen,
    180,
  );

  return (
    <div onContextMenu={blockChromeContextMenu}>
      <div
        className="app-boot-stage"
        style={{ "--ai-slide-width": `${aiPanel.width}px` } as CSSProperties}
        data-platform={dataPlatform}
        data-fullscreen={isMac && isFullscreen ? "true" : undefined}
        data-splash-state={splash.workspaceSplashState}
      >
        {isOnboarding ? (
          <OnboardingScreen />
        ) : (
          <div
            className="app-shell"
            data-platform={dataPlatform}
            data-fullscreen={isMac && isFullscreen ? "true" : undefined}
            data-density={workspace.settings.density}
            data-mail-list-style={workspace.settings.mailListStyle ?? "card"}
            data-viewport={viewport}
          >
            <TopBar sidebar={sidebar} />
            <StatusBanner />
            <div
              ref={stageRef}
              id="workspace-stage"
              className="workspace-stage"
              data-ai-resizing={aiPanel.isResizing}
              data-sidebar-resizing={sidebar.isResizing}
              data-list-resizing={mailList.isResizing}
            >
              <MailListResizeContext.Provider value={mailList.resize}>
                <main
                  className="workspace-grid"
                  style={gridStyle}
                  aria-label={t("common.mainWorkspace")}
                >
                  <div className="sidebar-frame">
                    {activeRoute === "contacts" ? (
                      <ContactsSidebar {...nav} collapsed={sidebar.collapsed} />
                    ) : (
                      <Sidebar
                        onContactView={nav.openView}
                        collapsed={sidebar.collapsed}
                        resize={sidebar.resize}
                      />
                    )}
                  </div>
                  <WorkspaceStageSlot
                    activeRoute={activeRoute}
                    contactsNav={nav}
                    aiDocked={dockAi ? aiStore.aiOpen : undefined}
                  />
                </main>
              </MailListResizeContext.Provider>

              {leftDrawer.mounted && (
                <LeftNavDrawer
                  closing={leftDrawer.closing}
                  onContactView={nav.openView}
                />
              )}
              <MailAiSidebar
                open={aiStore.aiOpen}
                isDrawer={!dockAi}
                resize={aiPanel.separator}
              />
            </div>
          </div>
        )}
        {!isOnboarding && (
          <>
            <ComposeDock />
            <McpSendApprovalDock />
            {!isLockedBoot && (
              <AgentCompanion key={workspace.activeProfileId} />
            )}
          </>
        )}
        {!isOnboarding && <ConnectSyncDock />}
        <OverlayRouter />
        {!isOnboarding && <OtpFloatingOverlay />}
        <ToastStack
          toasts={toastStore.toasts}
          onDismiss={toastStore.dismissToast}
          onPause={toastStore.pauseToast}
          onResume={toastStore.resumeToast}
        />
      </div>
      {splash.phase !== "done" && (
        <LaunchSplash
          waiting={splash.phase === "waiting"}
          exiting={splash.phase === "exiting"}
          isSlowLoad={splash.isSlowLoad}
          statusText={splash.statusText}
        />
      )}
    </div>
  );
}
export default function App() {
  return (
    <AppProvider>
      <TranslationProvider>
        <DuplicateCenter>
          <ChatViewProvider>
            <OmniMailShell />
          </ChatViewProvider>
        </DuplicateCenter>
      </TranslationProvider>
    </AppProvider>
  );
}
