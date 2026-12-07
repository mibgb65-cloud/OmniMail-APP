import { useRef, type CSSProperties, type MouseEvent } from "react";
import { MailAiSidebar } from "./components/ai/MailAiSidebar";
import { useAiPanelResize } from "./components/ai/useAiPanelResize";
import { ToastStack } from "./components/common/ToastStack";
import { OtpFloatingOverlay } from "./components/common/OtpFloatingCard";
import { ComposeDock } from "./components/compose/ComposeDock";
import { ComposeModal } from "./components/compose/ComposeModal";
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
import { usePlatformDomSync } from "./state/usePlatformDomSync";
import { usePresence } from "./state/usePresence";

function blockChromeContextMenu(e: MouseEvent<HTMLElement>) {
  const el = e.target as HTMLElement | null;
  if (el?.closest("input, textarea, [contenteditable='true']")) return;
  e.preventDefault();
}

function OmniMailShell() {
  const {
    viewport,
    workspace,
    desktopBridge,
    mailStore,
    mailViewMode,
    aiStore,
    toastStore,
    updateStore,
  } = useApp();
  const chatView = useOptionalChatView();
  const { t } = useI18n();
  const { isMac, dataPlatform, isFullscreen } = usePlatformDomSync(
    updateStore.buildInfo.platform,
  );
  const contactsNav = useContactsNavState();
  const splashAccountCount =
    workspace.accounts.length || (workspace.activeProfile?.accountCount ?? 0);
  const isLockedBoot =
    Boolean(workspace.activeProfile?.locked) ||
    (workspace.overlay.type === "profile-manage" &&
      workspace.overlay.mode === "unlock");
  const primaryListReady =
    workspace.screen !== "mail" ||
    isLockedBoot ||
    workspace.accounts.length === 0 ||
    (mailViewMode === "chat"
      ? Boolean(chatView?.listLoadedOnce)
      : !mailStore.isInitialLoading);
  const splash = useLaunchSplash({
    accountCount: splashAccountCount,
    workspaceReady:
      (desktopBridge.bootstrapReady ?? true) &&
      (workspace.accountsHydrated ?? true) &&
      primaryListReady,
  });
  const activeRoute = resolveStageRoute(workspace.screen);

  const isMailScreen = workspace.screen === "mail";
  const isOnboarding = workspace.screen === "onboarding";
  const dockAi = !isOnboarding && viewport === "wide";
  const stageRef = useRef<HTMLDivElement>(null);
  const aiPanel = useAiPanelResize(stageRef, dockAi, !isOnboarding);
  const showLeftDrawer =
    (isMailScreen ||
      workspace.screen === "muse" ||
      workspace.screen === "calendar" ||
      workspace.screen === "workbuddy") &&
    viewport === "compact" &&
    workspace.leftNavOpen;
  const leftDrawer = usePresence(showLeftDrawer, 180);

  return (
    <div onContextMenu={blockChromeContextMenu}>
      <div
        className="app-boot-stage"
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
            data-viewport={viewport}
          >
            <TopBar />
            <StatusBanner />
            <div
              ref={stageRef}
              id="workspace-stage"
              className="workspace-stage"
              data-ai-resizing={aiPanel.isResizing}
              style={
                { "--ai-slide-width": `${aiPanel.width}px` } as CSSProperties
              }
            >
              <main
                className="workspace-grid"
                aria-label={t("common.mainWorkspace")}
              >
                {activeRoute === "contacts" ? (
                  <ContactsSidebar {...contactsNav} />
                ) : (
                  <Sidebar />
                )}
                <WorkspaceStageSlot
                  activeRoute={activeRoute}
                  contactsNav={contactsNav}
                  aiDocked={dockAi ? aiStore.aiOpen : undefined}
                />
              </main>

              {leftDrawer.mounted && (
                <LeftNavDrawer closing={leftDrawer.closing} />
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
            <ComposeModal />
            <ComposeDock />
            <McpSendApprovalDock />
          </>
        )}
        <ConnectSyncDock />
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
          progress={splash.progress}
          isSlowLoad={splash.isSlowLoad}
          statusText={splash.statusText}
          version={updateStore.buildInfo.version}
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
