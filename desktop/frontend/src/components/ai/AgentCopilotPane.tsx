import { useComposer } from "./codex/useComposer";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { FadeScroll } from "../common/scroll-fade/FadeScroll";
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
  const activeEngine = agentStore.activeEngine;
  const credMode = workspace.settings.agentCredentialMode || "reuse_local";
  const engineStatus = agentStore.activeEngineStatus;
  const isReady = Boolean(
    engineStatus?.installed && engineStatus?.authenticated,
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
          workspace.setOverlay({ type: "settings", tab: "ai" })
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
          <AgentSetupGuideCard
            status={engineStatus}
            credentialMode={credMode}
            loggingIn={loginActive}
            loginAuthUrl={agentStore.loginAuthUrl}
            probing={agentStore.probing}
            wbAuthMode={workspace.settings.agentCodebuddyAuthMode ?? "internal"}
            wbEndpoint={workspace.settings.agentCodebuddyEndpoint ?? ""}
            onChangeWbAuth={agentStore.setCodebuddyAuthConfig}
            onStartLogin={() => void agentStore.startLogin(activeEngine)}
            onCancelLogin={() => void agentStore.cancelLogin(activeEngine)}
            onSwitchReuse={() =>
              void agentStore.setCredentialMode("reuse_local")
            }
            onReprobe={() => void agentStore.refreshProbe()}
          />
        </FadeScroll>
      )}
      <ChatDraft
        key={"draft:" + workspace.activeProfileId + ":" + activeEngine}
        visible={!pending && isReady}
      />
    </aside>
  );
}

// 重新探测期间暂时收起对话，保留当前引擎中各会话的输入。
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
    agentStore.activeTurns.at(-1),
  );
  return (
    <>
      <FadeScroll
        className="ai-scroll"
        surface="--agent-pane-surface"
        label={t("agentCopilot.paneTitle")}
        viewportProps={streamViewport}
      >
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
        skills={agentStore.kbScan.skills}
        key={workspace.activeProfileId + activeEngine + agentStore.kbScan.dir}
        composer={composer}
        defaultModel={engineStatus?.defaultModel}
        models={engineStatus?.models}
        isRunning={isRunning}
        onChangeModel={(m) => void agentStore.setEngineModel(activeEngine, m)}
        onInterrupt={() => void agentStore.cancelActiveTurn()}
      />
    </>
  );
}
