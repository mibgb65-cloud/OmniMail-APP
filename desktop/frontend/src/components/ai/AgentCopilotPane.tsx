import { OmniSetup } from "./omni/OmniSetup";
import { useComposer } from "./codex/useComposer";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { FadeScroll } from "../common/scroll-fade/FadeScroll";
import { Button } from "../ui/button";
import { AgentConnection } from "./AgentConnection";
import { AgentComposerBox } from "./AgentComposerBox";
import { AgentCopilotHeader } from "./AgentCopilotHeader";
import { AgentSetupGuideCard } from "./AgentSetupGuideCard";
import { AgentTurnList } from "./AgentTurnList";
import { AiResizeHandle, type AiResizeHandleProps } from "./AiResizeHandle";
import { useAgentStreamScroll } from "./useAiChatScroll";

export function AgentCopilotPane({
  onClose,
  resize,
}: {
  onClose: () => void;
  resize: AiResizeHandleProps;
}) {
  const { t } = useI18n();
  const { workspace, agentStore } = useApp();
  if (workspace.activeProfile?.locked) return null;
  const activeEngine = agentStore.activeEngine;
  const credMode = workspace.settings.agentCredentialMode || "reuse_local";
  const engineStatus = agentStore.activeEngineStatus;
  const isReady = Boolean(
    activeEngine === "omni"
      ? engineStatus?.ready
      : engineStatus?.installed &&
          (engineStatus?.authenticated ||
            (activeEngine === "codex" &&
              ["api_key", "api_gateway"].includes(
                engineStatus.authMode ?? "",
              ))),
  );
  const isRunning = Boolean(agentStore.runningTurn);
  const { probing, sessionLoad, loggingInEngine } = agentStore;
  const probeFailed =
    agentStore.probeFailed ||
    Boolean(
      activeEngine === "codex" &&
      !probing &&
      !isReady &&
      engineStatus?.installed &&
      engineStatus.errorMessage,
    );
  const loginActive = loggingInEngine === activeEngine;
  const pending =
    !loginActive &&
    !isRunning &&
    (probing ||
      probeFailed ||
      (isReady && (sessionLoad?.loading || sessionLoad?.failed)));
  const sessions = agentStore.sessionsByEngine[activeEngine] ?? [];
  return (
    <aside
      id="mail-ai-pane"
      className="panel-card ai-pane ai-slide-panel agent-copilot-pane"
      aria-label={t("agentCopilot.paneAria")}
    >
      <AiResizeHandle {...resize} />
      <AgentCopilotHeader
        engine={activeEngine}
        isRunning={isRunning}
        sessions={sessions}
        activeSessionId={agentStore.activeSessionId}
        onSelectSession={(id) => void agentStore.selectSession(id)}
        onNewSession={() => void agentStore.startNewSession()}
        onOpenSettings={() =>
          workspace.setOverlay({
            type: "settings",
            tab: "ai",
            aiSection: "agents",
          })
        }
        onClose={onClose}
      />
      {(pending || isReady) && (
        <AgentConnection
          key={"connection:" + workspace.activeProfileId + ":" + activeEngine}
          ready={!pending}
          probeFailed={probeFailed}
        />
      )}
      {!pending && !isReady && (
        <FadeScroll
          className="ai-scroll"
          surface="--agent-pane-surface"
          label={t("agentCopilot.paneTitle")}
        >
          {activeEngine === "omni" ? (
            <OmniSetup />
          ) : (
            <AgentSetupGuideCard
              status={engineStatus}
              credentialMode={credMode}
              loggingIn={loginActive}
              loginAuthUrl={agentStore.loginAuthUrl}
              probing={agentStore.probing}
              wbAuthMode={
                workspace.settings.agentCodebuddyAuthMode ?? "internal"
              }
              wbEndpoint={workspace.settings.agentCodebuddyEndpoint ?? ""}
              onChangeWbAuth={agentStore.setCodebuddyAuthConfig}
              onStartLogin={() => void agentStore.startLogin(activeEngine)}
              onCancelLogin={() => void agentStore.cancelLogin(activeEngine)}
              onSwitchReuse={() =>
                void agentStore.setCredentialMode("reuse_local")
              }
              onReprobe={() => void agentStore.refreshProbe()}
            />
          )}
        </FadeScroll>
      )}
      <ChatDraft
        key={"draft:" + workspace.activeProfileId}
        visible={!pending && isReady}
      />
    </aside>
  );
}
// 同一工作空间内切换引擎或重新探测时，保留各会话的输入。
function ChatDraft({ visible }: { visible: boolean }) {
  const composer = useComposer();
  return visible ? <ActiveChat composer={composer} /> : null;
}
function ActiveChat({
  composer,
}: {
  composer: ReturnType<typeof useComposer>;
}) {
  const { t } = useI18n();
  const { workspace, agentStore, composeStore, mcpStore } = useApp();
  const activeEngine = agentStore.activeEngine;
  const engineStatus = agentStore.activeEngineStatus;
  const isRunning = Boolean(agentStore.runningTurn);
  const streamViewport = useAgentStreamScroll(
    agentStore.activeSessionId,
    agentStore.runningTurn?.turnId,
    agentStore.activeTurns,
  );
  const first = agentStore.activeTurns[0];
  const loading = !!first && agentStore.loadingEarlier === first.id;
  return (
    <>
      <FadeScroll
        className="ai-scroll"
        surface="--agent-pane-surface"
        label={t("agentCopilot.paneTitle")}
        viewportProps={streamViewport.viewportProps}
      >
        {first?.hasEarlier && (
          <Button
            size="sm"
            variant="ghost"
            className="mail-chat-older"
            disabled={loading}
            onClick={() =>
              void agentStore.loadEarlier(first, streamViewport.anchor)
            }
          >
            {t(loading ? "agentTools.load" : "omni.earlier")}
          </Button>
        )}
        <AgentTurnList
          turns={agentStore.activeTurns}
          pendingPermissions={agentStore.pendingPermissions}
          onResolvePermission={(id, dec) =>
            void agentStore.resolvePermission(id, dec)
          }
          onOpenDraft={(id) => composeStore.openSavedDraft(id)}
          onFocusApproval={(id) => mcpStore.setFocusedApprovalId(id)}
          onQuickPrompt={(prompt, skillId) => {
            if (!isRunning && !agentStore.maintaining)
              void composer.sendWithReferences(prompt, skillId);
          }}
        />
      </FadeScroll>
      <AgentComposerBox
        skills={
          activeEngine === "omni"
            ? agentStore.kbScan.skills.filter((s) => !s.custom)
            : agentStore.kbScan.skills
        }
        key={workspace.activeProfileId + activeEngine + agentStore.kbScan.dir}
        composer={composer}
        defaultModel={engineStatus?.defaultModel}
        models={engineStatus?.models}
        isRunning={isRunning}
        onChangeModel={(m) => {
          if (activeEngine !== "omni")
            void agentStore.setEngineModel(activeEngine, m);
        }}
        onInterrupt={() => void agentStore.cancelActiveTurn()}
      />
    </>
  );
}
